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
	Ran     []Ran       // the commands that can send something to another computer, in their order (send.go)

	paths    []Entry // the paths of the repository a rule guards
	commands []Entry // the commands the rules match
	Calls    []Call  // the calls of se, in their order
	branch   string  // the branch the line switched to (moved), for the git commands after it
	moved    bool
	made     []string // the tags that the line made, for the pushes after it
	// rel gives the path in the repository of a path as targets are given; false outside the repository
	rel func(t string) (string, bool)
	// there says whether a path, as targets are given, is a folder now; nil: each is
	there func(t string) bool
	news  []string // the folders that the line makes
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
func shown(s string) string { return strings.ReplaceAll(s, unknown, "…") }

// hasBranch says whether the branch b is there.
func hasBranch(g sio.VersionControl, b string) bool {
	_, err := g.Head("refs/heads/" + b)
	return err == nil
}

// Read reads a shell line against the entries paths and commands, each simple command with the variables set before
// it in the line and the known environment env; rel places a path in the repository, and there says whether one is a
// folder now (nil: each is).
func Read(line string, env map[string]string, rel func(string) (string, bool), there func(string) bool, paths, commands []Entry) Reading {
	rd := Reading{rel: rel, there: there, paths: paths, commands: commands}
	vars := maps.Clone(env)
	if vars == nil {
		vars = map[string]string{}
	}
	if h := sio.HomeOn("", vars); h != "" { // bash sets HOME where the daemon's environment has none
		vars["HOME"] = h
	}
	rd.line(line, vars, "", fall{}, 0)
	return rd
}

