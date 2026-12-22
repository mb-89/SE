package main

// breaks.go gives the breaks of a Go package: small faults, each behind a number, all in one build. A break is on
// only when the last argument of the process names its number. It inserts text only and no line break: each line keeps its
// number.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Break is one fault put into the function Func ("Name" or "Type.Name") of the file File.
type Break struct {
	File, Func string
	Line       int
	What       string // what the fault does: "gives nothing", "the condition is never true: v > n"
	id         string // the same in each build
	n          int    // its number in the build
}

// breakFunc is the switch each break asks: a function that breakSwitch adds to the package.
const breakFunc = "seBreak"

// plainCalls are the calls whose loss is no fault a test can see for certain: locks, waits and test-only marks.
func plainCalls() []string {
	return []string{"panic", "Lock", "Unlock", "RLock", "RUnlock", "Done", "Add", "Wait", "Close", "Helper", "Exit", "close"}
}

// edit inserts text at an offset of a file.
type edit struct {
	at   int
	text string
}

// breaksOf gives the breaks of the files of one package (path -> source), in the order of the files, and the files
// with every break in, except those that leave out holds by id (they did not build).
func breaksOf(files map[string][]byte, leaveOut map[string]bool) ([]Break, map[string][]byte, error) {
	var all []Break
	out := map[string][]byte{}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		src := files[p]
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, p, src, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			return nil, nil, err
		}
		b := breaker{path: p, src: src, fset: fset, leaveOut: leaveOut, seen: map[string]int{}, all: &all, met: map[ast.Stmt]bool{}}
		for _, d := range file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
				b.function(fn)
			}
		}
		out[p] = insert(src, b.edits)
	}
	return all, out, nil
}

// insert gives src with the edits in; those at one offset stay in their order.
func insert(src []byte, edits []edit) []byte {
	slices.SortStableFunc(edits, func(a, b edit) int { return a.at - b.at })
	var out []byte
	at := 0
	for _, e := range edits {
		out = append(append(out, src[at:e.at]...), e.text...)
		at = e.at
	}
	return append(out, src[at:]...)
}

// breaker collects the breaks and the edits of one file.
type breaker struct {
	path, fn string
	src      []byte
	fset     *token.FileSet
	leaveOut map[string]bool
	seen     map[string]int // the breaks met per function and kind
	all      *[]Break
	edits    []edit
	met      map[ast.Stmt]bool // the assignments that dropped has seen
}

func (b *breaker) offset(p token.Pos) int { return b.fset.Position(p).Offset }

// text gives the source of the node on one line, cut to a short length.
func (b *breaker) text(n ast.Node) string {
	s := strings.Join(strings.Fields(string(b.src[b.offset(n.Pos()):b.offset(n.End())])), " ")
	if len(s) > 80 {
		s = strings.ToValidUTF8(s[:80], "") + "..."
	}
	return s
}

// add notes a break of the kind at p and gives the call of its switch; false when it is left out.
func (b *breaker) add(p token.Pos, kind, what string) (string, bool) {
	key := b.path + " " + b.fn + " " + kind
	b.seen[key]++
	br := Break{File: b.path, Func: b.fn, Line: b.fset.Position(p).Line, What: what,
		id: key + " " + strconv.Itoa(b.seen[key]), n: len(*b.all) + 1}
	*b.all = append(*b.all, br)
	return fmt.Sprintf("%s(%d)", breakFunc, br.n), !b.leaveOut[br.id]
}

