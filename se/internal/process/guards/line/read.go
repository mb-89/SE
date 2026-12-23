// Package line reads a shell line for the sentinel: the files the line writes, the folders git works in, the links
// it makes, the commands it runs and the branches they write. It follows cd, variables and the prefixes of a
// command (env, sudo, xargs), and reads the lines that a shell runs with -c and in a substitution. A word that it cannot
// read hides no other word.
package line

import (
	"cmp"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process/guards/shell"
)

// quiet are the redirect targets that write no file.
func quiet(w string) bool {
	return oneOf("/dev/null /dev/stdout /dev/stderr /dev/tty", w)
}

// maxDepth bounds the shells within shells the guard reads (sh -c "sh -c '...'").
const maxDepth = 8

// Reading is what the guard reads in one shell line.
type Reading struct {
	Targets []string    // the files the line writes: absolute, or relative to the call's folder
	Folders []string    // the folders git works in (-C, --work-tree, --git-dir), as targets are given: a write when outside the repository
	Links   [][2]string // each link ln, cp or rsync makes and the file it leads to, as targets are given
	Hits    []Hit       // the entries the line meets
	Places  []string    // the folder that each command works in, cd left out, as targets are given; "" is the call's own
	Commits bool        // the line runs git commit in this repository
	Adds    []string    // what git add of the line takes, as paths or patterns of the repository; "." for all of it
	Updates []string    // the same of git add -u, git commit -a and the paths of git commit: only files that Git tracks
	// Unread says that the guard did not get through the line: nobody knows what it does
	Unread bool

	paths    []Entry // the paths of the repository a rule guards
	commands []Entry // the commands the rules match
	chats    []int   // where each se of the line ends (in runes): WithChat puts the chat ID after it
	branch   string  // the branch the line switched to (moved), for the git commands after it
	moved    bool
	made     []string // the tags that the line made, for the pushes after it
	// rel gives the path in the repository of a path as targets are given; false outside the repository, with ".." when the path may
	// hold it
	rel func(t string) (string, bool)
	// there says whether a path, as targets are given, is a folder now; nil: each is
	there     func(t string) bool
	news      []string                  // the folders that the line makes
	words     []string                  // the words of them that hold a variable, as the line writes them
	seen      map[string]bool           // the hits and the targets that are kept
	size      int                       // the text read since the last piece of work
	looked    map[string]bool           // what there said
	functions map[string][]shell.Simple // the bodies of the functions of the line
	calls     map[string]spots          // the functions whose body is read now, with the places of their call
	named     map[string]string         // the aliases that the line made
	left      int                       // the work that the guard still does for the line
	straight  bool                      // the commands are read one after the other (walk.straight)
	over      bool                      // the line had too much work for the walk before that
}

// Written reads a write of the file t by a tool that writes one file, against the entries paths.
func Written(t string, rel func(string) (string, bool), paths []Entry) Reading {
	rd := Reading{Targets: []string{t}, rel: rel, paths: paths, seen: map[string]bool{}}
	rd.guarded([]file{{path: t}}, nil, nil)
	return rd
}

// Standing gives the hits that stand: an entry with no branch, and an entry with {dev} or {release} whose git
// command writes that branch: the default branch, found as se push finds it (C29 use 10), or the release branch
// rel. The cause of such a hit names the command and the branch. With no default branch known, no {dev} entry
// stands: se push refuses then. An entry with {tag} stands when the command writes a tag of the remote (writesTag). In a project that se-flow manages (flow) each usual name of one stands for it.
func (rd Reading) Standing(g sio.VersionControl, rel string, flow func() bool) []Hit {
	var out []Hit
	var defs []string
	cur, read := "", false
	for _, h := range rd.Hits {
		if h.branch == "" {
			out = append(out, h)
			continue
		}
		if h.branch == anyTag {
			if i := slices.IndexFunc(h.names, func(n string) bool { return writesTag(g, n, h.made) }); i >= 0 {
				h.Cause += ": " + shown(strings.Join(h.words, " ")) + " writes " + tagText(h.names[i])
				out = append(out, h)
			}
			continue
		}
		if !read {
			if d, _, err := g.DefaultBranch(); err == nil {
				defs = []string{d}
			} else if flow() {
				defs = []string{"main", "master"}
			}
			cur, _ = g.Branch()
			read = true
		}
		on := cur
		if h.moved {
			on = h.on
		}
		cmd := shown(strings.Join(h.words, " "))
		switch {
		case h.branch == relBranch && slices.ContainsFunc(h.names, func(n string) bool {
			// a pattern (--all, --mirror, a glob) writes the release branch only when it is there
			return writesBranch(n, rel, on) && (!strings.ContainsAny(n, "*?[") || hasBranch(g, rel))
		}):
			h.Cause += ": " + cmd + " writes " + rel + ", the release branch"
			out = append(out, h)
		case h.branch == devBranch:
			i := slices.IndexFunc(defs, func(def string) bool {
				return slices.ContainsFunc(h.names, func(n string) bool { return writesBranch(n, def, on) })
			})
			if i >= 0 {
				h.Cause += ": " + cmd + " writes " + defs[i] + ", the default branch"
				out = append(out, h)
			}
		}
	}
	return out
}

