package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/localdoor"
	"se/internal/resolve"
)

// Finding 17 of the wave 2 review and finding 18 of the wave 3 review: no global mutable state. No package fills a
// table in init, and no package has a variable at package level, exported or not, but a sentinel error, a compiled
// regular expression or replacer, and an embedded file held as a string or an embed.FS: main and app build the rest and pass it in.
func TestNoGlobalState(t *testing.T) {
	fset := token.NewFileSet()
	for _, dir := range []string{"../../internal", "."} {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(fset, p, nil, parser.ParseComments)
			if err != nil {
				return err
			}
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Recv == nil && d.Name.Name == "init" {
						t.Errorf("%s: func init", p)
					}
				case *ast.GenDecl:
					if d.Tok != token.VAR {
						continue
					}
					for _, s := range d.Specs {
						v := s.(*ast.ValueSpec)
						for i, n := range v.Names {
							if n.Name != "_" && !fixed(d, v, i) { // "_": a compile-time interface check, no state
								t.Errorf("%s: package-level variable %s", p, n.Name)
							}
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// fixed says whether the i-th variable of the spec is one that cannot change: a call of errors.New,
// regexp.MustCompile or strings.NewReplacer, or a string or embed.FS with a //go:embed line.
func fixed(d *ast.GenDecl, v *ast.ValueSpec, i int) bool {
	if i < len(v.Values) {
		c, ok := v.Values[i].(*ast.CallExpr)
		if !ok {
			return false
		}
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		pkg, _ := sel.X.(*ast.Ident)
		return pkg != nil && map[string]bool{"errors.New": true, "regexp.MustCompile": true, "strings.NewReplacer": true}[pkg.Name+"."+sel.Sel.Name]
	}
	id, str := v.Type.(*ast.Ident)
	sel, _ := v.Type.(*ast.SelectorExpr)
	if !(str && id.Name == "string") && !(sel != nil && sel.Sel.Name == "FS") {
		return false
	}
	for _, doc := range []*ast.CommentGroup{v.Doc, d.Doc} {
		if doc != nil && slices.ContainsFunc(doc.List, func(c *ast.Comment) bool { return strings.HasPrefix(c.Text, "//go:embed ") }) {
			return true
		}
	}
	return false
}

// Each hook of the agent has its own short time, however long a hub takes to start; a command waits for the hub.
func TestAHookHasItsOwnTime(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	for _, x := range []struct {
		args string
		end  time.Time
	}{
		{"hook SessionStart", now.Add(localdoor.StartWait)},
		{"hook PostToolUse", now.Add(localdoor.HookWait)},
		{"hook SessionEnd", now.Add(localdoor.HookWait)},
		{"status", time.Time{}},
		{"", time.Time{}},
	} {
		if end := hookEnd(strings.Fields(x.args), now); !end.Equal(x.end) {
			t.Errorf("se %s waits until %v, want %v", x.args, end, x.end)
		}
	}
}

// Q17.d: the programs that a person, the harness and an editor start are ways into the hub and do nothing themselves. So none
// of them can do an act of a module another way: they hold no code of a module, but the way itself.
// serves: Q17
func TestTheWaysIntoSEHoldNoModule(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	ways := []string{"se/cmd/se", "se/cmd/se-hook"}
	out, err := exec.Command("go", append([]string{"list", "-deps"}, ways...)...).Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	free := append(ways, "se/internal/cli/route")
	seen := 0
	for _, p := range strings.Fields(string(out)) {
		if slices.Contains(free, p) {
			seen++
			continue
		}
		for _, m := range ms {
			for _, d := range m.Code {
				if m.Element != hub.ModuleName && (p == "se/"+d || strings.HasPrefix(p, "se/"+d+"/")) && !strings.HasPrefix(p, "se/internal/io/") {
					t.Errorf("se or se-hook depends on %s, code of the module %s: send its request", p, m.Element)
				}
			}
		}
	}
	if seen != len(free) {
		t.Errorf("%d of %v are in the list of go", seen, free)
	}
}
