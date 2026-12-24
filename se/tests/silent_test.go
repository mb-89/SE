package tests

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// An error that nobody looks at says "all is well". In the packages that decide on a push, a release, a check or a tool call, each
// error of SE's own code is looked at, or its place stands in silentPage with the reason. Looked at means more than a comparison
// with nil: `if err != nil { return nil }` knows that something failed, and tells nobody. What a run does with each error is the
// question of the fault tests (se/internal/testkit/faults); this test sees that a new place gets a reason or a repair.

// silentPage is the table of the places at which an error is dropped, with what a person would believe and why it stands.
const silentPage = "silent.md"

// deciding are the packages that decide.
func deciding() []string {
	return []string{"land", "checks", "checks/edits", "checks/itemlist", "checks/joinloss", "checks/looks", "checks/store", "checks/takes", "checks/trace", "checks/worktree", "sentinel", "sentinel/part", "process/part", "release", "testsel", "testsel/part", "testsel/byhand", "testsel/words", "testsel/elements", "testsel/goreport", "testsel/green", "testsel/breaks", "state", "state/change", "state/githook", "state/late", "state/session", "vc", "vc/idform", "vc/toperson", "vc/trail", "work/output", "work/state", "private", "items", "items/index"}
}

// ownCode type-checks SE's own packages from their sources. What it knows of any other package is nothing, so an error of the standard library
// is not seen: it reads no Git, no file of a project and no hub but through a door of SE.
type ownCode struct {
	fset *token.FileSet
	info *types.Info
	pkgs map[string]*types.Package
	of   map[string][]*ast.File
	once map[types.Object]bool // the variables that sync.OnceValues made: two results, the second an error
}

func (c *ownCode) Import(p string) (*types.Package, error) {
	if pkg := c.pkgs[p]; pkg != nil {
		return pkg, nil
	}
	in, own := strings.CutPrefix(p, "se/")
	if !own {
		c.pkgs[p] = types.NewPackage(p, path.Base(p))
		c.pkgs[p].MarkComplete()
		return c.pkgs[p], nil
	}
	dir := filepath.Join("..", filepath.FromSlash(in))
	es, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	at := build.Default
	at.GOOS, at.GOARCH = "linux", "amd64" // the same places on each machine
	for _, e := range es {
		if fits, err := at.MatchFile(dir, e.Name()); err != nil || !fits || strings.HasSuffix(e.Name(), "_test.go") || path.Ext(e.Name()) != ".go" {
			continue
		}
		f, err := parser.ParseFile(c.fset, filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			return nil, err
		}
		c.of[p] = append(c.of[p], f)
	}
	conf := types.Config{Importer: c, Error: func(error) {}} // what the unknown packages give is of no known type
	c.pkgs[p], _ = conf.Check(p, c.fset, c.of[p], c.info)
	return c.pkgs[p], nil
}

// fails gives the name of the function of SE that the call asks, and the place of the error among its results; -1: it gives none.
func (c *ownCode) fails(e ast.Expr) (name string, at int) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return "", -1
	}
	if id, is := call.Fun.(*ast.Ident); is && c.once[c.info.ObjectOf(id)] {
		return id.Name, 1
	}
	sig, ok := c.info.TypeOf(call.Fun).(*types.Signature)
	if !ok || sig.Results().Len() == 0 {
		return "", -1
	}
	at = sig.Results().Len() - 1
	if !types.Identical(sig.Results().At(at).Type(), types.Universe.Lookup("error").Type()) {
		return "", -1
	}
	if s, ok := call.Fun.(*ast.SelectorExpr); ok {
		if _, chain := s.X.(*ast.CallExpr); chain { // the row names the last call alone
			return s.Sel.Name, at
		}
	}
	return types.ExprString(call.Fun), at
}

