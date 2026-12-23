package line

import (
	"errors"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"se/internal/process/guards/shell"
)

// The guard does not know which command of a line works, so it reads a line twice (Read). walk.straight takes the commands in their order
// and follows each cd as if it worked: every rule is asked there. walk.list reads the line as the shell does and keeps every folder in which
// the shell may stand: a cd that surely works takes their place, any other cd adds to them. What the project guards (a push, a commit, a
// settings file) is judged in each one; the other rules only where that is one folder, for a doubt about a folder is no write outside.
// Each part of the line has a call of its own there, so what a ( ), a pipe or a & moves ends with it.

// place is a folder in which the shell may stand, relative to the call's folder: "" for that folder, unknownDir after a cd that the guard
// cannot follow. old is the known folder before it, for cd -, and the best guess for an unknown one (unknownDir: there is none). left are
// the folders that pushd left there, the last one at the end. mild: the shell stands here only when a cd to a temporary folder fails, or
// the line makes the folder. A push, a commit and a file count there as anywhere, a removal of whole folders does not.
type place struct {
	dir, old string
	left     []string
	mild     bool
}

// near is the last folder that the guard knows.
func (p place) near() string {
	if p.dir == unknownDir {
		return p.old
	}
	return p.dir
}

// path gives the path t of a command that runs in the place p. sure is false when the guard does not know the folder: the path then hangs
// on the last one known.
func (p place) path(t string) (at string, sure bool) {
	switch {
	case isAbs(t):
		return clean(t), true
	case p.dir == unknownDir || leaves(p.dir, t):
		return join(p.old, t), false
	}
	return join(p.dir, t), true
}

// to is the place after a move to the folder dir. No system takes a path longer than maxPath.
func (p place) to(dir string) place {
	switch {
	case dir == ".":
		dir = ""
	case len(dir) > maxPath:
		dir = unknownDir
	}
	return place{dir: dir, old: p.near(), left: p.left}
}

// enter gives the place after a command that moves from p; home is HOME.
func (rd *Reading) enter(p place, args []string, home string) place {
	n := len(p.left)
	q := p.to(unknownDir)
	switch args[0] {
	case "cd":
		if len(args) == 2 && args[1] == "-" && p.old != unknownDir {
			return p.to(p.old)
		}
		return p.to(rd.cd(p.dir, args[1:], home))
	case "pushd":
		if len(args) > 1 && !turn.MatchString(args[1]) {
			q = p.to(rd.cd(p.dir, args[1:], home))
			q.left = append(slices.Clone(p.left), p.dir)
		} else if len(args) == 1 && n > 0 { // the two change places
			q = p.to(p.left[n-1])
			q.left = append(slices.Clone(p.left[:n-1]), p.dir)
		}
	case "popd":
		if len(args) == 1 && n > 0 {
			q = p.to(p.left[n-1])
			q.left = p.left[:n-1]
		}
	}
	return q
}

// spots are the places in which the shell may stand.
type spots []place

// maxSpots bounds the places that the guard keeps apart, and maxWork its work for a line: one for each step to a command, for each command
// that it judges in one place, and for each bytesOfWork of text. A line with more is read straight, up to maxStraight. The longest of
// 23,000 lines of agents took less than three quarters of it.
const (
	maxSpots    = 32
	maxWork     = 1000
	maxStraight = 3000
	bytesOfWork = 2000
	maxPath     = 4096
)

// errWork ends the reading of a line that has more work than that, and errGrammar that of one that the guard reads otherwise than the shell.
var (
	errWork    = errors.New("the line has too much to read")
	errGrammar = errors.New("the line has a word of the grammar that the guard does not expect")
)

// maxTogether bounds the turns of one command that uses the variables of several loops.
const maxTogether = 64

// closers are the words of bash that start no command: they go on with a compound command, or end it.
const closers = "then do elif else fi done esac }"

// with adds the places of t.
func (s spots) with(t spots) spots {
	s = s[:len(s):len(s)]
	for _, p := range t {
		if !slices.ContainsFunc(s, func(q place) bool {
			return q.dir == p.dir && q.old == p.old && q.mild == p.mild && slices.Equal(q.left, p.left)
		}) {
			s = append(s, p)
		}
	}
	if len(s) > maxSpots {
		panic(errWork)
	}
	return s
}