// shown gives a text for a person: an ellipsis stands for what the guard cannot read.
func shown(s string) string { return strings.NewReplacer(unknown, "…", callDir, "$PWD").Replace(s) }

// hasBranch says whether the branch b is there.
func hasBranch(g sio.VersionControl, b string) bool {
	_, err := g.Head("refs/heads/" + b)
	return err == nil
}

// Line is a line that a shell runs, and its language.
type Line struct {
	Text string
	Kind shell.Kind
}

// Of gives the line that the action runs, whatever shell tool it is; false: it runs none.
func Of(a *msg.Action) (Line, bool) {
	k, ok := shell.KindOf(a.Tool)
	return Line{Text: strings.Join(a.Args, " "), Kind: k}, ok && len(a.Args) > 0
}

// Read reads a shell line against the entries paths and commands, each simple command with the variables set before
// it in the line and the known environment env; rel places a path in the repository, and there says whether one is a
// folder now (nil: each is). It reads the line twice (where.go): with all that the shell may do, and straight. A line with too much work for
// the first, or one at which it breaks, is judged by the second also as if each command stood in the folder of the call; and a line that has
// too much for the second is Unread: no line goes without an answer.
func Read(line Line, env map[string]string, rel func(string) (string, bool), there func(string) bool, paths, commands []Entry) Reading {
	rd := &Reading{rel: rel, there: there, paths: paths, commands: commands,
		looked: map[string]bool{}, seen: map[string]bool{}, functions: map[string][]shell.Simple{}, calls: map[string]spots{}}
	read := func(work int, at spots) bool {
		rd.left, rd.named = work, map[string]string{}
		rd.branch, rd.moved, rd.made = "", false, nil
		vars := maps.Clone(env)
		if vars == nil {
			vars = map[string]string{}
		}
		if h := sio.HomeOn("", vars); h != "" { // bash sets HOME where the daemon's environment has none
			vars["HOME"] = h
		}
		return rd.ends(func() { rd.line(line, vars, at, 0) })
	}
	call := spots{{old: unknownDir}}
	rd.over = !read(maxWork, call)
	if rd.straight = true; rd.over {
		call = append(call, place{dir: unknownDir})
	}
	if !read(maxStraight, call) {
		return Reading{Unread: true, Places: []string{""}}
	}
	return *rd
}

// work takes n from the work that the guard still does for the line.
func (rd *Reading) work(n int) {
	if rd.left -= n; rd.left < 0 {
		panic(errWork)
	}
}

// text counts n letters that the guard reads.
func (rd *Reading) text(n int) {
	if rd.size += n; rd.size >= bytesOfWork {
		rd.work(rd.size / bytesOfWork)
		rd.size %= bytesOfWork
	}
}

// ends says whether read came to its end.
func (rd *Reading) ends(read func()) (ok bool) {
	defer func() { ok = recover() == nil }()
	read()
	return
}

// line reads a shell line into rd, from the places at; depth counts the shells (-c), evals and substitutions around it. It gives the state
// at the end.
func (rd *Reading) line(l Line, vars map[string]string, at spots, depth int) state {
	rd.work(len(l.Text) / bytesOfWork)
	cmds, err := shell.Split(l.Text, l.Kind)
	if err != nil || depth > maxDepth {
		return same(at)
	}
	w := walk{rd: rd, kind: l.Kind, vars: vars, depth: depth, cmds: cmds}
	w.to(0)
	if rd.straight {
		return w.straight(at)
	}
	st := same(at)
	for w.more() {
		st = w.list(st.all(), "")
	}
	return st
}

