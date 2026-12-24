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

	sio "se/internal/io"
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

	paths    []Entry // the paths of the repository a rule guards
	commands []Entry // the commands the rules match
	chats    []int   // where each se of the line ends (in runes): WithChat puts the chat ID after it
	branch   string  // the branch the line switched to (moved), for the git commands after it
	moved    bool
	made     []string // the tags that the line made, for the pushes after it
	// current gives the branch checked out; nil: not known. touched: the line ran a command that may change it.
	current func() (string, error)
	touched bool
	// rel gives the path in the repository of a path as targets are given; false outside the repository
	rel func(t string) (string, bool)
}

// Written reads a write of the file t by a tool that writes one file, against the entries paths.
func Written(t string, rel func(string) (string, bool), paths []Entry) Reading {
	rd := Reading{Targets: []string{t}, rel: rel, paths: paths}
	rd.guarded([]string{t}, nil, nil)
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
			} else if slices.ContainsFunc(h.names, unread) {
				out = append(out, h.may("may write a tag"))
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
		case h.branch == relBranch && rel != "" && mayWrite(h.names, rel):
			out = append(out, h.may("may write "+rel+", the release branch"))
		case h.branch == devBranch:
			i := slices.IndexFunc(defs, func(def string) bool {
				return slices.ContainsFunc(h.names, func(n string) bool { return writesBranch(n, def, on) })
			})
			if i >= 0 {
				h.Cause += ": " + cmd + " writes " + defs[i] + ", the default branch"
				out = append(out, h)
			} else if i = slices.IndexFunc(defs, func(def string) bool { return mayWrite(h.names, def) }); i >= 0 {
				out = append(out, h.may("may write "+defs[i]+", the default branch"))
			}
		}
	}
	return out
}

// may gives the hit for a word that the guard cannot read, with what it may do.
func (h Hit) may(what string) Hit {
	h.Cause, h.Remedy, h.May = unreadCause(h.words, what), ReadableRemedy, true
	return h
}

// mayWrite says whether one of the names that a git command writes, with parts that the guard cannot read, can be the
// branch b.
func mayWrite(names []string, b string) bool {
	return slices.ContainsFunc(names, func(n string) bool { return could(strings.TrimPrefix(n, "refs/heads/"), b) })
}

// shown gives a text for a person: an ellipsis stands for what the guard cannot read.
func shown(s string) string { return strings.ReplaceAll(s, unknown, "…") }

// hasBranch says whether the branch b is there.
func hasBranch(g sio.VersionControl, b string) bool {
	_, err := g.Head("refs/heads/" + b)
	return err == nil
}

// Read reads a shell line against the entries paths and commands, each simple command with the variables set before
// it in the line and the known environment env; rel places a path in the repository. current gives the branch checked
// out, which stands for the commands of the line that only print it.
func Read(line string, env map[string]string, rel func(string) (string, bool), paths, commands []Entry,
	current ...func() (string, error)) Reading {
	rd := Reading{rel: rel, paths: paths, commands: commands}
	if len(current) > 0 {
		rd.current = current[0]
	}
	vars := maps.Clone(env)
	if vars == nil {
		vars = map[string]string{}
	}
	if h := sio.HomeOn("", vars); h != "" { // bash sets HOME where the daemon's environment has none
		vars["HOME"] = h
	}
	rd.line(line, vars, "", 0)
	return rd
}