// lost says whether the guard does not know one of the folders.
func (s spots) lost() bool {
	return slices.ContainsFunc(s, func(p place) bool { return p.dir == unknownDir })
}

// folders gives a place for each folder. One that nobody knows may be the last one known, and the folder of the call when the line does not
// make it.
func (s spots) folders() spots {
	var out spots
	for _, p := range s {
		if p.left = nil; p.dir == unknownDir && !p.mild {
			out = out.with(spots{p, {dir: unknownDir}})
		} else {
			if p.dir != unknownDir {
				p.old = unknownDir
			}
			out = out.with(spots{p})
		}
	}
	return out
}

// state is where the shell may stand after a command that worked, and after one that failed; with none, the line does not get there.
type state struct{ ok, no spots }

// same is the state after a command that leaves the shell where it is.
func same(s spots) state { return state{s, s} }

// with adds the places of t.
func (s state) with(t state) state { return state{s.ok.with(t.ok), s.no.with(t.no)} }

// all gives the places of both.
func (s state) all() spots { return s.ok.with(s.no) }

// loop is the variable of a for loop with its values.
type loop struct {
	name   string
	values []string
}

// walk reads the commands of one line, or of the body of a function.
type walk struct {
	rd    *Reading
	kind  shell.Kind
	vars  map[string]string
	loops []loop
	depth int // the shells, evals and substitutions around it
	cmds  []shell.Simple
	i     int
	c     shell.Simple // the command at i, without the words of the grammar that are read

	open   int   // the parentheses around the command
	single bool  // the list of && and || that ended has one command only, and so has the group that ended it
	strict bool  // set -e: nothing runs after a command that fails
	inside bool  // the body of a function
	round  bool  // the body of a loop
	quits  state // where return leaves the function
	leaves spots // where break and continue leave the loop
	far    spots // where break 2 does: it may be any loop around
}

func (w *walk) more() bool { return w.i < len(w.cmds) }

// to goes to the command i.
func (w *walk) to(i int) {
	w.rd.work(1)
	w.i, w.c = i, shell.Simple{}
	if w.more() {
		w.c = w.cmds[i]
	}
}

// word gives the first word that is left of the command, where bash looks for the words of its grammar. A foreach of PowerShell is a for.
func (w *walk) word() string {
	if c := w.c.Words; len(c) == 0 || w.kind != shell.Bash && (len(c) < 4 || c[0] != "for" || c[2] != "in") {
		return ""
	}
	return w.c.Words[0]
}

// skip leaves out n words of the grammar, and the command when it has no more.
func (w *walk) skip(n int) {
	w.rd.work(1)
	w.c.Words, w.c.Ends = w.c.Words[n:], w.c.Ends[n:]
	if len(w.c.Words)+len(w.c.Redirects) == 0 {
		w.to(w.i + 1)
	}
}

// at says whether the command starts with one of the words until, or ends the parentheses or the block that is open.
func (w *walk) at(until string) bool {
	switch {
	case w.c.Sub == -shell.Block:
		return until == "}"
	case w.c.Sub < 0:
		return w.open > 0
	}
	return w.word() != "" && oneOf(until, w.word())
}

// end reads the word that ends a compound command, whose redirects open in the places at, and gives the operator after it.
func (w *walk) end(word string, at spots) string {
	if w.word() != word {
		panic(errGrammar)
	}
	w.c.Words, w.c.Ends = w.c.Words[1:], w.c.Ends[1:]
	if w.word() != "" && oneOf(closers, w.word()) { // fi done
		return ";"
	}
	op := w.c.Op
	w.judge(at)
	w.to(w.i + 1)
	return op
}

// list reads commands from the places at up to one of the words until.
func (w *walk) list(at spots, until string) state {
	st := same(at)
	for w.more() && !w.at(until) {
		from, vars := st.all(), w.vars
		var op string
		if st, op = w.chain(from); op == "&" { // the whole of it is a shell of its own
			st, w.vars = same(from), vars
		}
		if op == ";;" {
			break
		}
		if w.strict && w.single && w.more() && !w.at(until) {
			st.no = nil
		}
	}
	return st
}

// body is a list after which nobody asks whether its last command worked.
func (w *walk) body(at spots, until string) spots {
	st := w.list(at, until)
	if w.strict && w.single {
		return st.ok
	}
	return st.all()
}