// looks gives how a line of the language k reads the variables vars: on Windows the names of the environment ignore case.
func looks(vars map[string]string, k shell.Kind) func(string) (string, bool) {
	return func(n string) (string, bool) {
		if v, ok := vars[n]; ok || k == shell.Bash {
			return v, ok
		}
		for name, v := range vars {
			if strings.EqualFold(name, n) {
				return v, true
			}
		}
		return "", false
	}
}

// one reads the simple command c in each of the places h. It gives its words as the program gets them, and the state after it when it is
// a line that this shell runs (eval), else nil.
func (rd *Reading) one(c shell.Simple, k shell.Kind, vars map[string]string, h spots, depth int) ([]string, *state) {
	h = h.folders()
	rd.work(max(1, len(h)))
	known := looks(vars, k)
	lookup := func(n string) (string, bool) {
		switch {
		case !strings.EqualFold(n, "PWD"):
			return known(n)
		case len(h) > 1 || h[0].dir == unknownDir: // the shell sets PWD at each cd
			return "", false
		case isAbs(h[0].dir):
			return h[0].dir, true
		}
		return strings.TrimSuffix(callDir+"/"+h[0].dir, "/"), true
	}
	value := func(w string) (string, bool) {
		v, ok := expand(w, lookup)
		rd.text((len(w) + len(v) + 100) * len(h))
		return v, ok
	}
	for _, w := range slices.Concat(c.Words, c.Redirects) { // the shell runs their substitutions first
		for _, in := range shell.Substitutions(w) {
			rd.line(Line{in, k}, maps.Clone(vars), h, depth+1)
		}
	}
	words := c.Words
	for len(words) > 0 {
		n, _, ok := assignment(words[0])
		if !ok {
			break
		}
		v, _ := value(words[0])
		if _, v, ok = strings.Cut(v, "="); !ok {
			v = unknown
		}
		vars[n] = v
		words = words[1:]
	}
	var args []string
	split := false // a variable gave more than one word
	for _, w := range words {
		v, _ := value(w)
		if k == shell.Pwsh && strings.Contains(v, shell.List) {
			args = append(args, strings.Split(v, shell.List)...)
			continue
		}
		if fs := strings.Fields(v); strings.HasPrefix(w, "$") && !strings.HasPrefix(w, "$(") && len(fs) > 1 { // no quotes: its parts are words
			args, split = append(args, fs...), true
			continue
		}
		args = append(args, v)
	}
	var redirects []string
	for _, t := range c.Redirects {
		if v, ok := value(t); ok && !quiet(v) {
			redirects = append(redirects, v)
		}
	}
	args = args[shell.Opening(args):]
	if len(args) > 0 && rd.named[args[0]] != "" {
		rd.judge(args, nil, k, vars, h, depth) // a shell with no terminal takes the word as it stands
		for range 3 {                          // an alias may name another one
			if as := rd.named[args[0]]; as != "" {
				args, split = append(strings.Fields(as), args[1:]...), true
			}
		}
		args = append([]string{"env"}, args...) // it may start with an assignment
	}
	args, end := rd.judge(args, redirects, k, vars, h, depth)
	if n := len(c.Words) - len(args); depth == 0 && !split && len(args) > 0 && shell.Program(args[0]) == "se" && n >= 0 {
		if v, ok := value(c.Words[n]); ok && v == args[0] && !slices.Contains(rd.chats, c.Ends[n]) {
			rd.chats = append(rd.chats, c.Ends[n])
		}
	}
	return args, end
}

// file is a file that a command writes: absolute, or relative to the call's folder. unsure: it hangs on a folder that the guard cannot
// read, which may be the root of the repository. hint says how to write the line plainly.
type file struct {
	path   string
	unsure bool
	hint   string
}