// line reads a shell line into rd. dir is the folder the line runs in, relative to the call's folder ("" for that
// folder, unknownDir after a cd the guard cannot follow); depth counts the shells (-c), evals and substitutions around it.
func (rd *Reading) line(line string, vars map[string]string, dir string, depth int) {
	cmds, err := shell.Split(line)
	if err != nil {
		return
	}
	lookup := func(n string) (string, bool) {
		v, ok := vars[n]
		return v, ok
	}
	type frame struct {
		dir  string
		vars map[string]string
	}
	var left []string     // the folders that pushd left
	var subshells []frame // the folder and the variables before each open subshell: they come back at its end
	for _, c := range turned(cmds) {
		if n := len(subshells); c.Sub > 0 {
			subshells = append(subshells, frame{dir, maps.Clone(vars)})
			continue
		} else if c.Sub < 0 {
			if n > 0 {
				dir, vars, subshells = subshells[n-1].dir, subshells[n-1].vars, subshells[:n-1]
			}
			continue
		}
		for _, w := range slices.Concat(c.Words, c.Redirects) { // the shell runs their substitutions first
			for _, in := range shell.Substitutions(w) {
				if depth < maxDepth {
					rd.line(in, maps.Clone(vars), dir, depth+1)
				}
			}
		}
		words := make([]string, len(c.Words))
		for i, w := range c.Words {
			words[i] = rd.resolved(w)
		}
		for len(words) > 0 {
			n, _, ok := assignment(words[0])
			if !ok {
				break
			}
			if v, ok := expand(words[0], lookup); ok {
				vars[n] = v[len(n)+1:]
			} else {
				delete(vars, n)
			}
			words = words[1:]
		}
		var args []string
		split := false // a variable gave more than one word
		for _, w := range words {
			v, _ := expand(w, lookup)
			if fs := strings.Fields(v); strings.HasPrefix(w, "$") && !strings.HasPrefix(w, "$(") && len(fs) > 1 { // no quotes: its parts are words
				args, split = append(args, fs...), true
				continue
			}
			args = append(args, v)
		}
		var targets []string
		for _, t := range c.Redirects {
			if v, ok := expand(rd.resolved(t), lookup); ok && !quiet(v) {
				targets = append(targets, v)
			}
		}
		args = args[shell.Opening(args):]
		args, chdirs, outs := strip(args, vars)
		at := dir // the folder the command runs in: env -C and sudo -D move it for the command alone
		for _, d := range chdirs {
			at = cd(at, []string{d}, "")
		}
		var written, astray []string // the files the command writes; those after a cd the guard cannot follow
		add := func(base string, ts []string) {
			for _, t := range ts {
				switch {
				case !isKnown(t) || t == "{}": // the file that find or xargs puts there
					continue
				case isAbs(t):
					t = clean(t)
				case base == unknownDir:
					astray = append(astray, t)
					continue
				default:
					t = join(base, t)
				}
				rd.Targets = append(rd.Targets, t)
				written = append(written, t)
			}
		}
		ef := effects(args)
		add(dir, targets) // the shell opens a redirect in its own folder
		add(at, outs)     // time -o
		add(at, ef.writes)
		var trees []tree
		if at != unknownDir {
			for _, l := range ef.links {
				if !isKnown(l[0] + l[1]) {
					continue
				}
				rd.Links = append(rd.Links, [2]string{join(at, l[0]), join(at, l[1])})
			}
			for _, t := range ef.trees {
				if isKnown(t.dir) {
					trees = append(trees, tree{join(at, t.dir), t.names, t.untracked})
				}
			}
		}
		gitAt, moved := gitFolder(at, args)
		if len(args) > 0 && path.Base(args[0]) == "git" {
			writesIn := gitWritesIn(args)
			if moved && gitAt != unknownDir && writesIn {
				rd.Folders = append(rd.Folders, gitAt)
			}
			for _, p := range gitPlaces(args, vars) {
				if writesIn && isKnown(p) && (isAbs(p) || gitAt != unknownDir) {
					rd.Folders = append(rd.Folders, join(gitAt, p))
				}
			}
			add(gitAt, gitTargets(args, vars))
			_, in := rd.rel(gitAt)
			if elsewhere := gitAt == unknownDir && at != unknownDir; in && !elsewhere { // a git command in this repository
				rd.git(args, vars)
				rd.adds(gitAt, args)
			}
			if at != unknownDir && gitEmpties(args) { // the untracked files git stash --all and git clean -dx take
				trees = append(trees, tree{dir: gitAt, untracked: true})
			}
		}
		for _, t := range gitWrites(args) { // the settings check only: git's own changes elsewhere stay allowed
			if gitAt != unknownDir {
				written = append(written, join(gitAt, t))
			}
		}
		rd.guarded(written, astray, trees)
		if k := len(c.Words) - len(args); depth == 0 && !split && len(args) > 0 && path.Base(args[0]) == "se" && k >= 0 {
			if v, ok := expand(c.Words[k], lookup); ok && v == args[0] && !slices.Contains(rd.chats, c.Ends[k]) {
				rd.chats = append(rd.chats, c.Ends[k])
			}
		}
		if len(args) == 0 {
			continue
		}
		if moves(args[0]) {
			dir, left = enter(dir, left, args, vars["HOME"])
			continue
		}
		if gitAt != unknownDir && !slices.Contains(rd.Places, gitAt) {
			rd.Places = append(rd.Places, gitAt)
		}
		if args[0] == "export" {
			for _, a := range args[1:] {
				if n, v, ok := assignment(a); ok {
					vars[n] = v
				}
			}
			continue
		}
		if inner, ok := shell.Wrapped(args); ok {
			if depth < maxDepth {
				rd.line(inner, maps.Clone(vars), at, depth+1)
			}
			continue
		}
		for _, e := range rd.commands {
			if x, ok := e.Meets(args, vars); ok {
				x.Cause, x.Remedy = shown(x.Cause), shown(x.Remedy)
				rd.Hits = append(rd.Hits, Hit{Entry: x, words: args})
			} else if x, ok := e.meets(args, vars, true); ok {
				rd.Hits = append(rd.Hits, Hit{Entry: x, words: args}.may("may be what the rule forbids: "+shown(x.Cause)))
			}
		}
	}
}