// chain reads the commands that && and || join, and gives the operator after them.
func (w *walk) chain(at spots) (state, string) {
	st, op := w.pipe(at)
	single := w.single
	for w.more() && (op == "&&" || op == "||") {
		single = false
		var r state
		if op == "&&" {
			r, op = w.pipe(st.ok)
			st = state{r.ok, st.no.with(r.no)}
		} else {
			r, op = w.pipe(st.no)
			st = state{st.ok.with(r.ok), r.no}
		}
	}
	w.single = single
	return st, op
}

// pipe reads the commands that | joins: in bash each one is a shell of its own.
func (w *walk) pipe(at spots) (state, string) {
	not := false
	for w.word() == "!" || w.word() == "time" && len(w.c.Words) > 1 && oneOf("{ if case while until for select", w.c.Words[1]) {
		not = not != (w.word() == "!")
		w.skip(1)
	}
	w.single = true
	vars := w.vars
	w.vars = maps.Clone(vars)
	st, op := w.command(at)
	for w.more() && (op == "|" || op == "|&") {
		if w.kind == shell.Pwsh {
			at = st.all()
		} else {
			w.vars = maps.Clone(vars)
		}
		w.single = true
		if st, op = w.command(at); w.kind != shell.Pwsh {
			st, w.vars = same(at), vars
		}
	}
	if not {
		st.ok, st.no, w.single = st.no, st.ok, false
	}
	return st, op
}

// command reads one command: a simple one, or a compound one with all that is in it.
func (w *walk) command(at spots) (st state, op string) {
	strict := w.strict
	switch word := w.word(); {
	case w.c.Sub == shell.Block:
		return w.block(at, false)
	case w.c.Sub > 0:
		return w.subshell(at)
	case w.c.Sub < 0: // it closes nothing
		op = w.c.Op
		w.to(w.i + 1)
		return same(at), op
	case word == "{":
		w.skip(1)
		st = w.list(at, "}")
		return st, w.end("}", at)
	case word == "if":
		st, op = w.branches(at)
	case word == "case":
		st, op = w.cases(at)
	case word == "while" || word == "until":
		w.skip(1)
		var no spots
		out := w.again(at, func(at spots) spots {
			c := w.list(at, "do")
			if word == "until" {
				c.ok, c.no = c.no, c.ok
			}
			no = c.no
			return w.doDone(c.ok)
		})
		st, op = same(out.with(no)), w.end("done", at)
	case word == "for" || word == "select":
		sure := w.loop()
		w.judge(at)
		if w.to(w.i + 1); w.c.Sub == shell.Block {
			return w.block(at, sure)
		}
		out := w.again(at, w.doDone)
		if !sure {
			out = out.with(at)
		}
		st, op = same(out), w.end("done", at)
	case w.defines(): // after the words of the grammar: { f() { ls; }; }
		return w.define(at)
	default:
		return w.simple(at)
	}
	w.strict = w.strict && strict // a set -e in it may not have run
	return st, op
}

// loop keeps the variable of the for loop that starts here, and says whether the loop surely has a turn.
func (w *walk) loop() (sure bool) {
	c := w.c.Words
	if len(c) < 4 || c[2] != "in" {
		return false
	}
	values := c[3:]
	if v, _ := expand(c[3], looks(w.vars, w.kind)); len(values) == 1 && strings.Contains(v, shell.List) {
		values = strings.Split(v, shell.List)
	}
	if len(values) > maxTurns {
		values = append(slices.Clone(values[:maxTurns]), "$(") // nobody knows the rest
	}
	w.loops = append(slices.DeleteFunc(slices.Clone(w.loops), func(l loop) bool { return l.name == c[1] }), loop{c[1], values})
	return !strings.ContainsAny(strings.Join(values, ""), "$`*?[")
}

// doDone reads the body of a loop.
func (w *walk) doDone(at spots) spots {
	if w.word() == "do" {
		w.skip(1)
	}
	return w.body(at, "done")
}

// again reads with read what may run more than once: the second turn starts also where the first one ends.
func (w *walk) again(at spots, read func(at spots) spots) spots {
	i, c, leaves, round := w.i, w.c, w.leaves, w.round
	w.leaves, w.round = nil, true
	out := read(at)
	if all := at.with(out).with(w.leaves); len(all) > len(at) {
		w.i, w.c = i, c
		out = read(all)
	}
	out, w.leaves, w.round = out.with(w.leaves), leaves.with(w.far), round
	return out
}