// silent gives the calls whose error the function drops: those that assign it to nothing, those that keep nothing of the answer, and
// those whose error is compared with nil and no more, before the variable takes the next one.
func (c *ownCode) silent(fn ast.Decl) []string {
	var out []string
	type set struct {
		at    token.Pos
		call  string
		block ast.Node // the block that it is in: another set takes its place for certain when that one's block holds this one
	}
	sets := map[types.Object][]set{}
	var within []ast.Node
	nils := map[*ast.Ident]bool{} // the names that are compared with nil
	left := map[*ast.Ident]bool{} // those that take a value
	block := func() ast.Node {
		for _, n := range slices.Backward(within) {
			switch n.(type) {
			case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
				return n
			}
		}
		return fn
	}
	take := func(lhs, rhs []ast.Expr, end token.Pos) {
		for _, l := range lhs {
			if id, ok := l.(*ast.Ident); ok {
				left[id] = true
			}
		}
		for i, r := range rhs {
			if call, ok := r.(*ast.CallExpr); ok && types.ExprString(call.Fun) == "sync.OnceValues" {
				if id, ok := lhs[i].(*ast.Ident); ok {
					c.once[c.info.ObjectOf(id)] = true
				}
			}
			name, at := c.fails(r)
			if at < 0 || len(rhs) > 1 && at > 0 {
				continue
			}
			id, ok := lhs[i+at].(*ast.Ident)
			if !ok {
				continue
			}
			if id.Name == "_" {
				out = append(out, name)
			} else if o := c.info.ObjectOf(id); o != nil {
				sets[o] = append(sets[o], set{end, name, block()})
			}
		}
	}
	drops := func(e ast.Expr) {
		if name, at := c.fails(e); at >= 0 {
			out = append(out, name)
		}
	}
	ast.Inspect(fn, func(n ast.Node) bool {
		if n == nil {
			within = within[:len(within)-1]
			return true
		}
		within = append(within, n)
		switch n := n.(type) {
		case *ast.ExprStmt:
			drops(n.X)
		case *ast.DeferStmt:
			drops(n.Call)
		case *ast.GoStmt:
			drops(n.Call)
		case *ast.AssignStmt:
			take(n.Lhs, n.Rhs, n.End())
		case *ast.ValueSpec:
			var lhs []ast.Expr
			for _, id := range n.Names {
				lhs = append(lhs, id)
			}
			take(lhs, n.Values, n.End())
		case *ast.CallExpr: // errors.Is(err, sio.ErrNotFound) looks for one error, and says nothing of the others
			if types.ExprString(n.Fun) == "errors.Is" {
				if id, ok := n.Args[0].(*ast.Ident); ok {
					nils[id] = true
				}
			}
		case *ast.BinaryExpr:
			for _, p := range [][2]ast.Expr{{n.X, n.Y}, {n.Y, n.X}} {
				id, ok := p[0].(*ast.Ident)
				if other, is := p[1].(*ast.Ident); is && other.Name == "nil" {
					if drops(p[0]); ok {
						nils[id] = true
					}
				}
			}
		}
		return true
	})
	looked := map[types.Object][]token.Pos{}
	for id, o := range c.info.Uses {
		if fn.Pos() <= id.Pos() && id.Pos() < fn.End() && !nils[id] && !left[id] {
			looked[o] = append(looked[o], id.Pos())
		}
	}
	results := map[types.Object]bool{}
	if fn, ok := fn.(*ast.FuncDecl); ok && fn.Type.Results != nil {
		for _, f := range fn.Type.Results.List {
			for _, id := range f.Names {
				results[c.info.ObjectOf(id)] = true
			}
		}
	}
	for o, ss := range sets {
		for i, s := range ss {
			next := fn.End()
			for _, o := range ss[i+1:] {
				if o.block.Pos() <= s.at && s.at <= o.block.End() {
					next = o.at
					break
				}
			}
			if !results[o] && !slices.ContainsFunc(looked[o], func(p token.Pos) bool { return s.at <= p && p < next }) {
				out = append(out, s.call)
			}
		}
	}
	return out
}

func TestEachDroppedErrorHasItsReason(t *testing.T) {
	c := &ownCode{fset: token.NewFileSet(), pkgs: map[string]*types.Package{}, of: map[string][]*ast.File{}, once: map[types.Object]bool{},
		info: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}}
	found, times := map[string]bool{}, map[string]int{}
	for _, d := range deciding() {
		p := "se/internal/" + d
		if _, err := c.Import(p); err != nil {
			t.Fatal(err)
		}
		for _, f := range c.of[p] {
			for _, decl := range f.Decls {
				name := "package"
				if fn, ok := decl.(*ast.FuncDecl); ok {
					name = fn.Name.Name
				}
				for _, call := range c.silent(decl) {
					times[d+"/"+filepath.Base(c.fset.Position(decl.Pos()).Filename)+" "+name+": "+call]++
				}
			}
		}
	}
	for p, n := range times { // a second one of the same call needs a look of its own
		if n > 1 {
			p = fmt.Sprintf("%s, %d times", p, n)
		}
		found[p] = true
	}
	b, err := os.ReadFile(silentPage)
	if err != nil {
		t.Fatal(err)
	}
	given := map[string]bool{}
	for l := range strings.Lines(string(b)) {
		if cells := strings.Split(l, "|"); len(cells) == 5 && strings.HasPrefix(cells[1], " `") {
			if given[strings.Trim(cells[1], " `")] = true; strings.TrimSpace(cells[3]) == "" {
				t.Errorf("%s: %s has no reason", silentPage, cells[1])
			}
		}
	}
	for _, p := range slices.Sorted(maps.Keys(found)) {
		if !given[p] {
			t.Errorf("%s: its error is dropped; look at it, or give the place a row with the reason in %s", p, silentPage)
		}
	}
	for _, p := range slices.Sorted(maps.Keys(given)) {
		if !found[p] {
			t.Errorf("%s: it drops no error any more; take its row out of %s", p, silentPage)
		}
	}
	if len(found) == 0 {
		t.Error("no place found: the test sees nothing")
	}
}
