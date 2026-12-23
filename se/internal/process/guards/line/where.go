package line

import (
	"maps"
	"slices"
	"strings"

	"se/internal/process/guards/shell"
)

// The guard does not know which command of a line works. So it keeps every folder in which the shell may stand: a cd that surely runs
// and works takes their place, any other cd adds to them, and an act is judged in each one.

// place is a folder in which the shell may stand, relative to the call's folder ("" for that folder, unknownDir after a cd that the
// guard cannot follow), and the folders that pushd left there, the last one at the end.
type place struct {
	dir  string
	left []string
}

// spots are the places in which the shell may stand, the one of the last cd first, and the folders for cd -.
type spots struct {
	at  []place
	old []string
}

// maxSpots bounds the places with a list of pushd that the guard keeps apart.
const maxSpots = 64

// with adds the places of t.
func (s spots) with(t spots) spots {
	switch 0 {
	case len(s.at):
		return t
	case len(t.at):
		return s
	}
	out := spots{at: slices.Clone(s.at), old: slices.Clone(s.old)}
	for _, p := range t.at {
		if len(out.at) > maxSpots {
			p.left = nil
		}
		if !slices.ContainsFunc(out.at, func(q place) bool { return q.dir == p.dir && slices.Equal(q.left, p.left) }) {
			out.at = append(out.at, p)
		}
	}
	for _, o := range t.old {
		if !slices.Contains(out.old, o) {
			out.old = append(out.old, o)
		}
	}
	return out
}

// moved gives the places with each folder changed by f, as env -C does for one command.
func (s spots) moved(f func(string) string) spots {
	out := spots{old: s.old}
	for _, p := range s.at {
		out = out.with(spots{at: []place{{f(p.dir), p.left}}})
	}
	return out
}

// dirs gives the folders of the places.
func (s spots) dirs() []string {
	var out []string
	for _, p := range s.at {
		if !slices.Contains(out, p.dir) {
			out = append(out, p.dir)
		}
	}
	return out
}

// state is where the shell may stand after a command that worked, and after one that failed; with none, the line does not get there.
type state struct{ ok, no spots }

// same is the state after a command that leaves the shell where it is.
func same(s spots) state { return state{s, s} }

// all gives the places of both.
func (s state) all() spots { return s.ok.with(s.no) }

// then gives the state after the command that ran after s with the operator op and left r.
func (s state) then(op string, r state) state {
	switch op {
	case "&&":
		return state{r.ok, s.no.with(r.no)}
	case "||":
		return state{s.ok.with(r.ok), r.no}
	case "|", "|&": // a part of a pipe is a shell of its own
		return s
	}
	return r
}

// frame is an open compound command of bash: ( { if while until for case, or the body of a function (its name in name).
type frame struct {
	kind, name  string
	op          string // the operator before it
	was         state  // the state before that operator
	base        spots  // the places at its start
	out, other  spots  // the places at the end of the parts read; those of a condition that does not hold
	vars        map[string]string
	from        int          // the first command of the body of a loop or of a function
	body, again bool         // the body is open; it is read a second time
	sure        bool         // it surely runs
	head        shell.Simple // the first command of the body of a function
}