// judge judges the command args with the targets of its redirects in each of the places h, and gives what one gives.
func (rd *Reading) judge(args, redirects []string, k shell.Kind, vars map[string]string, h spots, depth int) ([]string, *state) {
	if k == shell.Pwsh {
		args = shell.Started(args)
	}
	args, chdirs, outs := strip(args, vars)
	at := slices.Clone(h) // where the command runs: env -C and sudo -D move it for the command alone
	for i := range at {
		for _, d := range chdirs {
			at[i] = at[i].to(rd.cd(at[i].dir, []string{d}, ""))
		}
	}
	hint := rd.hint(h)
	ef := effects(args)
	git := len(args) > 0 && shell.Program(args[0]) == "git"
	own, first := 0, false // the places in which git works in this repository, and whether the first one is
	unread := false
	for i, p := range at {
		sure := i == 0 && (rd.straight || len(at) == 1) // the rules on what lies outside are asked here
		var written []file
		var trees []tree
		write := func(p place, ts ...string) {
			for _, t := range ts {
				if !isKnown(t) || t == "{}" { // the file that find or xargs puts there
					continue
				}
				f, known := p.path(t)
				rd.text(len(f) + 100)
				if inTemp(f) {
					continue
				}
				if known && sure && !rd.seen[f] {
					rd.seen[f], rd.Targets = true, append(rd.Targets, f)
				}
				written = append(written, file{f, !known, hint})
			}
		}
		write(h[i], redirects...) // the shell opens a redirect in its own folder
		write(p, outs...)         // time -o
		write(p, ef.writes...)
		for _, l := range ef.links {
			if p.dir != unknownDir && sure && isKnown(l[0]+l[1]) {
				rd.Links = append(rd.Links, [2]string{join(p.dir, l[0]), join(p.dir, l[1])})
			}
		}
		for _, t := range ef.trees {
			if !isKnown(t.dir) || p.mild && p.dir != unknownDir {
				continue
			}
			rd.text(400) // it is compared with each part of each guarded path
			in := p
			if p.mild { // the folder that the line makes
				in = p.to(join(p.near(), newDir))
			}
			t.dir, _ = in.path(t.dir)
			t.hint = hint
			trees = append(trees, t)
		}
		gitAt, moved := rd.gitFolder(p.dir, args)
		known := gitAt != unknownDir
		asked := known || p.dir == unknownDir
		if !known { // in an unknown folder git works in the last one known
			gitAt = p.near()
			if !asked && isPush(args) && !isAbs(gitOf(args[1:]).chdirs[0]) { // git -C $X is another repository, but nobody takes a push back
				asked, unread, hint = true, true, "the guard cannot read the folder of git -C: write its full path"
			}
		}
		if git {
			writesIn := gitWritesIn(args)
			if moved && known && sure && writesIn && !inTemp(gitAt) {
				rd.Folders = append(rd.Folders, gitAt)
			}
			for _, f := range gitPlaces(args, vars) {
				if writesIn && sure && isKnown(f) && (isAbs(f) || known) && !inTemp(join(gitAt, f)) {
					rd.Folders = append(rd.Folders, join(gitAt, f))
				}
			}
			if _, in := rd.rel(gitAt); in && asked {
				own, first = own+1, first || i == 0
				rd.adds(gitAt, args)
			}
			in := place{dir: gitAt}
			if !known {
				in = place{dir: unknownDir, old: gitAt}
			}
			write(in, gitTargets(args, vars)...)
			if known || p.dir == unknownDir {
				if gitEmpties(args) { // the untracked files git stash --all and git clean -dx take
					trees = append(trees, tree{dir: gitAt, untracked: true, hint: hint})
				}
				for _, t := range gitWrites(args) { // the settings check only: git's own changes elsewhere stay allowed
					if known || isKnown(t) {
						written = append(written, file{join(gitAt, t), !known, hint})
					}
				}
			}
		}
		rd.guarded(written, trees, ef.but)
		if len(args) > 0 && !moves(args[0]) && asked && !slices.Contains(rd.Places, gitAt) {
			rd.Places = append(rd.Places, gitAt)
		}
	}
	if own > 0 {
		if own == len(at) && !at.lost() && !rd.over && !unread {
			hint = "" // no other folder helps
		}
		rd.git(args, vars, hint, first || !rd.over)
	}
	if len(args) == 0 {
		return args, nil
	}
	switch in, kind, wraps := shell.Wrapped(args); {
	case args[0] == "alias":
		for _, a := range args[1:] {
			if n, v, ok := strings.Cut(a, "="); ok {
				rd.named[n] = v
			}
		}
	case oneOf("export local declare typeset readonly", args[0]):
		for _, a := range args[1:] {
			if n, v, ok := assignment(a); ok {
				vars[n] = v
			}
		}
	case wraps:
		if st := rd.line(Line{in, cmp.Or(kind, k)}, maps.Clone(vars), at, depth+1); args[0] == "eval" {
			return args, &st
		}
	case !moves(args[0]):
		for _, e := range rd.commands {
			if e, ok := e.Meets(args, vars); ok {
				e.Cause, e.Remedy = shown(e.Cause), shown(e.Remedy)
				rd.hit(Hit{Entry: e, words: args})
			}
		}
	}
	return args, nil
}