// printsBranch are the commands that only print the branch checked out.
func printsBranch() []string {
	return []string{"$(git branch --show-current)", "$(git rev-parse --abbrev-ref HEAD)"}
}

// branchName is a name of a branch that stands in a line as it is.
var branchName = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)

// resolved gives the raw word w with the branch checked out in the place of each command that only prints it: the
// branch the line switched to, else the current one. A line that may change the branch in another way resolves none.
func (rd *Reading) resolved(w string) string {
	if !slices.ContainsFunc(printsBranch(), func(c string) bool { return strings.Contains(w, c) }) {
		return w
	}
	b := rd.branch
	if !rd.moved && !rd.touched && rd.current != nil {
		b, _ = rd.current()
	}
	if !branchName.MatchString(b) || b == "HEAD" {
		return w
	}
	for _, c := range printsBranch() {
		w = strings.ReplaceAll(w, c, b)
	}
	return w
}

// maxTurns bounds the turns of a loop that the guard reads.
const maxTurns = 16

// turned gives the commands with each command of a for loop once per turn: before it stands an assignment of the loop's
// variable. After a loop, and for cd, whose folder each turn takes from the call's own, the variable is unknown.
func turned(cmds []shell.Simple) []shell.Simple {
	values := map[string][]string{}
	var out []shell.Simple
	set := func(n, v string) { out = append(out, shell.Simple{Words: []string{n + "=" + v}, Ends: []int{0}}) }
	for _, c := range cmds {
		if len(c.Words) > 3 && c.Words[0] == "for" && c.Words[2] == "in" {
			values[c.Words[1]] = c.Words[3:min(len(c.Words), 3+maxTurns)]
			set(c.Words[1], "$(")
		}
		name := ""
		for _, w := range slices.Concat(c.Words, c.Redirects) {
			for n := range values {
				if strings.Contains(w, "$"+n) || strings.Contains(w, "${"+n) {
					name = n
				}
			}
		}
		if name == "" || slices.ContainsFunc(c.Words, moves) {
			out = append(out, c)
			continue
		}
		for _, v := range values[name] {
			set(name, v)
			out = append(out, c)
		}
		set(name, "$(")
	}
	return out
}