// block reads a block of PowerShell, which may run, and more than once; sure: it runs.
func (w *walk) block(at spots, sure bool) (state, string) {
	from := w.i
	out := w.again(at, func(at spots) spots {
		w.to(from + 1)
		return w.list(at, "}").all()
	})
	op := w.c.Op
	if w.to(w.i + 1); !sure {
		out = at.with(out)
	}
	return same(out), op
}

// subshell reads what stands in ( ): a shell of its own.
func (w *walk) subshell(at spots) (state, string) {
	was := *w
	w.vars = maps.Clone(w.vars)
	w.open++
	w.to(w.i + 1)
	w.list(at, "")
	op := w.c.Op
	w.to(w.i + 1)
	if op == "" && w.more() && w.c.Sub == 0 && len(w.c.Words) == 0 { // the redirects behind it
		op = w.c.Op
		w.judge(at)
		w.to(w.i + 1)
	}
	was.i, was.c = w.i, w.c
	*w = was
	return same(at), op
}

// branches reads if with its elif and else.
func (w *walk) branches(at spots) (state, string) {
	var out spots
	no := at
	for w.word() == "if" || w.word() == "elif" {
		w.skip(1)
		c := w.list(no, "then")
		if w.word() == "then" {
			w.skip(1)
		}
		no = c.no
		out = out.with(w.body(c.ok, "elif else fi"))
	}
	if w.word() == "else" {
		w.skip(1)
		no = w.body(no, "fi")
	}
	return same(out.with(no)), w.end("fi", at)
}

// cases reads case: nobody knows which pattern meets.
func (w *walk) cases(at spots) (state, string) {
	out, op, words := at, w.c.Op, w.c.Words
	w.judge(at)
	w.to(w.i + 1)
	if words[len(words)-1] == "esac" {
		return same(at), op
	}
	for w.more() && w.word() != "esac" {
		for w.more() && w.c.Sub >= 0 && w.word() != "esac" { // the pattern, up to its )
			w.judge(at)
			w.to(w.i + 1)
		}
		if w.c.Sub < 0 {
			w.to(w.i + 1)
		}
		out = out.with(w.body(at, "esac"))
	}
	return same(out), w.end("esac", at)
}

// defines says whether a function starts here: f(), function f, or function f of PowerShell.
func (w *walk) defines() bool {
	words := w.c.Words
	return len(words) > 1 && strings.EqualFold(words[0], "function") || len(words) > 0 && w.brackets(w.i+1)
}

// brackets says whether ( ) with nothing in it stands at i.
func (w *walk) brackets(i int) bool {
	return w.kind == shell.Bash && i+1 < len(w.cmds) && w.cmds[i].Sub == 1 && w.cmds[i+1].Sub == -1
}

// define reads a function: its body is judged here once, and once more where the line calls it.
func (w *walk) define(at spots) (state, string) {
	n := len(w.c.Words)
	name := w.c.Words[n-1]
	if strings.EqualFold(w.c.Words[0], "function") {
		n, name = 2, w.c.Words[1]
	}
	if w.skip(n); w.brackets(w.i) {
		w.to(w.i + 2)
	}
	for w.kind == shell.Pwsh && w.more() && w.c.Sub == 0 { // its parameters
		w.judge(at)
		w.to(w.i + 1)
	}
	was, from := *w, w.i
	w.inside, w.vars = true, maps.Clone(w.vars)
	_, op := w.command(at)
	if body := slices.Clone(w.cmds[from:w.i]); len(body) > 0 {
		body[0] = was.c
		body[len(body)-1].Op = ""
		w.rd.functions[strings.ToLower(name)] = body
	}
	was.i, was.c = w.i, w.c
	*w = was
	return same(at), op
}

// simple reads a simple command.
func (w *walk) simple(at spots) (st state, op string) {
	if w.word() != "" && oneOf(closers, w.word()) {
		panic(errGrammar)
	}
	c := w.c
	turns, ends := w.judge(at)
	w.to(w.i + 1)
	for i, args := range turns {
		st = st.with(w.after(args, c, at, ends[i]))
	}
	return st, c.Op
}