// hint says how to write a command plainly that the guard judges in the places h, "" when it knows the one folder of it.
func (rd *Reading) hint(h spots) string {
	switch {
	case rd.over:
		return "the guard cannot follow the whole line, so it judges each command also in the folder of the call: make several calls of it"
	case h.lost():
		return "the guard cannot read the folder of the cd, so with its full path as FOLDER write " + plainly
	case len(h) > 1:
		return "a cd that fails or does not run leaves the shell where it was, so for another folder write " + plainly
	}
	return ""
}

// plainly are the ways to change the folder that leave no doubt.
const plainly = "cd FOLDER || exit 1 before the commands, or cd FOLDER && COMMAND, or git -C FOLDER"

// hit keeps the hit h once: of a match that asks for no branch, the first one is enough.
func (rd *Reading) hit(h Hit) {
	key := h.Rule + "\n" + h.Match + "\n"
	if h.branch != "" {
		key += strings.Join(slices.Concat([]string{h.branch, h.on, strconv.FormatBool(h.moved)}, h.names, []string{"\n"}, h.made), "\n")
	}
	if !rd.seen[key] {
		rd.seen[key], rd.Hits = true, append(rd.Hits, h)
	}
}

// maxTurns bounds the turns of a loop that the guard reads.
const maxTurns = 16

// Nowhere is the rel of Read for a call in no repository: nobody knows where one is.
func Nowhere(string) (string, bool) { return "..", false }

// WithChat gives the shell line with ` --chat <chat>` after each se it runs (CR-13 #815), read with the environment
// env: se reads it as the agent's chat; every other command stays as it was typed, so the person's permission rules of the
// harness still read it. Inside sh -c or eval the door cannot place it: such an se runs as the person's.
func WithChat(line Line, env map[string]string, chat string) string {
	if chat == "" {
		return line.Text
	}
	at := Read(line, env, Nowhere, nil, nil, nil).chats
	rs := []rune(line.Text)
	for i := len(at) - 1; i >= 0; i-- {
		rs = slices.Insert(rs, at[i], []rune(" --chat "+shell.Quote(chat))...)
	}
	return string(rs)
}

// git reads a git command in the repository: the entries with {dev}, {release} or {tag} it matches, with the branches
// or the tags it writes, and, when it surely works there (here), the branch it switches to and the tag it makes.
func (rd *Reading) git(args []string, vars map[string]string, hint string, here bool) {
	sub, rest, _ := gitSub(args[1:])
	names := landed(sub, rest)
	for _, e := range rd.commands {
		ok, branch, _ := Match(e.Match, args, vars)
		if !ok || branch == "" {
			continue
		}
		writes := names
		if branch == anyTag {
			writes = tagged(sub, rest)
		}
		if len(writes) > 0 {
			e.Hint = hint
			rd.hit(Hit{Entry: e, words: args, branch: branch, names: writes, made: slices.Clone(rd.made), on: rd.branch, moved: rd.moved})
		}
	}
	if sub == "commit" {
		rd.Commits = true
	}
	if !here {
		return
	}
	if sub == "tag" && gitWritesIn(args) {
		if c := landGrammar(sub).read(rest); len(c.plain) > 0 && !c.has("d", "delete") {
			rd.made = append(rd.made, c.plain[0])
		}
	}
	if b, ok := switched(sub, rest); ok {
		rd.branch, rd.moved = b, true
	}
}

