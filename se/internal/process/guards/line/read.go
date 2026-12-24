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
	"strings"

	"se/internal/cli"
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
	Gone    []string    // those of Targets that the line removes or moves away, by rm or mv, and does not write again
	Folders []string    // the folders git works in (-C, --work-tree, --git-dir), as targets are given: a write when outside the repository
	Links   [][2]string // each link ln, cp or rsync makes and the file it leads to, as targets are given
	Hits    []Hit       // the entries the line meets
	Places  []string    // the folder that each command works in, cd left out, as targets are given; "" is the call's own
	Commits bool        // the line runs git commit in this repository
	Adds    []string    // what git add of the line takes, as paths or patterns of the repository; "." for all of it
	Forced  []string    // those of Adds that git add takes by force, also when Git ignores them
	Updates []string    // the same of git add -u, git commit -a and the paths of git commit: only files that Git tracks
	Calls   []Call      // the calls of se, in their order
	Ran     []Ran       // the commands that can send something to another computer, in their order (send.go)
	// Hints say how to write the line plainly, for each target that hangs on the folder of a cd that the guard is not sure of
	Hints map[string]string
	// Unread says that the guard did not get through the line: nobody knows what it does
	Unread bool

	paths    []Entry // the paths of the repository a rule guards
	commands []Entry // the commands the rules match
	branch   string  // the branch the line switched to (moved), for the git commands after it
	moved    bool
	made     []string // the tags that the line made, for the pushes after it
	// rel gives the path in the repository of a path as targets are given; false outside the repository
	rel func(t string) (string, bool)
	// there says whether a path, as targets are given, is a folder now; nil: each is
	there     func(t string) bool
	news      []string                  // the folders that the line makes
	looked    map[string]bool           // what there said
	functions map[string][]shell.Simple // the bodies of the functions of the line
	text      string                    // the line that holds the command
	calls     map[string]spots          // the functions whose body is read now, with the places of their call
	named     map[string]string         // the aliases that the line made
	left      int                       // the work that the guard still does for the line
	straight  bool                      // it had too much: the guard reads its commands one after the other (walk.straight)
}