// judge judges the command in each of the places at, and gives its words as the program gets them and the state after a line that it
// runs. A command that uses the variables of for loops is read once per turn, and has its words of each turn; after it, they are unknown.
func (w *walk) judge(at spots) (turns [][]string, ends []*state) {
	var used []loop
	text := strings.Join(slices.Concat(w.c.Words, w.c.Redirects), " ")
	for _, l := range w.loops {
		if strings.Contains(text, "$"+l.name) || strings.Contains(text, "${"+l.name) {
			used = append(used, l)
		}
	}
	if w.word() == "for" {
		used = nil
	}
	set := func(l loop, i int) { w.vars[l.name], _ = expand(l.values[i], looks(w.vars, w.kind)) }
	all := 1
	for _, l := range used {
		all *= len(l.values)
		set(l, 0)
	}
	var each func(used []loop)
	each = func(used []loop) {
		if len(used) == 0 {
			args, end := w.rd.one(w.c, w.kind, w.vars, at, w.depth)
			turns, ends = append(turns, args), append(ends, end)
			return
		}
		for i := range used[0].values {
			set(used[0], i)
			each(used[1:])
		}
	}
	if all <= maxTogether {
		each(used)
	} else { // each variable by itself, with the first value of the others
		for _, l := range used {
			each([]loop{l})
			set(l, 0)
		}
	}
	for _, l := range used {
		delete(w.vars, l.name)
	}
	return turns, ends
}

// straight reads the commands in their order and follows each cd as if all of them worked. It judges each one there, and in the places of at
// behind the first one.
func (w *walk) straight(at spots) state {
	here, rest := at[0], at[1:]
	type outer struct { // what stands around a ( ) or a block of PowerShell
		place
		vars map[string]string
		own  bool // what the block changes of the place ends with it: a function, a job, or a block that ends the line
	}
	var open []outer
	for ; w.more(); w.to(w.i + 1) {
		switch n := len(open); {
		case w.c.Sub == 1:
			open = append(open, outer{here, w.vars, false})
			w.vars = maps.Clone(w.vars)
		case w.c.Sub == shell.Block:
			var before string
			if w.i > 0 && len(w.cmds[w.i-1].Words) > 0 {
				before = strings.ToLower(w.cmds[w.i-1].Words[0])
			}
			open = append(open, outer{here, w.vars, oneOf("function filter start-job start-threadjob", before)})
		case w.c.Sub == -shell.Block && n > 0:
			if open[n-1].own {
				here = open[n-1].place
			}
			open = open[:n-1]
		case w.c.Sub == -1 && n > 0:
			here, w.vars, open = open[n-1].place, open[n-1].vars, open[:n-1]
		case w.c.Sub == 0:
			words := shell.Opening(w.c.Words)
			w.c.Words, w.c.Ends = w.c.Words[words:], w.c.Ends[words:]
			if w.word() == "for" {
				w.loop()
			}
			fails := w.i > 0 && w.cmds[w.i-1].Op == "||"
			turns, ends := w.judge(spots{here}.with(rest))
			if last := len(turns) - 1; ends[last] != nil {
				here = ends[last].ok[0]
			} else if args := turns[last]; len(args) > 0 && moves(args[0]) {
				if here, _ = w.move(here, args, w.c.Words); here.mild && !w.rd.over {
					here = here.to(tempDir) // walk.list asks there, and knows more
				}
			} else if len(args) > 0 && n > 0 && !fails && oneOf("exit throw", args[0]) {
				open[n-1].own = true
			}
		}
	}
	return same(spots{here}.with(rest))
}

// move gives the place after a command that moves the shell from p, with the words args as the shell gets them, and says whether the line makes
// the folder: words are the ones that the line has.
func (w *walk) move(p place, args, words []string) (place, bool) {
	q := w.rd.enter(p, args, w.vars["HOME"])
	made := w.rd.makesIt(drive(q.dir), raw(words[len(words)-1]))
	q.mild = made && q.dir == unknownDir
	return q, made
}

// give puts the arguments args of a function into the variables vars ($1), and gives those that stood there.
func give(vars map[string]string, args []string) (was []string) {
	for i := 1; i < 10; i++ {
		n := strconv.Itoa(i)
		if v, ok := vars[n]; ok {
			was = append(was, v)
		}
		if delete(vars, n); i <= len(args) {
			vars[n] = args[i-1]
		}
	}
	return was
}

