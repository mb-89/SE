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
	"sync"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/sentinel/shell"
)

// quiet are the redirect targets that write no file.
func quiet(w string) bool {
	return oneOf("/dev/null /dev/stdout /dev/stderr /dev/tty", w)
}

// maxDepth bounds the shells within shells the sentinel reads (sh -c "sh -c '...'").
const maxDepth = 8

// Reading is what the sentinel reads in one shell line.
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

	Calls []Call // the calls of se, in their order
	Ran   []Ran  // the commands that can send something to another computer, in their order (send.go)

	Unread bool // the line has too much to read

	wrote    []string // the files whose text the line has changed so far, as targets are given
	paths    []Entry  // the paths of the repository a rule guards
	commands []Entry  // the commands the rules match: here those with a target, which count the folder
	start    string   // the absolute folder that the line starts in; "": not known
	left     int      // the text that the sentinel still puts into the line
	// rel gives the path in the repository of a path as targets are given; false outside the repository
	rel func(t string) (string, bool)
}

// Written reads a write of the file t by a tool that writes one file, against the entries paths.
func Written(t string, rel func(string) (string, bool), paths []Entry) Reading {
	rd := Reading{Targets: []string{t}, rel: rel, paths: paths}
	rd.guarded([]string{t}, nil, nil, nil)
	return rd
}

// Line is a line that a shell runs. Pwsh: that shell is PowerShell.
// Dir is the absolute folder that it starts in; "": not known.
type Line struct {
	Text string
	Pwsh bool
	Dir  string
}

// Of gives the line that the action runs, whatever shell tool it is; false: it runs none.
func Of(a *msg.Action) (Line, bool) {
	return Line{Text: strings.Join(a.Args, " "), Pwsh: slices.Contains([]string{"pwsh", "powershell"}, shell.Program(a.Tool)), Dir: a.Cwd}, shell.Shell(a.Tool) && len(a.Args) > 0
}