// function gives the breaks of one function: it gives nothing at once, it says true at once, a condition that is
// always or never true, and a call that is left out.
func (b *breaker) function(fn *ast.FuncDecl) {
	b.fn = funcName(fn)
	in := b.offset(fn.Body.Lbrace) + 1
	if types, ok := b.results(fn); ok && !givesNothing(fn.Body) {
		back := "return"
		for i, t := range types {
			back += sep(i) + "*new(" + t + ")"
		}
		if on, ok := b.add(fn.Pos(), "nothing", "gives nothing at once"); ok {
			b.edits = append(b.edits, edit{in, " if " + on + " { " + back + " };"})
		}
		if len(types) == 1 && types[0] == "bool" && !gives(fn.Body, "true") {
			if on, ok := b.add(fn.Pos(), "true", "says true at once"); ok {
				b.edits = append(b.edits, edit{in, " if " + on + " { return true };"})
			}
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IfStmt:
			b.condition(n.Cond)
			b.dropped(n.Init)
		case *ast.AssignStmt:
			b.dropped(n)
		case *ast.SwitchStmt:
			if n.Tag == nil {
				for _, s := range n.Body.List {
					for _, e := range s.(*ast.CaseClause).List {
						b.condition(e)
					}
				}
			}
		case *ast.BlockStmt:
			b.calls(n.List)
		case *ast.CaseClause:
			b.calls(n.Body)
		case *ast.CommClause:
			b.calls(n.Body)
		}
		return true
	})
}

// condition gives the two breaks of a condition.
func (b *breaker) condition(e ast.Expr) {
	what := b.text(e)
	always, okA := b.add(e.Pos(), "always", "the condition is always true: "+what)
	never, okN := b.add(e.Pos(), "never", "the condition is never true: "+what)
	before, after := "(", ")"
	if okA {
		after += " || " + always
	}
	if okN {
		before, after = "("+before, after+") && !"+never
	}
	b.edits = append(b.edits, edit{b.offset(e.Pos()), before}, edit{b.offset(e.End()), after})
}

// calls gives a break for each call among the statements whose results nobody takes: the call is left out.
func (b *breaker) calls(list []ast.Stmt) {
	for _, s := range list {
		x, ok := s.(*ast.ExprStmt)
		if !ok {
			continue
		}
		call, ok := x.X.(*ast.CallExpr)
		if !ok || slices.Contains(plainCalls(), called(call)) {
			continue
		}
		if on, ok := b.add(s.Pos(), "call", "leaves out the call: "+b.text(call)); ok {
			b.edits = append(b.edits, edit{b.offset(s.Pos()), "if !" + on + " { "}, edit{b.offset(s.End()), " }"})
		}
	}
}

// dropped gives the break of "err := call" and "_ = call": the call is left out and gives no error. Where the call gives
// something else, the break does not build.
func (b *breaker) dropped(s ast.Stmt) {
	a, ok := s.(*ast.AssignStmt)
	if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 || b.met[a] {
		return
	}
	b.met[a] = true
	name, ok := a.Lhs[0].(*ast.Ident)
	call, isCall := a.Rhs[0].(*ast.CallExpr)
	if !ok || !isCall || name.Name != "_" && name.Name != "err" || slices.Contains(append(plainCalls(), "Errorf", "New"), called(call)) {
		return
	}
	if on, ok := b.add(call.Pos(), "dropped", "leaves out, with no error: "+b.text(call)); ok {
		b.edits = append(b.edits, edit{b.offset(call.Pos()), "func() error { if " + on + " { return nil }; return "}, edit{b.offset(call.End()), " }()"})
	}
}

// called gives the last word of the name of the called function: "Unlock" of x.mu.Unlock().
func called(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}

// results gives the types of the function's results as written; false when a parameter hides a word of one, so that
// the body cannot name the type.
func (b *breaker) results(fn *ast.FuncDecl) ([]string, bool) {
	var types []string
	names := map[string]bool{}
	for _, l := range []*ast.FieldList{fn.Recv, fn.Type.Params, fn.Type.Results} {
		if l == nil {
			continue
		}
		for _, f := range l.List {
			for _, n := range f.Names {
				names[n.Name] = true
			}
		}
	}
	if fn.Type.Results == nil {
		return nil, true
	}
	hidden := false
	for _, f := range fn.Type.Results.List {
		ast.Inspect(f.Type, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && names[id.Name] {
				hidden = true
			}
			return true
		})
		for range max(len(f.Names), 1) {
			types = append(types, string(b.src[b.offset(f.Type.Pos()):b.offset(f.Type.End())]))
		}
	}
	return types, !hidden
}

