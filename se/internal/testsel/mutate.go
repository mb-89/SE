package testsel

// mutate.go gives the breaks of a Go package: small faults, each behind a number, all in one build. A break is on
// only when the process has its number in the environment (mutaterun.go), so one build tries them all, one at a time.
// It inserts text only and no line break: each line keeps its number.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"se/internal/testsel/driver"
)

// mutateVersion is part of the key of each kept try: a change of the breaks or of the driver makes it a new one.
const mutateVersion = "mutate/4"

// Break is one fault put into the function Func ("Name" or "Type.Name") of the file File.
type Break struct {
	File, Func string
	Line       int
	What       string // what the fault does: "gives nothing", "the condition is never true: v > n"
	id         string // its name in the kept tries: the same as long as the function is the same
	n          int    // its number in the build
}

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
		b := breaker{path: p, src: src, fset: fset, leaveOut: leaveOut, seen: map[string]int{}, all: &all}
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
	return fmt.Sprintf("%s(%d)", driver.Break, br.n), !b.leaveOut[br.id]
}

// function gives the breaks of one function: it gives nothing at once, it says true at once, a condition that is
// always or never true, a call or the write of a field that is left out, and a copy that loses a field.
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
		case *ast.KeyValueExpr:
			b.copied(n)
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

// copied gives the break of a field that a value takes from another one, as Clock: r.Clock: the copy loses it.
func (b *breaker) copied(kv *ast.KeyValueExpr) {
	key, isName := kv.Key.(*ast.Ident)
	from, isField := kv.Value.(*ast.SelectorExpr)
	if !isName || !isField || from.Sel.Name != key.Name {
		return
	}
	if on, ok := b.add(kv.Pos(), "field", "the copy loses the field: "+b.text(kv)); ok {
		b.edits = append(b.edits, edit{b.offset(from.Pos()), driver.Field + "(" + on + ", "}, edit{b.offset(from.End()), ")"})
	}
}

// writesField says whether each side that a takes is a field or an entry of something that outlives the statement.
func writesField(a *ast.AssignStmt) bool {
	return a.Tok == token.ASSIGN && !slices.ContainsFunc(a.Lhs, func(e ast.Expr) bool {
		switch e.(type) {
		case *ast.SelectorExpr, *ast.IndexExpr:
			return false
		}
		return true
	})
}

// calls gives a break for each call among the statements whose results nobody takes, and for each write of a field: it is left out.
func (b *breaker) calls(list []ast.Stmt) {
	for _, s := range list {
		kind, what := "", ""
		switch s := s.(type) {
		case *ast.AssignStmt:
			if writesField(s) {
				kind, what = "write", "leaves out the write: "
			}
		case *ast.ExprStmt:
			if call, ok := s.X.(*ast.CallExpr); ok && !slices.Contains(plainCalls(), called(call)) {
				kind, what = "call", "leaves out the call: "
			}
		}
		if kind == "" {
			continue
		}
		if on, ok := b.add(s.Pos(), kind, what+b.text(s)); ok {
			b.edits = append(b.edits, edit{b.offset(s.Pos()), "if !" + on + " { "}, edit{b.offset(s.End()), " }"})
		}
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
	t, _, _ := strings.Cut(strings.TrimLeft(types.ExprString(fn.Recv.List[0].Type), "*("), "[") // a type with parameters: W[T]
	return strings.TrimRight(t, ")") + "." + fn.Name.Name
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

// packageName gives the name in the package line of the source.
func packageName(p string, src []byte) (string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), p, src, parser.PackageClauseOnly)
	if err != nil {
		return "", err
	}
	return f.Name.Name, nil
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

// switchFile and driverFile are the names of the two files a run adds to a package; no file has them on disk.
func switchFile(dir string) string { return path.Join(dir, "se_breaks_switch.go") }
func driverFile(dir string) string { return path.Join(dir, "se_breaks_test.go") }

// sep gives what stands before the i-th value of a return.
func sep(i int) string {
	if i == 0 {
		return " "
	}
	return ", "
}