// Standing gives the hits that stand. One of {dev} or {release} stands when the push names the default branch, or the release branch
// rel, as its target. In a project that se-flow manages (flow) each usual name of a default branch stands for it. A push that names no branch, and a commit, are judged where they
// happen, by the hooks of Git.
func (rd Reading) Standing(g sio.VersionControl, rel string, flow func() bool) []Hit {
	var out []Hit
	devs := sync.OnceValue(func() []string { // asked once for all the pushes of the line
		if d, _, err := g.DefaultBranch(); err == nil {
			return []string{d}
		}
		if flow() {
			return []string{"main", "master"}
		}
		return nil
	})
	for _, h := range rd.Hits {
		if h.Line == "" && h.Path == "" {
			h.Line = strings.Join(h.words, " ")
		}
		if h.target != "" {
			defs, what := []string{rel}, "the release branch"
			if h.target == devBranch {
				defs, what = devs(), "the default branch"
			}
			i := slices.IndexFunc(defs, func(d string) bool { return slices.ContainsFunc(h.words, func(w string) bool { return pushes(w, d) }) })
			if i < 0 {
				continue
			}
			h.Cause += ": " + shown(strings.Join(h.words, " ")) + " writes " + defs[i] + ", " + what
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

// shown gives a text for a person: an ellipsis stands for what the sentinel cannot read.
func shown(s string) string { return strings.ReplaceAll(s, unknown, "…") }

// Read reads a shell line against the entries paths and commands, each simple command with the variables set before
// it in the line and the known environment env; rel places a path in the repository.
func Read(l Line, env map[string]string, rel func(string) (string, bool), paths, commands []Entry) Reading {
	rd := Reading{rel: rel, paths: paths, commands: commands, left: maxText}
	vars := maps.Clone(env)
	if vars == nil {
		vars = map[string]string{}
	}
	if h := sio.HomeOn("", vars); h != "" { // bash sets HOME where the daemon's environment has none
		vars["HOME"] = h
	}
	if delete(vars, "PWD"); isAbs(l.Dir) { // not that of the daemon
		rd.start = clean(l.Dir)
		vars["PWD"] = rd.start
	}
	if !l.Pwsh {
		rd.line(l.Text, vars, "", 0)
		return rd
	}
	rd.line(FromPwsh(l.Text), vars, "", 0)
	rd.placed(l.Text)
	return rd
}

// maxText bounds the text that the sentinel reads of one line, with all the values that it puts in: variables can hold variables.
const maxText = 1 << 22

// value is expandWith, and counts the text that it puts in.
func (rd *Reading) value(w string, lookup func(string) (string, bool), sub func(raw string) string) (string, bool) {
	if rd.left < 0 {
		rd.Unread = true
		return unknown, false
	}
	v, ok := expandWith(w, lookup, sub)
	if rd.left -= len(w) + len(v); v == tooLong {
		rd.left = -1
	}
	return v, ok
}

// line reads a shell line into rd. dir is the folder the line runs in, relative to the call's folder ("" for that
// folder, unknownDir after a cd the sentinel cannot follow); depth counts the shells (-c), evals and substitutions around it.
func (rd *Reading) line(line string, vars map[string]string, dir string, depth int) {
	if rd.left -= len(line); rd.left < 0 {
		rd.Unread = true
		return
	}
	cmds, err := shell.Split(line, false)
	if err != nil {
		return
	}
	expand := func(w string, lookup func(string) (string, bool)) (string, bool) {
		return rd.value(w, lookup, func(string) string { return unknown })
	}
	lookup := func(n string) (string, bool) {
		v, ok := vars[n]
		return v, ok
	}
	type frame struct {
		dir  string
		vars map[string]string
	}
	var pipe Given // what the command before gives on its standard output
	sends := sender.MatchString(line)
	var left []string     // the folders that pushd left
	var subshells []frame // the folder and the variables before each open subshell: they come back at its end
	for _, c := range turned(cmds) {
		if rd.Unread {
			return
		}
		if n := len(subshells); c.Sub > 0 {
			subshells = append(subshells, frame{dir, maps.Clone(vars)})
			pipe = Given{Unread: true}
			continue
		} else if c.Sub < 0 {
			if n > 0 {
				dir, vars, subshells = subshells[n-1].dir, subshells[n-1].vars, subshells[:n-1]
			}
			pipe = Given{Unread: true}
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
		if len(words) > 0 {
			if n, v, ok := strings.Cut(words[0], "+="); ok { // it puts more behind the value
				if _, _, is := assignment(n + "="); is {
					if more, _ := expand(v, lookup); vars[n] != "" {
						vars[n] += more
					} else {
						delete(vars, n) // what stood there is not known
					}
					words = words[1:]
				}
			}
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
		all := args
		var targets []string
		for _, t := range c.Redirects {
			if v, ok := expand(t, lookup); ok && !quiet(v) {
				targets = append(targets, v)
			}
		}
		args = args[shell.Opening(args):]
		in := Given{Unread: true}
		if sends {
			in = rd.input(c, pipe, vars, dir, depth)
		}
		if !sends {
			pipe = in
		} else if len(args) > 0 { // an assignment alone stands between the turns of a loop too
			if out := rd.given(args, in, dir); c.Again {
				pipe = pipe.and(out)
			} else {
				pipe = out
			}
		} else if len(words)+len(c.In) > 0 { // the end of a group or a loop: each command in it wrote
			pipe = Given{Unread: true}
		}
		args, chdirs, outs := strip(args, vars)
		at := dir // the folder the command runs in: env -C and sudo -D move it for the command alone
		for _, d := range chdirs {
			at = cd(at, []string{d}, "")
		}
		var written, astray []string // the files the command writes; those after a cd the sentinel cannot follow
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
				rd.Gone = slices.DeleteFunc(rd.Gone, func(g string) bool { return g == t }) // it is written again
				written = append(written, t)
			}
		}
		ef := effects(args)
		add(dir, targets) // the shell opens a redirect in its own folder
		add(at, outs)     // time -o
		add(at, ef.writes)
		var trees []tree
		if at != unknownDir {
			for _, t := range ef.gone {
				if isKnown(t) {
					rd.Gone = append(rd.Gone, join(at, t))
				}
			}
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
		if len(args) > 1 && slices.Contains([]string{"git", "gh", "node", "curl", "wget"}, shell.Program(args[0])) {
			rd.Ran = append(rd.Ran, Ran{Args: args, Dir: gitAt, Astray: gitAt == unknownDir, Host: vars["GH_HOST"], In: in, wrote: rd.wrote[:len(rd.wrote):len(rd.wrote)]}.filled(rd, c, words, all, vars, dir, depth))
		}
		if len(args) > 0 && shell.Program(args[0]) == "git" {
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
		if len(args) == 0 || !oneOf("mkdir rmdir rm touch chmod chown chgrp", shell.Program(args[0])) { // these leave the text of a file
			rd.wrote = append(rd.wrote, written...)
		}
		var back []string
		for _, t := range gitWrites(args) { // the settings check only: git's own changes elsewhere stay allowed
			if gitAt != unknownDir {
				back = append(back, join(gitAt, t))
			}
		}
		rd.guarded(written, back, astray, trees)
		if len(args) == 0 {
			continue
		}
		if prog := shell.Program(args[0]); prog == "se" || strings.Contains(args[0], unknown) { // the second can be se: each project below judges it
			x := Call{Words: args[1:], Dir: at, Astray: at == unknownDir || prog != "se"}
			if k := len(c.Words) - len(args); depth == 0 && !split && k >= 0 && prog == "se" {
				if v, ok := expand(c.Words[k], lookup); ok && v == args[0] { // an option can be put into the line here
					x.end = c.Ends[k]
				}
			}
			rd.call(x)
		}
		if moves(args[0]) {
			dir, left = enter(dir, left, args, vars["HOME"])
			if delete(vars, "PWD"); rd.start != "" && dir != unknownDir {
				vars["PWD"] = join(rd.start, dir)
			}
			continue
		}
		if gitAt != unknownDir && !slices.Contains(rd.Places, gitAt) {
			rd.Places = append(rd.Places, gitAt)
		}
		if oneOf("export declare local readonly typeset", args[0]) {
			for _, a := range args[1:] {
				if n, v, ok := assignment(a); ok {
					vars[n] = v
				}
			}
			continue
		}
		if oneOf("read mapfile readarray", args[0]) || args[0] == "printf" && len(args) > 2 && args[1] == "-v" { // it gives them a value that nobody reads
			for _, a := range args[1:] {
				delete(vars, a)
			}
		}
		if inner, ok := shell.Wrapped(args); ok {
			if depth < maxDepth {
				rd.line(inner, maps.Clone(vars), at, depth+1)
			}
			continue
		}
	}
}

// maxTurns bounds the turns of a loop that the sentinel reads.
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
		for i, v := range values[name] {
			set(name, v)
			c.Again = i > 0
			out = append(out, c)
		}
		set(name, "$(")
	}
	return out
}

// WithChat gives the shell line with ` --chat <chat>` after each se it runs (CR-13 #815), read with the environment
// env: se reads it as the agent's chat; every other command stays as it was typed, so the person's permission rules of the
// harness still read it. Inside sh -c or eval the door cannot place it: such an se runs as the person's.
func WithChat(line Line, env map[string]string, chat string) string {
	if chat == "" {
		return line.Text
	}
	at := map[int][]string{}
	for _, c := range Calls(line, env) {
		if c.end > 0 {
			at[c.end] = []string{chat}
		}
	}
	return with(line.Text, at, " --chat ")
}

// Call is a call of se in the line.
type Call struct {
	Words  []string // the words after se
	Dir    string   // the folder that it works in, as targets are given; "" is the call's own
	Astray bool     // the folder is not known, or the program can be another one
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

// placed gives the calls of se their places in the line text of PowerShell: the line that was read is another one (FromPwsh). Where the
// two do not tell the same calls, none has a place.
func (rd *Reading) placed(text string) {
	var ends []int
	cmds, _ := shell.Split(text, true)
	for _, c := range cmds {
		if len(c.Words) > 0 && shell.Program(strings.Trim(c.Words[0], `"'`)) == "se" {
			ends = append(ends, c.Ends[0])
		}
	}
	n := 0
	for i := range rd.Calls {
		if rd.Calls[i].end > 0 {
			if n < len(ends) {
				rd.Calls[i].end = ends[n]
			}
			n++
		}
	}
	for i := range rd.Calls {
		if n != len(ends) {
			rd.Calls[i].end = 0
		}
	}
}

// Calls gives the calls of se in the shell line, read with the environment env.
func Calls(line Line, env map[string]string) []Call {
	return Read(line, env, func(string) (string, bool) { return "", false }, nil, nil).Calls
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
// or all with --all and no path. A path that the sentinel cannot read is left out.
func (rd *Reading) adds(at string, args []string) {
	sub, rest, _ := gitSub(args[1:])
	to, g, all := &rd.Adds, grammar{long: "chmod pathspec-from-file"}, []string{"A", "all"}
	switch sub {
	case "add", "stage":
		if g.read(rest).has("u", "update") {
			to, all = &rd.Updates, []string{"u", "update"}
		}
	case "commit":
		to, g, all = &rd.Updates, grammar{short: "mFCct", long: "message file reuse-message reedit-message template author date fixup squash cleanup"}, []string{"a", "all"}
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

// unknownDir is the folder of a line after a cd the sentinel cannot follow (cd -, cd with no HOME known).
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
// targets are given, with the shell's patterns); of the files written after a cd the sentinel cannot follow, whose folder
// may be the root (any such path there); of the files a removal of whole folders may take (rm, mv, find -delete and the
// like: the folders that hold the paths, and their name tests). back are the files that git writes from its store. A file entry is a tracked file: a removal of untracked
// files leaves it; a folder entry holds local files (C41).
func (rd *Reading) guarded(written, back, astray []string, trees []tree) {
	add := func(e Entry, p, taken string) { rd.Hits = append(rd.Hits, Hit{Entry: e.At(p), Taken: taken}) }
	for i, t := range slices.Concat(written, back) {
		p, ok := rd.rel(t)
		if !ok {
			continue
		}
		if e := Named(rd.paths, path.Clean(p)); e != nil {
			switch gone := slices.Contains(rd.Gone, t); {
			case e.Edits && (gone || i >= len(written)): // no edit: a removal, or git that brings back what was committed
			case gone:
				add(*e, p, t)
			default:
				add(*e, p, "")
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
			if !e.Edits && reaches(p, in) && tr.takes(path.Base(in)) && (folder && !strings.HasPrefix(e.Match, ".git/") || !tr.untracked) { // a removal is no edit
				add(e, e.Match, tr.dir)
			}
		}
	}
}