// line reads a shell line into rd. dir is the folder the line runs in, relative to the call's folder ("" for that
// folder, unknownDir after a cd the guard cannot follow), fell where else; depth counts the shells (-c), evals and substitutions around it.
func (rd *Reading) line(line string, vars map[string]string, dir string, fell fall, depth int) {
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
		fell fall
	}
	op, strict, tested := "", false, false // strict: set -e, so nothing runs after a cd that fails; tested: test or [ came before
	first := frame{dir: dir, fell: fell}   // the folder at the start of a list: a & after the list leaves the shell there
	var left []string                      // the folders that pushd left
	var subshells []frame                  // the folder and the variables before each open subshell: they come back at its end
	for _, c := range turned(cmds) {
		if n := len(subshells); c.Sub > 0 {
			subshells = append(subshells, frame{dir, maps.Clone(vars), fell})
			continue
		} else if c.Sub < 0 {
			if n > 0 {
				dir, vars, fell, subshells = subshells[n-1].dir, subshells[n-1].vars, subshells[n-1].fell, subshells[:n-1]
			}
			op = c.Op
			continue
		}
		fell.after(op, c.Words)
		if op != "&&" && op != "||" && !strings.HasPrefix(op, "|") {
			first = frame{dir: dir, fell: fell}
		}
		before := op
		op = c.Op
		for _, w := range slices.Concat(c.Words, c.Redirects) { // the shell runs their substitutions first
			for _, in := range shell.Substitutions(w) {
				if depth < maxDepth {
					rd.line(in, maps.Clone(vars), dir, fell, depth+1)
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
		stood := rd.stands(at, fell)
		for _, k := range stood { // a file that the project guards, where the cd may have failed
			for _, t := range slices.Concat(targets, outs, ef.writes) {
				if isKnown(t) && !isAbs(t) {
					written = append(written, join(k, t))
				}
			}
		}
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
		var also []string // the other folders in which the command may work
		for _, k := range stood {
			if k, _ = gitFolder(k, args); k != unknownDir {
				also = append(also, k)
			}
		}
		if gitAt == unknownDir && at != unknownDir && isPush(args) { // git -C $X push: nobody takes a push back
			also = append(also, at)
		}
		if len(args) > 1 && oneOf("git gh node", program(args[0])) {
			rd.Ran = append(rd.Ran, Ran{Args: args, Dir: gitAt, Astray: gitAt == unknownDir || len(also) > 0, Host: vars["GH_HOST"], Line: line})
		}
		if len(args) > 0 && program(args[0]) == "git" {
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
			in = in && (gitAt != unknownDir || at == unknownDir) // a git command in this repository
			for _, k := range also {
				_, own := rd.rel(k)
				in = in || own
			}
			if in {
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
		if gitAt != unknownDir && len(stood) == 0 {
			for _, f := range makes(args, ef.writes) {
				rd.news = append(rd.news, join(gitAt, f))
			}
		}
		end := 0
		if k := len(c.Words) - len(args); depth == 0 && !split && len(args) > 0 && program(args[0]) == "se" && k >= 0 {
			if v, ok := expand(c.Words[k], lookup); ok && v == args[0] {
				end = c.Ends[k]
			}
		}
		if len(args) > 0 && program(args[0]) == "se" {
			rd.call(Call{Words: args[1:], Dir: at, Astray: at == unknownDir || len(stood) > 0, end: end})
		}
		if len(args) == 0 {
			continue
		}
		if moves(args[0]) {
			if strings.HasPrefix(before, "|") && before != "||" || c.Op == "|" || c.Op == "|&" { // a part of a pipe is a shell of its own
				continue
			}
			stood := rd.stands(dir, fall{from: fell.from, never: fell.never, maybe: fell.maybe})
			next := fall{from: stood, never: strict && c.Words[0] == args[0], maybe: before == "||" || before == "&&" && tested, waits: before != "||"}
			for _, k := range stood { // a cd from there
				if k, _ = enter(k, nil, args, vars["HOME"]); k != unknownDir && !isAbs(args[len(args)-1]) {
					next.from, next.maybe, next.waits = append(next.from, k), true, false
				}
			}
			if dir != unknownDir {
				next.from = append(next.from, dir)
			}
			dir, left = enter(dir, left, args, vars["HOME"])
			next.waits = next.waits && dir != unknownDir
			fell = next
			if c.Op == "&" {
				dir, fell = first.dir, first.fell
			}
			continue
		}
		if c.Op == "&" {
			dir, fell = first.dir, first.fell
		}
		tested = oneOf("test [ [[ false !", args[0])
		if args[0] == "set" && len(args) > 1 {
			strict = args[1] == "-o" && slices.Contains(args[2:], "errexit") || errexit.MatchString(args[1])
		}
		for _, p := range append(also, gitAt) {
			if p != unknownDir && !slices.Contains(rd.Places, p) {
				rd.Places = append(rd.Places, p)
			}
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
				rd.line(inner, maps.Clone(vars), at, fell, depth+1)
			}
			continue
		}
		for _, e := range rd.commands {
			if e, ok := e.Meets(args, vars); ok {
				e.Cause, e.Remedy = shown(e.Cause), shown(e.Remedy)
				rd.Hits = append(rd.Hits, Hit{Entry: e, words: args})
			}
		}
	}
}

// fall is where the shell may stand after a cd, beside the folder that the cd names. A cd to a folder that is not there
// fails, and what follows it after ; or a line break still runs, in the folder before.
type fall struct {
	from  []string // the folders before the cd
	waits bool     // nothing ran yet that runs also when the cd failed: only && came after it
	never bool     // the line ends when the cd fails
	maybe bool     // the cd runs only when a command before it fails, or a test holds
}

// errexit is the option of set with which a line ends at the first command that fails.
var errexit = regexp.MustCompile(`^-[a-zA-Z]*e`)

// after takes the operator op between the last command and the next one, words.
func (f *fall) after(op string, words []string) {
	if len(f.from) == 0 || !f.waits || op == "" {
		return
	}
	if op == "&&" || op == "||" { // set -e lets a command of such a list fail
		f.never = false
	}
	if op == "&&" {
		return
	}
	f.waits = false
	if op == "||" && len(words) > 0 && oneOf("exit return die", words[0]) { // cd x || exit 1
		f.never = true
	}
}

// stands gives the folders in which a command at dir can run in place of dir. After a cd that the guard cannot follow it is
// each one before it: an unknown folder never frees an act.
func (rd *Reading) stands(dir string, f fall) []string {
	if dir == unknownDir {
		return slices.Clone(f.from)
	}
	if f.waits || f.never && !f.maybe || len(f.from) == 0 || rd.there == nil || rd.there(dir) && !f.maybe {
		return nil
	}
	under := func(a, b string) bool { return a == b || strings.HasPrefix(a, strings.TrimSuffix(b, "/")+"/") }
	if slices.ContainsFunc(rd.news, func(t string) bool { return under(t, dir) || under(dir, t) }) && !f.maybe {
		return nil // the line made it
	}
	return slices.Clone(f.from)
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
func Calls(line string, env map[string]string, there func(t string) bool) []Call {
	return Read(line, env, func(string) (string, bool) { return "", false }, there, nil, nil).Calls
}

// WithProject gives the line with ` --in <project>` after each call of cs that of names one project for. A call that stands in
// a loop with several folders, and one inside sh -c, gets none.
func WithProject(line string, cs []Call, of func(c Call) string) string {
	at := map[int][]string{}
	for _, c := range cs {
		if c.end > 0 {
			at[c.end] = append(at[c.end], of(c))
		}
	}
	return with(line, at, " "+cli.InOption+" ")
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
func WithChat(line string, env map[string]string, chat string) string {
	if chat == "" {
		return line
	}
	at := map[int][]string{}
	for _, c := range Calls(line, env, nil) {
		if c.end > 0 {
			at[c.end] = []string{chat}
		}
	}
	return with(line, at, " --chat ")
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
		prog := program(args[0])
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
