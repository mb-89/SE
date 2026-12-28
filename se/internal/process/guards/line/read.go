// Package line reads a shell line for the sentinel: the files the line writes, the folders git works in, the links
// it makes and the commands it runs. It follows cd, variables and the prefixes of a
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

	Ran []Ran // the git commands of the line, in their order (ran.go)

	Unread bool // the line has too much to read

	paths    []Entry  // the paths of the repository a rule guards
	commands []Entry  // the commands the rules match: here those with a target, which count the folder
	chats    []int    // where each se of the line ends (in runes): WithChat puts the chat ID after it
	scripts  *scripts // the scripts that the line runs (Scripts); nil: they stay unread
	left     int      // the text that the guard still puts into the line
	// rel gives the path in the repository of a path as targets are given; false outside the repository
	rel func(t string) (string, bool)
}

// Written reads a write of the file t by a tool that writes one file, against the entries paths.
func Written(t string, rel func(string) (string, bool), paths []Entry) Reading {
	rd := Reading{Targets: []string{t}, rel: rel, paths: paths}
	rd.guarded([]string{t}, nil, nil)
	return rd
}

// Standing gives the hits that stand. One of {dev} or {release} stands when the push names the default branch, the branch into that
// work lands in, or the release branch rel, as its target. In a project that se-flow manages (flow) each usual name of a default branch
// stands for it. A push that names no branch, and a commit, are judged where they happen, by the hooks of Git.
func (rd Reading) Standing(g sio.VersionControl, rel string, into func() string, flow func() bool) []Hit {
	var out []Hit
	for _, h := range rd.Hits {
		if h.target != "" {
			defs, what := []string{rel}, []string{"the release branch"}
			if h.target == devBranch {
				defs, what = nil, []string{"the default branch", "the default branch"}
				if d, _, err := g.DefaultBranch(); err == nil {
					defs = []string{d}
					if b := into(); b != "" && b != d {
						defs, what[1] = append(defs, b), "the branch that work lands in"
					}
				} else if flow() {
					defs = []string{"main", "master"}
				}
			}
			i := slices.IndexFunc(defs, func(d string) bool { return slices.ContainsFunc(h.words, func(w string) bool { return pushes(w, d) }) })
			if i < 0 {
				continue
			}
			h.Cause += ": " + shown(strings.Join(h.words, " ")) + " writes " + defs[i] + ", " + what[i]
		}
		out = append(out, h)
	}
	return out
}

// pushes says whether the word w of a push names the branch b as its target.
func pushes(w, b string) bool {
	_, to, ok := strings.Cut(w, ":")
	if !ok {
		to = strings.TrimPrefix(w, "+")
	}
	return b != "" && strings.TrimPrefix(to, "refs/heads/") == b
}

// shown gives a text for a person: an ellipsis stands for what the guard cannot read.
func shown(s string) string { return strings.ReplaceAll(s, unknown, "…") }

// Read reads a shell line against the entries paths and commands, each simple command with the variables set before
// it in the line and the known environment env; rel places a path in the repository.
func Read(line string, env map[string]string, rel func(string) (string, bool), paths, commands []Entry) Reading {
	rd := Reading{rel: rel, paths: paths, commands: commands, left: maxText}
	rd.line(line, known(env), "", 0)
	return rd
}

// known gives the variables that a line starts with in the environment env.
func known(env map[string]string) map[string]string {
	vars := maps.Clone(env)
	if vars == nil {
		vars = map[string]string{}
	}
	if h := sio.HomeOn("", vars); h != "" { // bash sets HOME where the daemon's environment has none
		vars["HOME"] = h
	}
	return vars
}

// maxText bounds the text that the guard reads of one line, with all the values that it puts in: variables can hold variables.
const maxText = 1 << 22