// funcName gives "Name", or "Type.Name" of a method.
func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	t := fn.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
			continue
		case *ast.IndexExpr:
			t = x.X
			continue
		case *ast.IndexListExpr:
			t = x.X
			continue
		case *ast.Ident:
			return x.Name + "." + fn.Name.Name
		}
		return fn.Name.Name
	}
}

// givesNothing says whether the body does nothing but give the zero value of each result: a break of it is no fault.
func givesNothing(body *ast.BlockStmt) bool {
	if len(body.List) == 0 {
		return true
	}
	r, ok := body.List[0].(*ast.ReturnStmt)
	if !ok {
		return false
	}
	return !slices.ContainsFunc(r.Results, func(e ast.Expr) bool {
		switch e := e.(type) {
		case *ast.Ident:
			return e.Name != "nil" && e.Name != "false"
		case *ast.BasicLit:
			return e.Value != "0" && e.Value != `""` && e.Value != "``"
		case *ast.CompositeLit:
			switch e.Type.(type) {
			case *ast.ArrayType, *ast.MapType: // an empty list is not nil
				return true
			}
			return len(e.Elts) > 0
		}
		return true
	})
}

// gives says whether the body is only a return of the word.
func gives(body *ast.BlockStmt, word string) bool {
	if len(body.List) != 1 {
		return false
	}
	r, ok := body.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return false
	}
	id, ok := r.Results[0].(*ast.Ident)
	return ok && id.Name == word
}

// funcTexts gives the source of each function of the file, by its name; nil when it does not read.
func funcTexts(p string, src []byte) map[string]string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, p, src, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	out := map[string]string{}
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			out[funcName(fn)] += string(src[fset.Position(fn.Pos()).Offset:fset.Position(fn.End()).Offset])
		}
	}
	return out
}

// The arguments of a run with breaks: the number that is on, and the file that takes the numbers a run reached.
const (
	breakArg   = "se-break="
	reachedArg = "se-reached="
)

// breakSwitch is the file that a package with n breaks gets: the switch, and the note of the breaks a run reaches.
func breakSwitch(pkg string, n int) []byte {
	return []byte(strings.NewReplacer("PKG", pkg, "SIZE", strconv.Itoa(n+1), "BREAKARG", breakArg, "REACHEDARG", reachedArg,
		"SWITCH", breakFunc).Replace(`package PKG

import (
	seos "os"
	sestrconv "strconv"
	sestrings "strings"
	seatomic "sync/atomic"
)

var (
	seBreakLast   = seos.Args[len(seos.Args)-1]
	seBreakOn, _  = sestrconv.Atoi(sestrings.TrimPrefix(seBreakLast, "BREAKARG"))
	seBreakTo, seBreakNote = sestrings.CutPrefix(seBreakLast, "REACHEDARG")
	seBreakSeen   [SIZE]seatomic.Bool
)

func SWITCH(n int) bool {
	if seBreakNote && !seBreakSeen[n].Swap(true) {
		if f, err := seos.OpenFile(seBreakTo, seos.O_APPEND|seos.O_CREATE|seos.O_WRONLY, 0o600); err == nil {
			_, _ = f.WriteString(sestrconv.Itoa(n) + "\n")
			_ = f.Close()
		}
	}
	return n == seBreakOn
}
`))
}

// touchedFuncs gives the functions of the file p that differ between two sources, as "<file>::<Func>".
func touchedFuncs(p string, before, now []byte) map[string]bool {
	out, old := map[string]bool{}, funcTexts(p, before)
	for name, text := range funcTexts(p, now) {
		if old[name] != text {
			out[p+"::"+name] = true
		}
	}
	return out
}

// sep gives what stands before the i-th value of a return.
func sep(i int) string {
	if i == 0 {
		return " "
	}
	return ", "
}