// WithChat gives the shell line with ` --chat <chat>` after each se it runs (CR-13 #815), read with the environment
// env: se reads it as the agent's chat; every other command stays as it was typed, so the person's permission rules of the
// harness still read it. Inside sh -c or eval the door cannot place it: such an se runs as the person's.
func WithChat(line string, env map[string]string, chat string) string {
	if chat == "" {
		return line
	}
	at := Read(line, env, func(string) (string, bool) { return "", false }, nil, nil).chats
	rs := []rune(line)
	for i := len(at) - 1; i >= 0; i-- {
		rs = slices.Insert(rs, at[i], []rune(" --chat "+shell.Quote(chat))...)
	}
	return string(rs)
}

// git reads a git command in the repository: the entries with {dev}, {release} or {tag} it matches, with the branches
// or the tags it writes, the branch it switches to, and the tag it makes.
func (rd *Reading) git(args []string, vars map[string]string) {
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
			rd.Hits = append(rd.Hits, Hit{Entry: e, words: args, branch: branch, names: writes, made: slices.Clone(rd.made), on: rd.branch, moved: rd.moved})
		}
	}
	if sub == "commit" {
		rd.Commits = true
	}
	if _, ok := switched(sub, rest); !ok && (sub == "checkout" || sub == "switch" || sub == "symbolic-ref" ||
		sub == "branch" && gitWritesIn(args)) {
		rd.touched = true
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
		prog := path.Base(args[0])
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
	for len(args) > 0 && slices.Contains([]string{"-P", "-L", "-e", "--", "-path", "-literalpath"}, args[0]) {
		args = args[1:]
	}
	if len(args) == 0 {
		args = []string{cmp.Or(home, "-")}
	}
	switch {
	case args[0] == "-" || !isKnown(args[0]):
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

// enter gives the folder after a command that moves, and the folders that pushd left, the last one at the end.
func enter(dir string, left, args []string, home string) (string, []string) {
	n := len(left)
	switch args[0] {
	case "cd":
		return cd(dir, args[1:], home), left
	case "pushd":
		if len(args) > 1 && !turn.MatchString(args[1]) {
			return cd(dir, args[1:], home), append(slices.Clone(left), dir)
		}
		if len(args) == 1 && n > 0 { // the two change places
			return left[n-1], append(slices.Clone(left[:n-1]), dir)
		}
	case "popd":
		if len(args) == 1 && n > 0 {
			return left[n-1], left[:n-1]
		}
	}
	return unknownDir, left
}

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
// targets are given, with the shell's patterns); of the files written after a cd the guard cannot follow, whose folder
// may be the root (any such path there); of the files a removal of whole folders may take (rm, mv, find -delete and the
// like: the folders that hold the paths, and their name tests). A file entry is a tracked file: a removal of untracked
// files leaves it; a folder entry holds local files (C41).
func (rd *Reading) guarded(written, astray []string, trees []tree) {
	add := func(e Entry, p string) { rd.Hits = append(rd.Hits, Hit{Entry: e.At(p)}) }
	for _, t := range written {
		if p, ok := rd.rel(t); ok {
			if e := Named(rd.paths, path.Clean(p)); e != nil {
				add(*e, p)
			}
		}
	}
	for _, t := range astray {
		c := path.Clean(t)
		for _, e := range rd.paths {
			m := path.Clean(e.Match)
			if !strings.HasSuffix(e.Match, "/") && path.Base(c) == path.Base(m) ||
				strings.HasSuffix(e.Match, "/") && strings.Contains("/"+c+"/", "/"+m+"/") {
				add(e, t)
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
				add(e, e.Match)
			}
		}
	}
}