// line reads a shell line into rd. dir is the folder the line runs in, relative to the call's folder ("" for that
// folder, unknownDir after a cd the guard cannot follow); depth counts the shells (-c), evals and substitutions around it.
func (rd *Reading) line(line string, vars map[string]string, dir string, depth int) {
	if rd.left -= len(line); rd.left < 0 {
		rd.Unread = true
		return
	}
	cmds, err := shell.Split(line)
	if err != nil {
		return
	}
	expand := func(w string, lookup func(string) (string, bool)) (string, bool) {
		if rd.left < 0 {
			rd.Unread = true
			return unknown, false
		}
		v, ok := expand(w, lookup)
		if rd.left -= len(w) + len(v); len(v) > maxWord {
			rd.left = -1
			return unknown, false
		}
		return v, ok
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
		if rd.Unread {
			return
		}
		if rd.scripts != nil && rd.scripts.inside && c.Maybe {
			continue
		}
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
		upTo := make([]int, 0, len(words)) // of each word, how many arguments it and those before it give
		for _, w := range words {
			v, _ := expand(w, lookup)
			if fs := strings.Fields(v); strings.HasPrefix(w, "$") && !strings.HasPrefix(w, "$(") && len(fs) > 1 { // no quotes: its parts are words
				args = append(args, fs...)
			} else {
				args = append(args, v)
			}
			upTo = append(upTo, len(args))
		}
		var targets []string
		for _, t := range c.Redirects {
			if v, ok := expand(t, lookup); ok && !quiet(v) {
				targets = append(targets, v)
			}
		}
		all := len(args)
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
		if len(args) > 1 && shell.Program(args[0]) == "git" {
			rd.Ran = append(rd.Ran, Ran{Args: args, Dir: gitAt, Astray: gitAt == unknownDir})
		}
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
				rd.git(gitAt, args, vars)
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
		if rd.scripts != nil {
			rd.scripts.feed(c, args, written, func(t string) (string, bool) {
				v, ok := expand(t, lookup)
				return join(dir, v), ok && (isAbs(v) || dir != unknownDir)
			})
		}
		if n := all - len(args); depth == 0 && len(args) > 0 && path.Base(args[0]) == "se" && n >= 0 {
			k := len(c.Words) - len(words) + slices.IndexFunc(upTo, func(to int) bool { return to > n })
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
		if f, ps := shell.Script(args); rd.scripts != nil && f != "" && isKnown(f) && (isAbs(f) || at != unknownDir) && depth < maxDepth {
			if text, ok := rd.scripts.take(join(at, f), ps); ok {
				was := rd.scripts.inside
				rd.scripts.inside = true
				rd.line(text, maps.Clone(vars), at, depth+1)
				rd.scripts.inside = was
			}
		}
	}
}

// maxTurns bounds the turns of a loop that the guard reads, and maxValues the values of its variable.
const maxTurns, maxValues = 16, 64

// maxValue is the longest value that a loop's variable gets from itself: no name of a file is longer.
const maxValue = 4096

// reset gives the values of a loop's variable n after the command c: those it had, for the command may not run, and
// each that c gives it, which may be made of one before (F=$F.txt).
func reset(n string, vs []string, c shell.Simple) []string {
	var self *regexp.Regexp
	for _, w := range c.Words {
		to, ok := strings.CutPrefix(w, n+"=")
		if !ok {
			continue
		}
		if self == nil {
			self = regexp.MustCompile(`\$\{` + regexp.QuoteMeta(n) + `\}|\$` + regexp.QuoteMeta(n) + `\b`)
		}
		for _, v := range slices.Clone(vs) {
			if x := self.ReplaceAllLiteralString(to, v); len(x) <= maxValue && len(vs) < maxValues && !slices.Contains(vs, x) {
				vs = append(vs, x)
			}
		}
	}
	return vs
}

// turned gives the commands with each command of a for loop once per turn: before it stands an assignment of the loop's
// variable, with each value that the line gives it. After a loop, and for cd, whose folder each turn takes from the call's own, the
// variable is unknown.
func turned(cmds []shell.Simple) []shell.Simple {
	values := map[string][]string{}
	var out []shell.Simple
	set := func(n, v string) { out = append(out, shell.Simple{Words: []string{n + "=" + v}, Ends: []int{0}}) }
	for _, c := range cmds {
		if len(c.Words) > 3 && c.Words[0] == "for" && c.Words[2] == "in" {
			values[c.Words[1]] = c.Words[3:min(len(c.Words), 3+maxTurns)]
			set(c.Words[1], "$(")
		}
		for n := range values {
			values[n] = reset(n, values[n], c)
		}
		var names []string // the loops' variables in the command
		for _, n := range slices.Sorted(maps.Keys(values)) {
			if slices.ContainsFunc(slices.Concat(c.Words, c.Redirects), func(w string) bool {
				return strings.Contains(w, "$"+n) || strings.Contains(w, "${"+n)
			}) {
				names = append(names, n)
			}
		}
		if len(names) == 0 || slices.ContainsFunc(c.Words, moves) {
			out = append(out, c)
			continue
		}
		for _, n := range names { // each has its last value while another turns
			if vs := values[n]; len(vs) > 0 {
				set(n, vs[len(vs)-1])
			}
		}
		for _, n := range names {
			for _, v := range values[n] {
				set(n, v)
				out = append(out, c)
			}
		}
		for _, n := range names {
			set(n, "$(")
		}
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

// git reads a git command in the repository: the entries with {dev} or {release} it matches, and whether it commits.
// In a folder at that nobody knows the push may be of a new repository (mktemp -d): the hook of Git knows it.
func (rd *Reading) git(at string, args []string, vars map[string]string) {
	for _, e := range rd.commands {
		if ok, target, _ := Match(e.Match, args, vars); ok && at != unknownDir && target != "" {
			rd.Hits = append(rd.Hits, Hit{Entry: e, words: args, target: target})
		}
	}
	sub, _, _ := gitSub(args[1:])
	rd.Commits = rd.Commits || sub == "commit"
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
		to, g, all = &rd.Updates, commitOptions(), []string{"a", "all"}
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

// commitOptions is the grammar of git commit.
func commitOptions() grammar {
	return grammar{short: "mFCct", optional: "Su", long: "message file reuse-message reedit-message template author date fixup squash cleanup trailer pathspec-from-file"}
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

// strip removes the prefixes (env, timeout, xargs, exec, sudo and the like, and what shell.Launched counts) with their options,
// assignments and the duration of timeout. The assignments go into vars; `env -u` removes one; `env -S` splits
// its string into the words of the command. chdirs are the folders `env -C` and `sudo -D` (--chdir) move the
// command to (with uv --directory and go -C before a tool), in their order; outs are the files `time -o` (--output) writes.
func strip(args []string, vars map[string]string) (rest, chdirs, outs []string) {
	for len(args) > 0 && !shell.Looked(args) {
		if n, dir := shell.Launched(args); n > 0 {
			if dir != "" {
				chdirs = append(chdirs, dir)
			}
			args = args[n:]
			continue
		}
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
			if reaches(p, in) && tr.takes(path.Base(in)) && (folder && !strings.HasPrefix(e.Match, ".git/") || !tr.untracked) {
				add(e, e.Match)
			}
		}
	}
}