// adds keeps what a git add or a git commit takes beside what is staged already: the paths it names, from the folder at,
// or all with --all and no path. A path that the guard cannot read is left out.
func (rd *Reading) adds(at string, args []string) {
	sub, rest, _ := gitSub(args[1:])
	to, g, all := &rd.Adds, grammar{long: "chmod pathspec-from-file"}, []string{"A", "all"}
	switch sub {
	case "add":
		if g.read(rest).has("u", "update") {
			to, all = &rd.Updates, []string{"u", "update"}
		}
	case "commit":
		to, g, all = &rd.Updates, landGrammar(sub), []string{"a", "all"}
	default:
		return
	}
	c := g.read(rest)
	if len(c.plain) == 0 && c.has(all...) {
		*to = append(*to, ".")
	}
	for _, p := range c.plain {
		if !isKnown(p) {
			continue
		}
		if q, ok := rd.rel(join(at, p)); ok {
			*to = append(*to, q)
		}
	}
}

// Takes says whether one of the paths or patterns of Adds or Updates takes the path p of the repository.
func Takes(adds []string, p string) bool {
	return slices.ContainsFunc(adds, func(a string) bool {
		if a == "." {
			return true
		}
		for q := p; q != "."; q = path.Dir(q) {
			if ok, _ := path.Match(a, q); ok || a == q {
				return true
			}
		}
		return false
	})
}

// strip removes the prefixes (env, timeout, xargs, exec, sudo and the like) with their options,
// assignments and the duration of timeout. The assignments go into vars; `env -u` removes one; `env -S` splits
// its string into the words of the command. chdirs are the folders `env -C` and `sudo -D` (--chdir) move the
// command to, in their order; outs are the files `time -o` (--output) writes.
func strip(args []string, vars map[string]string) (rest, chdirs, outs []string) {
	for len(args) > 0 && !shell.Looked(args) {
		prog := shell.Program(args[0])
		g := grammars()[prog]
		if !g.prefix {
			break
		}
		args = args[1:]
		duration := prog == "timeout"
	options:
		for len(args) > 0 {
			opts, n := g.option(args)
			if args[0] == "-" || args[0] == "--" {
				n = 1
			}
			if n > 0 {
				args = args[n:]
				for _, o := range opts {
					switch {
					case o.name == "u" || o.name == "unset":
						delete(vars, o.value)
					case o.name == "S" || o.name == "split-string":
						args = append(strings.Fields(o.value), args...)
					case o.name == "chdir" || prog == "env" && o.name == "C" || prog == "sudo" && o.name == "D":
						chdirs = append(chdirs, o.value)
					case prog == "time" && (o.name == "o" || o.name == "output"):
						outs = append(outs, o.value)
					}
				}
				continue
			}
			k, v, isSet := assignment(args[0])
			switch {
			case isSet:
				vars[k] = v
			case duration:
				duration = false
			default:
				break options // the program
			}
			args = args[1:]
		}
	}
	return args, chdirs, outs
}

// unknownDir is the folder of a line after a cd the guard cannot follow (cd -, cd with no HOME known).
const unknownDir = "?"

// cd gives the folder after `cd args` from dir; home is HOME, where cd with no folder goes ("" unknown).
func (rd *Reading) cd(dir string, args []string, home string) string {
	for len(args) > 0 && slices.Contains([]string{"-P", "-L", "-e", "--"}, args[0]) {
		args = args[1:]
	}
	if len(args) == 0 {
		args = []string{cmp.Or(home, "-")}
	}
	to := args[0]
	switch {
	case to == "-" || strings.HasPrefix(to, unknown) || leaves(dir, to) || dir == unknownDir && !isAbs(to):
		return unknownDir
	case strings.ContainsAny(to, unknown+"*?["):
		return rd.aside(join(dir, to))
	case len(to) > 2 && to[1] == ':' && !isAbs(to):
		return dir // C:Usersme: bash took the backslashes of a path with no quotes, so this cd fails
	}
	return join(dir, to)
}

// aside gives the folder at, whose name the guard reads only in part. Where the part before lies outside the repository and does not hold
// it, the folder is no part of the project, as a temporary one; any other one is unknown.
func (rd *Reading) aside(at string) string {
	i := strings.IndexAny(at, unknown+"*?[")
	if i < 0 || inTemp(at) {
		return at
	}
	in := at[:strings.LastIndex(at[:i], "/")+1]
	if p, ok := rd.rel(in); in == "" || ok || p == ".." {
		return unknownDir
	}
	return tempDir + path.Clean("/"+at)
}