// Written reads a write of the file t by a tool that writes one file, against the entries paths.
func Written(t string, rel func(string) (string, bool), paths []Entry) Reading {
	rd := Reading{Targets: []string{t}, rel: rel, paths: paths}
	rd.guarded([]file{{path: t}}, nil)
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
		if h.Line == "" && h.Path == "" {
			h.Line = strings.Join(h.words, " ")
		}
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
		names := make([]string, len(h.names))
		for i, n := range h.names {
			names[i] = pulled(g, n, on)
		}
		cmd := shown(strings.Join(h.words, " "))
		switch {
		case h.branch == relBranch && slices.ContainsFunc(names, func(n string) bool {
			// a pattern (--all, --mirror, a glob) writes the release branch only when it is there
			return writesBranch(n, rel, on) && (!strings.ContainsAny(n, "*?[") || hasBranch(g, rel))
		}):
			h.Cause += ": " + cmd + " writes " + rel + ", the release branch"
			out = append(out, h)
		case h.branch == devBranch:
			i := slices.IndexFunc(defs, func(def string) bool {
				return slices.ContainsFunc(names, func(n string) bool { return writesBranch(n, def, on) })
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
func shown(s string) string { return strings.ReplaceAll(s, unknown, "…") }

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

// Bash says that a POSIX shell reads the line.
func (l Line) Bash() bool { return l.Kind == shell.Bash }

// Of gives the line that the action runs, whatever shell tool it is; false: it runs none.
func Of(a *msg.Action) (Line, bool) {
	k, ok := shell.KindOf(a.Tool)
	return Line{Text: strings.Join(a.Args, " "), Kind: k}, ok && len(a.Args) > 0
}

// Read reads a shell line against the entries paths and commands, each simple command with the variables set before
// it in the line and the known environment env; rel places a path in the repository, and there says whether one is a
// folder now (nil: each is). A line with too much work for the guard, or one at which its reader breaks, is read once more in the simplest
// way, and a line that the guard cannot read so either is Unread: no line goes without an answer.
func Read(line Line, env map[string]string, rel func(string) (string, bool), there func(string) bool, paths, commands []Entry) Reading {
	call := place{old: unknownDir}
	for _, rd := range []*Reading{{left: maxWork}, {left: maxStraight, straight: true}} {
		rd.rel, rd.there, rd.paths, rd.commands = rel, there, paths, commands
		rd.named, rd.looked, rd.functions, rd.calls, rd.Hints = map[string]string{}, map[string]bool{}, map[string][]shell.Simple{}, map[string]spots{}, map[string]string{}
		vars := maps.Clone(env)
		if vars == nil {
			vars = map[string]string{}
		}
		if h := sio.HomeOn("", vars); h != "" { // bash sets HOME where the daemon's environment has none
			vars["HOME"] = h
		}
		at := spots{call}
		if rd.straight {
			at = spots{call, call, {dir: unknownDir}}
		}
		if rd.ends(func() { rd.line(line, vars, at, 0) }) {
			return *rd
		}
	}
	return Reading{Unread: true, Places: []string{""}}
}

// work takes n from the work that the guard still does for the line.
func (rd *Reading) work(n int) {
	if rd.left -= n; rd.left < 0 {
		panic(errWork)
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
	was := rd.text
	rd.text = l.Text
	defer func() { rd.text = was }()
	w := walk{rd: rd, kind: l.Kind, vars: vars, depth: depth, cmds: cmds, known: at}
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
	rd.work(len(h))
	lookup := looks(vars, k)
	size := 0
	value := func(w string) (string, bool) {
		v, ok := expand(w, lookup)
		if size += len(w) + len(v) + 32; size >= bytesOfWork {
			rd.work(size / bytesOfWork * len(h))
			size %= bytesOfWork
		}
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
		if v, ok := value(words[0]); ok {
			vars[n] = v[len(n)+1:]
		} else {
			delete(vars, n)
		}
		words = words[1:]
	}
	var args []string
	split := false // a variable gave more than one word
	for _, w := range words {
		v, _ := value(w)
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
	before := len(rd.Calls)
	args, end := rd.judge(args, redirects, k, vars, h, depth)
	if n := len(c.Words) - len(args); depth == 0 && !split && len(args) > 0 && shell.Program(args[0]) == "se" && n >= 0 {
		if v, ok := value(c.Words[n]); ok && v == args[0] { // an option can be put into the line here
			calls := slices.Clone(rd.Calls[before:])
			rd.Calls = rd.Calls[:before]
			for _, x := range calls {
				x.end = c.Ends[n]
				rd.call(x)
			}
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
	back   bool // git brings back what was committed, such as git checkout -- t, which is no edit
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
			at[i] = at[i].to(cd(at[i].dir, []string{d}, ""))
		}
	}
	hint := rd.hint(h)
	var written []file
	write := func(p place, ts ...string) {
		for _, t := range ts {
			switch {
			case !isKnown(t) || t == "{}": // the file that find or xargs puts there
			case isAbs(t):
				if t = clean(t); !inTemp(t) {
					rd.target(t, "")
					written = append(written, file{path: t})
				}
			case inTemp(p.dir):
			case p.dir == unknownDir:
				written = append(written, file{path: join(p.old, t), unsure: true, hint: hint})
			default:
				rd.target(join(p.dir, t), hint)
				written = append(written, file{path: join(p.dir, t), hint: hint})
			}
		}
	}
	ef := effects(args)
	git := len(args) > 0 && shell.Program(args[0]) == "git"
	own := 0 // the places in which git works in this repository
	for i, p := range at {
		write(h[i], redirects...) // the shell opens a redirect in its own folder
		write(p, outs...)         // time -o
		write(p, ef.writes...)
		for _, t := range ef.gone {
			if p.dir != unknownDir && isKnown(t) {
				rd.Gone = append(rd.Gone, join(p.dir, t))
			}
		}
		for _, l := range ef.links {
			if p.dir != unknownDir && isKnown(l[0]+l[1]) {
				rd.Links = append(rd.Links, [2]string{join(p.dir, l[0]), join(p.dir, l[1])})
			}
		}
		var trees []tree
		for _, t := range ef.trees {
			if isKnown(t.dir) {
				trees = append(trees, tree{join(p.near(), t.dir), t.names, t.untracked, hint})
			}
		}
		gitAt, moved := gitFolder(p.dir, args)
		sure := gitAt != unknownDir
		// in an unknown folder git works in the last one known; git -C $X is another repository, but nobody takes a push back
		if len(args) > 1 && oneOf("git gh node", shell.Program(args[0])) {
			rd.Ran = append(rd.Ran, Ran{Args: args, Dir: gitAt, Astray: !sure || inTemp(gitAt), Host: vars["GH_HOST"], Line: rd.text})
		}
		if !sure {
			gitAt = p.near()
		}
		asked := sure || p.dir == unknownDir || isPush(args)
		if git {
			writesIn := gitWritesIn(args)
			if moved && sure && writesIn && !inTemp(gitAt) {
				rd.Folders = append(rd.Folders, gitAt)
			}
			for _, f := range gitPlaces(args, vars) {
				if writesIn && isKnown(f) && (isAbs(f) || sure) && !inTemp(join(gitAt, f)) {
					rd.Folders = append(rd.Folders, join(gitAt, f))
				}
			}
			_, in := rd.rel(gitAt)
			if in && asked {
				own++
				rd.adds(gitAt, args)
			}
			if sure {
				write(place{dir: gitAt}, gitTargets(args, vars)...)
			} else {
				write(place{dir: unknownDir, old: gitAt}, gitTargets(args, vars)...)
			}
			if sure || p.dir == unknownDir {
				if gitEmpties(args) { // the untracked files git stash --all and git clean -dx take
					trees = append(trees, tree{dir: gitAt, untracked: true, hint: hint})
				}
				for _, t := range gitWrites(args) { // the settings check only: git's own changes elsewhere stay allowed
					if isKnown(t) {
						written = append(written, file{join(gitAt, t), !sure, hint, true})
					}
				}
			}
		}
		rd.guarded(written, trees)
		written = nil
		if len(args) > 0 && !moves(args[0]) && asked && !slices.Contains(rd.Places, gitAt) {
			rd.Places = append(rd.Places, gitAt)
		}
	}
	if own > 0 {
		if own == len(at) && !at.lost() && !rd.straight {
			hint = "" // no other folder helps
		}
		rd.git(args, vars, hint)
	}
	if len(args) == 0 {
		return args, nil
	}
	if strings.Contains(args[0], unknown) { // it can be se: each project below judges it, and no option goes in
		rd.call(Call{Words: args[1:], Astray: true})
	}
	if shell.Program(args[0]) == "se" {
		for _, p := range at {
			rd.call(Call{Words: args[1:], Dir: p.dir, Astray: p.dir == unknownDir})
		}
	}
	switch in, kind, wraps := shell.Wrapped(args); {
	case args[0] == "alias":
		for _, a := range args[1:] {
			if n, v, ok := strings.Cut(a, "="); ok {
				rd.named[n] = v
			}
		}
	case args[0] == "export":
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
				rd.Hits = append(rd.Hits, Hit{Entry: e, words: args})
			}
		}
	}
	return args, nil
}

// hint says how to write a command plainly that the guard judges in the places h, "" when it knows the one folder of it.
func (rd *Reading) hint(h spots) string {
	switch {
	case rd.straight:
		return "the line has too much to follow, so the guard judges each command also in the folder of the call: make several calls of it"
	case h.lost():
		return "the guard cannot read the folder of the cd, so write it in full: cd /tmp/NAME || exit 1 before the commands, or cd /tmp/NAME && COMMAND"
	case len(h) > 1:
		return "a cd that fails or does not run leaves the shell where it was, so for another folder write cd FOLDER || exit 1 before the commands, " +
			"or cd FOLDER && COMMAND, or git -C FOLDER"
	}
	return ""
}

// target keeps the target t with its hint.
func (rd *Reading) target(t, hint string) {
	rd.Gone = slices.DeleteFunc(rd.Gone, func(g string) bool { return g == t }) // it is written again
	if !slices.Contains(rd.Targets, t) {
		rd.Targets = append(rd.Targets, t)
		rd.Hints[t] = hint
	}
}

// maxTurns bounds the turns of a loop that the guard reads.
const maxTurns = 16

// Call is a call of se in the line.
type Call struct {
	Words  []string // the words after se
	Dir    string   // the folder that it works in, as targets are given; "" is the call's own
	Astray bool     // the folder is not known, or can be another one
	end    int      // where the word se ends in the line, in runes; 0: inside sh -c or eval, where no option can be put
}

// Placed says whether an option can be put into the line for the call (WithProject).
func (c Call) Placed() bool { return c.end > 0 }

// call adds c; a loop reads its body more than once, and a call in another folder then is another one.
func (rd *Reading) call(c Call) {
	if !slices.ContainsFunc(rd.Calls, func(o Call) bool {
		return o.end == c.end && o.Dir == c.Dir && o.Astray == c.Astray && slices.Equal(o.Words, c.Words)
	}) {
		rd.Calls = append(rd.Calls, c)
	}
}

// Calls gives the calls of se in the shell line, read with the environment env. there says whether a path is a folder; nil:
// each is.
func Calls(line Line, env map[string]string, there func(t string) bool) []Call {
	return Read(line, env, func(string) (string, bool) { return "", false }, there, nil, nil).Calls
}

// WithProject gives the line with ` --in <project>` after each call of cs that of names one project for. A call that stands in
// a loop with several folders, and one inside sh -c, gets none.
func WithProject(line Line, cs []Call, of func(c Call) string) string {
	at := map[int][]string{}
	for _, c := range cs {
		if c.end > 0 {
			at[c.end] = append(at[c.end], of(c))
		}
	}
	return with(line.Text, at, " "+cli.InOption+" ")
}

// with puts option and the value of at after each place of at, in runes, where all its values are one and not empty.
func with(line string, at map[int][]string, option string) string {
	rs := []rune(line)
	for _, i := range slices.Backward(slices.Sorted(maps.Keys(at))) {
		if vs := slices.Compact(at[i]); len(vs) == 1 && vs[0] != "" {
			rs = slices.Insert(rs, i, []rune(option+sio.Quote(vs[0]))...)
		}
	}
	return string(rs)
}

// WithChat gives the shell line with ` --chat <chat>` after each se it runs (CR-13 #815), read with the environment
// env: se reads it as the agent's chat; every other command stays as it was typed, so the person's permission rules of the
// harness still read it. Inside sh -c or eval the door cannot place it: such an se runs as the person's.
func WithChat(line Line, env map[string]string, chat string) string {
	if chat == "" {
		return line.Text
	}
	at := map[int][]string{}
	for _, c := range Calls(line, env, nil) {
		if c.end > 0 {
			at[c.end] = []string{chat}
		}
	}
	return with(line.Text, at, " --chat ")
}

// git reads a git command in the repository: the entries with {dev}, {release} or {tag} it matches, with the branches
// or the tags it writes, the branch it switches to, and the tag it makes.
func (rd *Reading) git(args []string, vars map[string]string, hint string) {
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
			rd.Hits = append(rd.Hits, Hit{Entry: e, words: args, branch: branch, names: writes, made: slices.Clone(rd.made), on: rd.branch, moved: rd.moved})
		}
	}
	if sub == "commit" {
		rd.Commits = true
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
	case "add", "stage":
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
		if strings.HasPrefix(p, ":") { // a pathspec with magic: it can take each file
			*to = append(*to, ".")
			continue
		}
		if q, ok := rd.rel(join(at, p)); ok {
			*to = append(*to, q)
			if to == &rd.Adds && c.has("f", "force") {
				rd.Forced = append(rd.Forced, q)
			}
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
func cd(dir string, args []string, home string) string {
	for len(args) > 0 && slices.Contains([]string{"-P", "-L", "-e", "--"}, args[0]) {
		args = args[1:]
	}
	if len(args) == 0 {
		args = []string{cmp.Or(home, "-")}
	}
	switch {
	case args[0] == "-" || !isKnown(args[0]) || strings.ContainsAny(clean(args[0]), "*?["):
		return unknownDir
	case len(args[0]) > 2 && args[0][1] == ':' && !isAbs(args[0]):
		return dir // C:Usersme: bash took the backslashes of a path with no quotes, so this cd fails
	case dir == unknownDir && !isAbs(args[0]):
		return unknownDir
	}
	return join(dir, args[0])
}

// turn is the argument of pushd that turns its list of folders.
var turn = regexp.MustCompile(`^[+-]\d+$`)

// moves says whether the command w changes the folder of the shell.
func moves(w string) bool { return slices.Contains([]string{"cd", "pushd", "popd"}, w) }

// isAbs says whether the path p of a command is absolute, on any system.
func isAbs(p string) bool { return path.IsAbs(p) || sio.Drive(p) }

// clean cleans a path of a command; Windows takes both slashes.
func clean(p string) string { return path.Clean(strings.ReplaceAll(p, `\`, "/")) }

// inside gives a file the entry e names: its file, or a file in its folder. A file in a folder entry stands as
// chat.yaml, as the chat layers in .se/sessions/ are named (C04).
func inside(e Entry) string {
	if strings.HasSuffix(e.Match, "/") {
		return path.Clean(e.Match) + "/chat.yaml"
	}
	return path.Clean(e.Match)
}

// matches says whether the path p, which may hold the patterns of the shell (* ? [ ]), names the path q, or the match q of
// an entry with a * names p.
func matches(p, q string) bool {
	if p == q {
		return true
	}
	ok, _ := path.Match(p, q)
	if !ok && strings.Contains(q, "*") {
		ok, _ = path.Match(q, p)
		return ok
	}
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
// files leaves it; a folder entry holds local files (C41).
func (rd *Reading) guarded(written []file, trees []tree) {
	add := func(e Entry, p, hint, taken string) {
		e.Hint = hint
		same := func(g Hit) bool {
			return g.Rule == e.Rule && g.Cause == e.At(p).Cause && (g.Taken == "") == (taken == "")
		}
		if h := (Hit{Entry: e.At(p), Taken: taken}); !slices.ContainsFunc(rd.Hits, same) {
			rd.Hits = append(rd.Hits, h)
		}
	}
	for _, t := range written {
		if p, ok := rd.rel(t.path); ok {
			if e := Named(rd.paths, path.Clean(p)); e != nil {
				switch gone := slices.Contains(rd.Gone, t.path); {
				case e.Edits && (gone || t.back):
				case gone:
					add(*e, p, t.hint, t.path)
				default:
					add(*e, p, t.hint, "")
				}
			}
		}
		c := path.Clean(t.path)
		for _, e := range rd.paths {
			if !t.unsure {
				break
			}
			m := path.Clean(e.Match)
			if e.Edits && t.back {
				continue
			}
			if !strings.HasSuffix(e.Match, "/") && path.Base(c) == path.Base(m) ||
				strings.HasSuffix(e.Match, "/") && strings.Contains("/"+c+"/", "/"+m+"/") {
				add(e, c, t.hint, "")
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
			if e.Edits { // a removal is no edit
				continue
			}
			if reaches(p, in) && tr.takes(path.Base(in)) && (folder || !tr.untracked) {
				add(e, e.Match, tr.hint, tr.dir)
			}
		}
	}
}
