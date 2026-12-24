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

	paths    []Entry // the paths of the repository a rule guards
	commands []Entry // the commands the rules match
	branch   string  // the branch the line switched to (moved), for the git commands after it
	moved    bool
	made     []string // the tags that the line made, for the pushes after it
	// rel gives the path in the repository of a path as targets are given; false outside the repository
	rel func(t string) (string, bool)
	// there says whether a path, as targets are given, is a folder now; nil: each is
	there     func(t string) bool
	news      []news                    // the folders that the line makes
	looked    map[string]bool           // what there said
	functions map[string][]shell.Simple // the bodies of the functions of the line
	text      string                    // the line that holds the command
	inside    int                       // how many functions the command stands in
	named     map[string]string         // the aliases that the line made
}

// Written reads a write of the file t by a tool that writes one file, against the entries paths.
func Written(t string, rel func(string) (string, bool), paths []Entry) Reading {
	rd := Reading{Targets: []string{t}, rel: rel, paths: paths}
	rd.guarded([]string{t}, nil)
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
// folder now (nil: each is).
func Read(line Line, env map[string]string, rel func(string) (string, bool), there func(string) bool, paths, commands []Entry) Reading {
	rd := Reading{rel: rel, there: there, paths: paths, commands: commands, named: map[string]string{}, looked: map[string]bool{}, functions: map[string][]shell.Simple{}}
	vars := maps.Clone(env)
	if vars == nil {
		vars = map[string]string{}
	}
	if h := sio.HomeOn("", vars); h != "" { // bash sets HOME where the daemon's environment has none
		vars["HOME"] = h
	}
	rd.line(line, vars, spots{at: []place{{}}}, 0)
	return rd
}

// line reads a shell line into rd, from the places at; depth counts the shells (-c), evals, functions and substitutions around it.
func (rd *Reading) line(l Line, vars map[string]string, at spots, depth int) {
	if cmds, err := shell.Split(l.Text, l.Kind); err == nil {
		was := rd.text
		rd.text = l.Text
		rd.walk(cmds, l.Kind, vars, at, depth)
		rd.text = was
	}
}

// judge reads the simple command c, which may run in each of the places h, and gives its words as the program gets them. A command
// that uses the variable of a for loop is read once per turn, with the values in loops, and has its words of each turn; after it, the
// variable is unknown.
func (rd *Reading) judge(c shell.Simple, k shell.Kind, vars map[string]string, loops map[string][]string, h spots, depth int) [][]string {
	name := ""
	for n := range loops {
		if slices.ContainsFunc(slices.Concat(c.Words, c.Redirects), func(w string) bool { return strings.Contains(w, "$"+n) || strings.Contains(w, "${"+n) }) {
			name = n
		}
	}
	if name == "" || len(c.Words) > 0 && c.Words[0] == "for" {
		return [][]string{rd.one(c, k, vars, h, depth)}
	}
	var out [][]string
	for _, v := range loops[name] {
		if v, ok := expand(v, looks(vars, k)); ok {
			vars[name] = v
		} else {
			delete(vars, name)
		}
		out = append(out, rd.one(c, k, vars, h, depth))
	}
	delete(vars, name)
	return out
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

// one reads the simple command c in each of the places h.
func (rd *Reading) one(c shell.Simple, k shell.Kind, vars map[string]string, h spots, depth int) []string {
	lookup := looks(vars, k)
	for _, w := range slices.Concat(c.Words, c.Redirects) { // the shell runs their substitutions first
		for _, in := range shell.Substitutions(w) {
			if depth < maxDepth {
				rd.line(Line{in, k}, maps.Clone(vars), h, depth+1)
			}
		}
	}
	words := c.Words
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
		if v, ok := expand(t, lookup); ok && !quiet(v) {
			targets = append(targets, v)
		}
	}
	args = args[shell.Opening(args):]
	if len(args) > 0 && rd.named[args[0]] != "" {
		args, split = append(strings.Fields(rd.named[args[0]]), args[1:]...), true
	}
	if k == shell.Pwsh {
		args = shell.Started(args)
	}
	args, chdirs, outs := strip(args, vars)
	at := h // where the command runs: env -C and sudo -D move it for the command alone
	for _, d := range chdirs {
		at = at.moved(func(p string) string { return cd(p, []string{d}, "") })
	}
	hits := len(rd.Hits)
	ef := effects(args)
	git := len(args) > 0 && shell.Program(args[0]) == "git"
	own := false                 // git works in this repository
	for _, p := range h.dirs() { // the shell opens a redirect in its own folder
		rd.guarded(rd.targets(p, targets), nil)
	}
	for _, p := range at.dirs() {
		written := rd.targets(p, slices.Concat(outs, ef.writes)) // time -o
		var trees []tree
		if p != unknownDir {
			for _, t := range ef.gone {
				if isKnown(t) {
					rd.Gone = append(rd.Gone, join(p, t))
				}
			}
			for _, l := range ef.links {
				if isKnown(l[0] + l[1]) {
					rd.Links = append(rd.Links, [2]string{join(p, l[0]), join(p, l[1])})
				}
			}
			for _, t := range ef.trees {
				if isKnown(t.dir) {
					trees = append(trees, tree{join(p, t.dir), t.names, t.untracked})
				}
			}
		}
		gitAt, moved := gitFolder(p, args)
		if len(args) > 1 && oneOf("git gh node", shell.Program(args[0])) {
			rd.Ran = append(rd.Ran, Ran{Args: args, Dir: gitAt, Astray: gitAt == unknownDir, Host: vars["GH_HOST"], Line: rd.text})
		}
		if git {
			writesIn := gitWritesIn(args)
			if moved && gitAt != unknownDir && writesIn {
				rd.Folders = append(rd.Folders, gitAt)
			}
			for _, f := range gitPlaces(args, vars) {
				if writesIn && isKnown(f) && (isAbs(f) || gitAt != unknownDir) {
					rd.Folders = append(rd.Folders, join(gitAt, f))
				}
			}
			written = append(written, rd.targets(gitAt, gitTargets(args, vars))...)
			_, in := rd.rel(gitAt)
			if gitAt == unknownDir && p != unknownDir {
				_, in = rd.rel(p)
				in = in && isPush(args) // git -C $X push: nobody takes a push back
			}
			if in {
				own = true
				rd.adds(gitAt, args)
			}
			if p != unknownDir && gitEmpties(args) { // the untracked files git stash --all and git clean -dx take
				trees = append(trees, tree{dir: gitAt, untracked: true})
			}
			for _, t := range gitWrites(args) { // the settings check only: git's own changes elsewhere stay allowed
				if gitAt != unknownDir {
					rd.gits(join(gitAt, t))
				}
			}
		}
		rd.guarded(written, trees)
		if len(args) == 0 || moves(args[0]) {
			continue
		}
		for _, q := range []string{gitAt, p} {
			if q != unknownDir && (q == gitAt || gitAt == unknownDir && isPush(args)) && !slices.Contains(rd.Places, q) {
				rd.Places = append(rd.Places, q)
			}
		}
	}
	if own {
		rd.git(args, vars)
	}
	if len(args) > 0 && strings.Contains(args[0], unknown) { // it can be se: each project below judges it, and no option goes in
		rd.call(Call{Words: args[1:], Astray: true})
	}
	if len(args) > 0 && shell.Program(args[0]) == "se" {
		end := 0
		if n := len(c.Words) - len(args); depth == 0 && !split && n >= 0 {
			if v, ok := expand(c.Words[n], lookup); ok && v == args[0] {
				end = c.Ends[n]
			}
		}
		for _, p := range at.at {
			rd.call(Call{Words: args[1:], Dir: p.dir, Astray: p.dir == unknownDir, end: end})
		}
	}
	if len(args) == 0 {
		return args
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
	case wraps && depth < maxDepth:
		rd.line(Line{in, cmp.Or(kind, k)}, maps.Clone(vars), at, depth+1)
	case !wraps && !moves(args[0]):
		for _, e := range rd.commands {
			if e, ok := e.Meets(args, vars); ok {
				e.Cause, e.Remedy = shown(e.Cause), shown(e.Remedy)
				rd.Hits = append(rd.Hits, Hit{Entry: e, words: args})
			}
		}
	}
	for i := hits; i < len(rd.Hits) && len(h.dirs()) > 1; i++ {
		rd.Hits[i].Hint = plainly
	}
	return args
}

// plainly says how to write a command that the guard judges in more than one folder.
const plainly = "a cd that fails or does not run leaves the shell where it was, so for another folder write cd FOLDER && COMMAND, or git -C FOLDER"

// targets keeps the files ts, which a command writes in the folder base, and gives them; one that nobody can place stands as it is given,
// after unknownDir.
func (rd *Reading) targets(base string, ts []string) []string {
	var out []string
	for _, t := range ts {
		switch {
		case !isKnown(t) || t == "{}": // the file that find or xargs puts there
			continue
		case isAbs(t):
			t = clean(t)
		case base == unknownDir:
			out = append(out, unknownDir+"/"+t)
			continue
		default:
			t = join(base, t)
		}
		rd.Gone = slices.DeleteFunc(rd.Gone, func(g string) bool { return g == t }) // it is written again
		if !slices.Contains(rd.Targets, t) {
			rd.Targets = append(rd.Targets, t)
		}
		out = append(out, t)
	}
	return out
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
			rs = slices.Insert(rs, i, []rune(option+shell.Quote(vs[0]))...)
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

// gits adds the entry of the guarded path t that git writes itself, such as git checkout -- t: it brings back what was
// committed, which is no edit.
func (rd *Reading) gits(t string) {
	n := len(rd.Hits)
	rd.guarded([]string{t}, nil)
	if len(rd.Hits) > n && rd.Hits[n].Edits {
		rd.Hits = rd.Hits[:n]
	}
}

// guarded adds the entry of a guarded path that the command writes (C04 error 3): one of the files written (as
// targets gives them, with the shell's patterns); of those written after a cd the guard cannot follow, whose folder
// may be the root (any such path there); of the files a removal of whole folders may take (rm, mv, find -delete and the
// like: the folders that hold the paths, and their name tests). A file entry is a tracked file: a removal of untracked
// files leaves it; a folder entry holds local files (C41).
func (rd *Reading) guarded(written []string, trees []tree) {
	add := func(e Entry, p, taken string) {
		same := func(g Hit) bool {
			return g.Rule == e.Rule && g.Cause == e.At(p).Cause && (g.Taken == "") == (taken == "")
		}
		if h := (Hit{Entry: e.At(p), Taken: taken}); !slices.ContainsFunc(rd.Hits, same) {
			rd.Hits = append(rd.Hits, h)
		}
	}
	var astray []string // after a cd that the guard cannot follow
	for _, t := range written {
		if a, ok := strings.CutPrefix(t, unknownDir+"/"); ok {
			astray = append(astray, a)
			continue
		}
		if p, ok := rd.rel(t); ok {
			if e := Named(rd.paths, path.Clean(p)); e != nil {
				switch gone := slices.Contains(rd.Gone, t); {
				case !gone:
					add(*e, p, "")
				case !e.Edits:
					add(*e, p, t)
				}
			}
		}
	}
	for _, t := range astray {
		c := path.Clean(t)
		for _, e := range rd.paths {
			m := path.Clean(e.Match)
			if !strings.HasSuffix(e.Match, "/") && path.Base(c) == path.Base(m) ||
				strings.HasSuffix(e.Match, "/") && strings.Contains("/"+c+"/", "/"+m+"/") {
				add(e, t, "")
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
				add(e, e.Match, tr.dir)
			}
		}
	}
}