// walk reads the commands of a line, in their order, from the places at. depth counts the shells, evals, functions and substitutions
// around them. It gives the state at the end.
func (rd *Reading) walk(cmds []shell.Simple, k shell.Kind, vars map[string]string, at spots, depth int) state {
	var (
		st     = same(at)
		op     string  // the operator before the command
		first  = at    // the places at the start of the list: a & after it leaves the shell there
		pipe   = at    // those at the start of the pipe
		ended  = at    // those at the start of the compound command that ended
		known  = at    // the last ones that are not empty: a command that nothing seems to reach is judged there
		single = true  // the list has one command only
		strict = false // set -e: nothing runs after a command that fails
		quits  spots   // where return leaves a function
		open   []*frame
		name   string // the name before ( ), which starts a function
		loops  = map[string][]string{}
		bash   = k == shell.Bash
	)
	top := func(kinds string) *frame {
		if n := len(open); n > 0 && oneOf(kinds, open[n-1].kind) {
			return open[n-1]
		}
		return nil
	}
	sure := func() bool { return !slices.ContainsFunc(open, func(f *frame) bool { return !f.sure }) }
	next := func() spots { // the places in which the next command starts
		switch op {
		case "&&":
			single = false
			return st.ok
		case "||":
			single = false
			return st.no
		case "|", "|&":
			return pipe
		}
		all := st.all()
		if strict && single {
			all = st.ok
		}
		if op == "&" {
			all = first
		}
		single, first, st = true, all, state{}
		return all
	}
	push := func(f *frame, h spots) {
		f.op, f.was, f.base = op, st, h
		open = append(open, f)
		op, st, single = "", same(h), true
	}
	pop := func(r state) { // the open compound command ends
		f := open[len(open)-1]
		ended = f.base
		open = open[:len(open)-1]
		op = f.op
		st = f.was.then(op, r)
	}
	for i := 0; i < len(cmds); i++ {
		c := cmds[i]
		if f := top("case"); f != nil && strings.HasPrefix(op, ";") && len(op) > 1 { // the next pattern
			f.out, st, op = f.out.with(st.all()), same(f.base), ""
		}
		switch f := top("("); {
		case c.Sub == shell.Block: // braces of PowerShell: what stands in them may run, and more than once
			push(&frame{kind: "block", from: i}, next())
			continue
		case c.Sub == -shell.Block:
			if f := top("block"); f != nil {
				all := st.all().with(f.base)
				if !f.again && len(all.dirs()) > len(f.base.dirs()) {
					f.again, st, op, i = true, same(all), "", f.from
					continue
				}
				pop(same(all))
			}
			op = c.Op
			continue
		case c.Sub > 0 && bash && i+1 < len(cmds) && cmds[i+1].Sub < 0 && i > 0 && len(cmds[i-1].Words) > 0: // f()
			name = cmds[i-1].Words[len(cmds[i-1].Words)-1]
			continue
		case c.Sub > 0:
			push(&frame{kind: "(", vars: maps.Clone(vars), sure: true}, next())
			continue
		case c.Sub < 0:
			if f != nil {
				if f.vars != nil {
					vars = f.vars
				}
				pop(same(f.base)) // exit too ends only the shell in the parentheses
			}
			op = c.Op
			continue
		}
		last := st
		h := next()
		if op != "|" && op != "|&" {
			pipe = h
		}
		if len(h.at) > 0 {
			known = h
		}
		not, closed := false, false
		words, ends := c.Words, c.Ends
		for bash && len(words) > 0 { // the words of the shell's grammar
			w := words[0]
			fresh := func(s spots) { st, op, h, single = same(s), "", s, true }
			switch {
			case w == "!":
				not = !not
			case oneOf("if while until", w):
				push(&frame{kind: w}, h)
			case w == "for" || w == "select":
				push(&frame{kind: "for"}, h)
				if len(words) > 3 && words[2] == "in" {
					loops[words[1]] = words[3:min(len(words), 3+maxTurns)]
				}
			case w == "case":
				push(&frame{kind: "case"}, h)
			case w == "then" && top("if") != nil:
				f := top("if")
				f.other = last.no
				fresh(last.ok)
			case (w == "elif" || w == "else") && top("if") != nil:
				f := top("if")
				f.out = f.out.with(h)
				fresh(f.other)
				f.other = spots{}
			case w == "fi" && top("if") != nil:
				pop(same(top("if").out.with(h).with(top("if").other)))
				closed = true
			case w == "do" && top("while until for") != nil:
				f := top("while until for")
				if f.body {
					break
				}
				f.body, f.from = true, i
				switch f.kind {
				case "while":
					f.out = last.no
					fresh(last.ok)
				case "until":
					f.out = last.ok
					fresh(last.no)
				default:
					f.out = f.base
					fresh(f.base)
				}
			case w == "done" && top("while until for") != nil:
				f := top("while until for")
				all := f.out.with(h)
				if !f.again && len(all.dirs()) > len(f.base.dirs()) { // the second turn starts where the first one ends
					f.again, f.out, i = true, all, f.from
					c = cmds[i]
					words, ends = c.Words, c.Ends
					for len(words) > 1 && words[0] != "do" {
						words, ends = words[1:], ends[1:]
					}
					fresh(all)
					known = all
					break
				}
				pop(same(all))
				closed = true
			case w == "esac" && top("case") != nil:
				pop(same(top("case").out.with(h).with(top("case").base)))
				closed = true
			case w == "{" && name != "":
				rd.inside++
				push(&frame{kind: "function", name: name, from: i, head: shell.Simple{Words: words[1:], Ends: ends[1:], Redirects: c.Redirects, Op: c.Op}}, h)
				name = ""
			case w == "function" && len(words) > 2:
				rd.inside++
				push(&frame{kind: "function", name: words[1], from: i, head: shell.Simple{Words: words[3:], Ends: ends[3:], Redirects: c.Redirects, Op: c.Op}}, h)
				words, ends = words[2:], ends[2:]
			case w == "{":
				push(&frame{kind: "{", sure: true}, h)
			case w == "}" && top("{") != nil:
				pop(last)
				closed = true
			case w == "}" && top("function") != nil:
				f := top("function")
				rd.inside--
				quits = spots{}
				rd.functions[f.name] = append([]shell.Simple{f.head}, cmds[f.from+1:i]...)
				pop(same(f.base))
				closed = true
			default:
				w = ""
			}
			if w == "" || w == "for" || w == "select" || w == "case" || w == "esac" {
				break
			}
			words, ends = words[1:], ends[1:]
		}
		c.Words, c.Ends = words, ends
		if closed {
			pipe = ended
			if c.Op == "|" || c.Op == "|&" { // a compound command in a pipe is a shell of its own
				st = same(ended)
			}
			h = st.all()
		}
		judged := h
		if len(judged.at) == 0 {
			judged = known
		}
		turns := rd.judge(c, k, vars, loops, judged, depth)
		args := turns[0]
		if closed || len(words) == 0 && len(c.Redirects) == 0 {
			op = c.Op
			continue
		}
		r := same(h)
		if op != "|" && op != "|&" && c.Op != "|" && c.Op != "|&" {
			certain := len(h.at) > 0 && sure() && op != "||" && (op != "&&" || len(st.no.at) == 0)
			r = state{}
			for _, args := range turns {
				one, left := rd.after(args, c, k, vars, h, certain, depth)
				r, quits = state{r.ok.with(one.ok), r.no.with(one.no)}, quits.with(left)
			}
			if len(args) > 0 && (args[0] == "break" || args[0] == "continue") {
				for j := len(open) - 1; j >= 0; j-- {
					if oneOf("while until for", open[j].kind) {
						open[j].out, r = open[j].out.with(h), state{}
						break
					}
				}
			}
			switch e, on := errexit(args); {
			case e:
				strict = on
			case k == shell.Pwsh && len(args) == 0 && strings.EqualFold(vars["ps_erroractionpreference"], "stop"):
				strict = true
			}
		}
		if not {
			r.ok, r.no = r.no, r.ok
		}
		st = st.then(op, r)
		op = c.Op
	}
	if op == "&" {
		st = same(first)
	}
	st.ok = st.ok.with(quits)
	for len(open) > 0 { // a line that stops in a compound command
		st = same(st.all().with(open[len(open)-1].base))
		open = open[:len(open)-1]
	}
	return st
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

// after gives the state after the simple command args, which runs in the places h; certain: it surely runs. quits are the places where
// it leaves the function that holds it.
func (rd *Reading) after(args []string, c shell.Simple, k shell.Kind, vars map[string]string, h spots, certain bool, depth int) (r state, quits spots) {
	if len(args) == 0 {
		if !slices.ContainsFunc(c.Words, func(w string) bool { return strings.Contains(w, "$(") || strings.Contains(w, "`") }) {
			return state{ok: h}, quits
		}
		return same(h), quits
	}
	switch w := args[0]; {
	case moves(w):
		for _, p := range h.at {
			if len(args) == 2 && args[1] == "-" && w == "cd" && len(h.old) > 0 {
				for _, o := range h.old {
					r.ok = r.ok.with(spots{at: []place{{o, p.left}}})
				}
				continue
			}
			dir, left := enter(p.dir, p.left, args, vars["HOME"])
			r.ok = r.ok.with(spots{at: []place{{dir, left}}})
			if dir == unknownDir { // an unknown folder frees no act
				r.ok = r.ok.with(spots{at: []place{p}})
			}
			if dir == unknownDir || !rd.stands(dir) {
				r.no = r.no.with(spots{at: []place{p}})
			}
		}
		r.ok.old, r.no.old = h.dirs(), h.old
		return r, quits
	case w == "exit":
		return state{}, quits
	case w == "return" && rd.inside > 0: // outside a function it only prints an error
		return state{}, h
	case w == "eval" && depth < maxDepth:
		if in, _, ok := shell.Wrapped(args); ok {
			if cmds, err := shell.Split(in, k); err == nil {
				return rd.quiet().walk(cmds, k, maps.Clone(vars), h, depth+1), quits
			}
		}
	case oneOf("true : echo printf export pwd set", w):
		return state{ok: h}, quits
	case w == "false":
		return state{no: h}, quits
	case rd.functions[w] != nil && depth < maxDepth:
		rd.inside++
		r = rd.walk(rd.functions[w], k, vars, h, depth+1)
		rd.inside--
		return r, quits
	}
	if certain {
		for _, p := range h.at {
			if at, _ := gitFolder(p.dir, args); at != unknownDir {
				rd.news = append(rd.news, rd.makes(at, args)...)
			}
		}
		if len(rd.makes("", args)) > 0 {
			return state{ok: h}, quits
		}
	}
	return same(h), quits
}

// quiet gives a reading that keeps nothing of what it reads, with what rd knows.
func (rd *Reading) quiet() *Reading {
	return &Reading{rel: rd.rel, there: rd.there, looked: rd.looked, functions: rd.functions, named: rd.named, news: rd.news}
}

// stands says whether a cd to the folder dir works: it is there now, or the line made it.
func (rd *Reading) stands(dir string) bool {
	if rd.there == nil {
		return true
	}
	at := drive(dir)
	if slices.ContainsFunc(rd.news, func(n news) bool { return under(drive(n.dir), at) || n.full && under(at, drive(n.dir)) }) {
		return true
	}
	is, ok := rd.looked[dir]
	if !ok {
		is = rd.there(dir)
		rd.looked[dir] = is
	}
	return is
}

// under says whether the path a is b or a path in it.
func under(a, b string) bool { return a == b || strings.HasPrefix(a, strings.TrimSuffix(b, "/")+"/") }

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

// news is a folder that the line makes; full: with folders in it that nobody named.
type news struct {
	dir  string
	full bool
}

// makes gives the folders that the command args makes, which works in the folder at.
func (rd *Reading) makes(at string, args []string) []news {
	var out []news
	add := func(full bool, dirs ...string) {
		for _, d := range dirs {
			if isKnown(d) && at != unknownDir {
				out = append(out, news{join(at, d), full})
			}
		}
	}
	switch prog := shell.Program(args[0]); prog {
	case "git":
		if f, full := gitMakes(args); f != "" {
			add(full, f)
		}
	case "mkdir":
		add(false, effects(args).writes...)
	case "tar", "unzip":
		add(true, effects(args).writes...)
	case "cp", "mv", "ln", "rsync": // a copy of a folder is one
		for i, a := range args[1:] {
			if i < len(args)-2 && !strings.HasPrefix(a, "-") && isKnown(a) && rd.stands(join(at, a)) {
				add(true, args[len(args)-1])
				break
			}
		}
	}
	return out
}