// errexit reads set: whether it turns the end of a line at a failed command on or off.
func errexit(args []string) (is, on bool) {
	if len(args) < 2 || args[0] != "set" || len(args[1]) < 2 || !strings.ContainsAny(args[1][:1], "+-") {
		return false, false
	}
	if strings.HasSuffix(args[1], "o") && len(args) > 2 && args[2] == "errexit" || args[1][1] != '-' && strings.Contains(args[1], "e") {
		return true, args[1][0] == '-'
	}
	return false, false
}

// after gives the state after the simple command c with the words args, which ran in the places h; end is that after a line that it ran, if any.
func (w *walk) after(args []string, c shell.Simple, h spots, end *state) state {
	if len(args) == 0 {
		if w.kind == shell.Pwsh && strings.EqualFold(w.vars["ps_erroractionpreference"], "stop") {
			w.strict = true
		}
		if strings.Contains(strings.Join(c.Words, " "), "$(") || strings.Contains(strings.Join(c.Words, " "), "`") {
			return same(h)
		}
		return state{ok: h}
	}
	if is, on := errexit(args); is {
		w.strict = on
	}
	if len(h) == 0 { // the line does not get here
		return state{}
	}
	switch name := args[0]; {
	case moves(name):
		var st state
		var gone spots // a folder that is not there: the shell gets into it only if the guard is wrong
		for _, p := range h {
			if q, made := w.move(p, args, c.Words); made || w.rd.stands(q.dir) {
				st.ok = st.ok.with(spots{q})
				if q.dir == unknownDir && (p.dir == unknownDir || oneOf("popd -", args[len(args)-1])) { // there may be no such folder, or none to go back to
					st.no = st.no.with(spots{p})
				}
			} else {
				gone, p.mild = append(gone, q), p.mild || inTemp(q.dir) && p.dir != unknownDir
				st.no = st.no.with(spots{p})
			}
		}
		if len(st.ok) == 0 {
			st.ok = gone[:1]
		}
		return st
	case name == "exit":
		return state{}
	case name == "return" && w.inside: // outside a function it only prints an error
		q := same(h)
		if len(args) > 1 && args[1] == "0" {
			q.no = nil
		} else if len(args) > 1 {
			q.ok = nil
		}
		w.quits = w.quits.with(q)
		return state{}
	case (name == "break" || name == "continue") && w.round: // outside a loop it only prints an error
		if w.leaves = w.leaves.with(h); len(args) > 1 {
			w.far = w.far.with(h)
		}
		return state{}
	case name == "shift" || name == "set" && len(args) > 1 && (args[1] == "--" || strings.Trim(args[1][:min(1, len(args[1]))], "+-") != ""):
		give(w.vars, nil)
		return state{ok: h}
	case oneOf("true : echo printf export pwd set", name):
		return state{ok: h}
	case name == "false":
		return state{no: h}
	case w.rd.functions[strings.ToLower(name)] != nil:
		name = strings.ToLower(name)
		body := w.rd.functions[name]
		if from, ok := w.rd.calls[name]; ok { // it calls itself, which tells nothing new from the same places
			if len(from.with(h)) > len(from) {
				panic(errWork) // from others, the guard cannot follow it
			}
			return same(h)
		}
		w.rd.calls[name] = h
		own := maps.Clone(w.vars)
		was := give(own, args[1:])
		in := walk{rd: w.rd, kind: w.kind, vars: own, loops: w.loops, depth: w.depth, cmds: body, strict: w.strict, inside: true}
		in.to(0)
		st := in.list(h, "").with(in.quits)
		delete(w.rd.calls, name)
		w.strict, w.vars = in.strict, in.vars
		give(w.vars, was)
		return st
	}
	made := false
	for _, p := range h {
		if at, _ := w.rd.gitFolder(p.dir, args); at != unknownDir {
			news, sure := w.rd.makes(at, args)
			w.rd.news, made = append(w.rd.news, news...), made || sure
			for _, r := range c.Words {
				if len(news) > 0 && strings.ContainsAny(r, "$`") {
					w.rd.words = append(w.rd.words, raw(r))
				}
			}
		}
	}
	switch {
	case end != nil:
		return *end
	case made: // work in a folder that the line makes is no work in the project
		return state{ok: h}
	}
	return same(h)
}

// stands says whether the folder dir, which the line does not make, is there. The guard does not know what a command puts into a folder. Of
// an unknown folder it takes the word of the line. A temporary folder is there, and what lies in it is not.
func (rd *Reading) stands(dir string) bool {
	switch {
	case rd.there == nil || dir == unknownDir || path.Base(dir) == newDir:
		return true
	case inTemp(dir):
		return under(tempDir, dir)
	}
	is, ok := rd.looked[dir]
	if !ok {
		rd.work(1)
		is = rd.there(dir)
		rd.looked[dir] = is
	}
	return is
}