// turn is the argument of pushd that turns its list of folders.
var turn = regexp.MustCompile(`^[+-]\d+$`)

// moves says whether the command w changes the folder of the shell.
func moves(w string) bool { return slices.Contains([]string{"cd", "pushd", "popd"}, w) }

// isAbs says whether the path p of a command is absolute, on any system.
func isAbs(p string) bool { return path.IsAbs(p) || sio.Drive(p) }

// clean cleans a path of a command; Windows takes both slashes.
func clean(p string) string {
	p = strings.ReplaceAll(p, `\`, "/")
	if t, ok := strings.CutPrefix(p, callDir); ok {
		p = "." + t
	}
	return path.Clean(p)
}

// inside gives a file the entry e names: its file, or a file in its folder. A file in a folder entry stands as
// chat.yaml, as the chat layers in .se/sessions/ are named (C04).
func inside(e Entry) string {
	if strings.HasSuffix(e.Match, "/") {
		return path.Clean(e.Match) + "/chat.yaml"
	}
	return path.Clean(e.Match)
}

// matches says whether the path p, which may hold the patterns of the shell (* ? [ ]), names the path q.
func matches(p, q string) bool {
	if p == q {
		return true
	}
	ok, _ := path.Match(p, q)
	return ok && strings.ContainsAny(p, "*?[")
}

// Named gives the entry of paths that the path p of the repository, with its patterns, names: the
// file, or a path in the folder (a match that ends in "/"); nil for none.
func Named(paths []Entry, p string) *Entry {
	parts := strings.Split(p, "/")
	for i, e := range paths {
		m := path.Clean(e.Match)
		k := len(strings.Split(m, "/"))
		if matches(p, m) || strings.HasSuffix(e.Match, "/") && len(parts) >= k && matches(path.Join(parts[:k]...), m) {
			return &paths[i]
		}
	}
	return nil
}

// reaches says whether the path p, with its patterns, names the path q of the repository or a folder above it.
func reaches(p, q string) bool {
	parts := strings.Split(q, "/")
	for k := 0; k <= len(parts); k++ {
		if matches(p, cmp.Or(path.Join(parts[:k]...), ".")) {
			return true
		}
	}
	return false
}

// guarded adds the entry of a guarded path that the command writes (C04 error 3): one of the files written (as
// targets gives them, with the shell's patterns); of those written after a cd the guard cannot follow, whose folder
// may be the root (any such path there); of the files a removal of whole folders may take (rm, mv, find -delete and the
// like: the folders that hold the paths, and their name tests). A file entry is a tracked file: a removal of untracked
// files leaves it; a folder entry holds local files (C41). The command leaves the names but.
func (rd *Reading) guarded(written []file, trees []tree, but []string) {
	add := func(e Entry, p, hint string) {
		top, _, _ := strings.Cut(e.Match, "/")
		if slices.ContainsFunc(but, func(b string) bool { return matches(b, top) }) {
			return
		}
		e.Hint = hint
		rd.hit(Hit{Entry: e.At(p)})
	}
	for _, t := range written {
		if p, ok := rd.rel(t.path); ok {
			if e := Named(rd.paths, path.Clean(p)); e != nil {
				add(*e, p, t.hint)
			}
		}
		c := path.Clean(t.path)
		for _, e := range rd.paths {
			if !t.unsure {
				break
			}
			m := path.Clean(e.Match)
			if !strings.HasSuffix(e.Match, "/") && path.Base(c) == path.Base(m) ||
				strings.HasSuffix(e.Match, "/") && strings.Contains("/"+c+"/", "/"+m+"/") {
				add(e, c, t.hint)
			}
		}
	}
	for _, tr := range trees {
		p, ok := rd.rel(tr.dir)
		if !ok {
			continue
		}
		for _, e := range rd.paths {
			in := inside(e)
			folder := strings.HasSuffix(e.Match, "/")
			if reaches(p, in) && tr.takes(path.Base(in)) && (folder || !tr.untracked) {
				add(e, e.Match, tr.hint)
			}
		}
	}
}