// makesIt says whether the line makes the folder at, a folder in it or one above it. word is at as the line writes it: a folder that the guard
// reads only in part is the one that the line makes when the words agree, and one that it cannot read at all may lie above it and be the
// project.
func (rd *Reading) makesIt(at, word string) bool {
	rd.text(16 * (len(rd.news) + len(rd.words)))
	if at == unknownDir {
		return slices.ContainsFunc(rd.words, func(n string) bool { return under(word, n) })
	}
	return slices.ContainsFunc(rd.news, func(n string) bool { return near(n, at) }) &&
		(isKnown(at) || slices.ContainsFunc(rd.words, func(n string) bool { return near(n, word) }))
}

// near says whether one of the paths a and b lies in the other.
func near(a, b string) bool { return under(a, b) || under(b, a) }

// raw is a word as the line writes it, without its quotes. It stands for a folder that the guard cannot read: mkdir "$D"; cd $D.
func raw(w string) string { return strings.NewReplacer(`"`, "", "{", "", "}", "").Replace(w) }

// under says whether the path a is b or a path in it.
func under(a, b string) bool {
	return a == b || b == "." && !isAbs(a) || strings.HasPrefix(a, strings.TrimSuffix(b, "/")+"/")
}

// drive gives one spelling to a path of Windows: /c/w and C:/w.
func drive(p string) string {
	if len(p) > 2 && p[0] == '/' && p[2] == '/' {
		p = p[1:2] + ":" + p[2:]
	}
	if len(p) > 1 && p[1] == ':' {
		return strings.ToLower(p)
	}
	return p
}

// readers are programs that make no folder, beside those that the guard reads (grammars).
const readers = "ls cat echo printf test [ [[ grep egrep fgrep rg head tail wc stat file du df ps kill sleep wait which type hash diff cmp cut tr " +
	"jq date pwd true false : basename dirname realpath readlink seq read set shift unset trap test-path get-item get-childitem get-content " +
	"resolve-path split-path join-path write-host write-output"

// makes gives the folders that the command args makes, which works in the folder at; sure: when it works, they are there. A program that
// the guard does not know may make each one that it names.
func (rd *Reading) makes(at string, args []string) (out []string, sure bool) {
	var dirs []string
	sure = true
	prog := shell.Program(args[0])
	_, known := grammars()[prog]
	switch {
	case prog == "git":
		dirs = gitMakes(args[1:])
	case prog == "gh" && len(args) > 3 && args[1] == "repo" && args[2] == "clone":
		dirs = gitMakes(args[2:])
	case oneOf("mkdir tar unzip", prog) || prog == "install" && slices.Contains(args, "-d"):
		dirs = effects(args).writes
	case oneOf("cp mv ln rsync", prog) && len(args) > 2: // a copy of a folder is one
		if slices.ContainsFunc(args[1:len(args)-1], func(a string) bool {
			a = join(at, a)
			return !strings.HasPrefix(a, "-") && isKnown(a) && (rd.makesIt(drive(a), "") || rd.stands(a))
		}) {
			dirs = args[len(args)-1:]
		}
	case !known && !oneOf(readers, prog):
		sure = false
		for _, a := range args[1:] {
			if i := strings.Index(a, "="); i >= 0 { // --out=DIR, OUT=DIR
				a = a[i+1:]
			} else if strings.HasPrefix(a, "-") { // -oDIR
				a = a[min(2, len(a)):]
			}
			if a != "" {
				dirs = append(dirs, a)
			}
		}
	}
	for _, d := range dirs {
		if !isAbs(d) && !rd.makesIt(drive(at), "") && !rd.stands(at) { // the shell is not there
			continue
		}
		if i := strings.Index(d, "{"); i >= 0 { // a/{b,c}: a stands for all of them
			d = d[:strings.LastIndex(d[:i], "/")+1] + "."
		}
		if d = rd.aside(join(at, d)); d == unknownDir { // only the words of the line name it
			d = unknown
		}
		rd.text(len(d) + 32)
		out = append(out, drive(d))
	}
	return out, sure && len(out) > 0
}
