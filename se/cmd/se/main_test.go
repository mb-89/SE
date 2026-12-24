package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/localdoor"
	"se/internal/io/localdoor/hookport"
	"se/internal/io/vcs"
	"se/internal/msg/kit"
	"se/internal/state"
)

// Finding 4 of the wave 2 review (C13): se in a subfolder of a project, and a hook event from one, work on the
// repository's top folder.
func TestSubfolder(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real modules: set SE_REAL=1")
	}
	top := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", top).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	sub := filepath.Join(top, "ch6", "designs")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(top, "se.yaml"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	other, marked := t.TempDir(), t.TempDir() // marked: se.yaml in no repository is foreign (C13 error 1)
	if err := os.WriteFile(filepath.Join(marked, "se.yaml"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]string{top: "SE", sub: "SE", other: "foreign", marked: "foreign"} {
		var opened []*vcs.Real
		x := modules(other, nil, &opened, hub.NewStatic(clock.Real{}), nil, time.Time{}).At(dir)
		defer closeAll(opened)
		if m := state.Mode(x); m != want {
			t.Errorf("%s: %s", dir, m)
		}
		if want == "SE" {
			if p, err := x.Files.Rel(filepath.Join(top, "notes", "a.md")); err != nil || p != "notes/a.md" {
				t.Errorf("%s: %q %v", dir, p, err)
			}
		}
	}
}

// Finding 17 of the wave 2 review and finding 18 of the wave 3 review: no global mutable state. No package fills a
// table in init, and no package has a variable at package level, exported or not, but a sentinel error, a compiled
// regular expression or replacer, and an embedded file held as a string or an embed.FS: main and app build the rest and pass it in.
// One value more, by its name: what is worked out once from an embedded file can change as little as the file. No name joins it:
// once SE can declare a value as pure and computed once, this one is declared so, and the exception goes.
func TestNoGlobalState(t *testing.T) {
	workedOut := map[string]bool{
		"../../internal/resolve/manifest.go builtin": true, // the manifests of SE: to decode them again took half the time of the case tables
		"../../internal/process/model.go builtin":    true, // the full process of SE: to load it again took 26 ms at each command, and half the time of the tests of app
	}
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
							if n.Name != "_" && !fixed(d, v, i) && !workedOut[filepath.ToSlash(p)+" "+n.Name] { // "_": a compile-time interface check, no state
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

func closeAll(gs []*vcs.Real) {
	for _, g := range gs {
		_ = g.Close()
	}
}

// HUB1.3 S19: with SE_HUB_OFF=1, se starts and joins no hub, and every lazy hub of the process (one per folder of
// At) routes on one static router.
func TestHubOffStartsNoHub(t *testing.T) {
	dir, run := t.TempDir(), t.TempDir()
	var opened []*vcs.Real
	x := modules(dir, map[string]string{hub.OffEnv: "1", hub.DirEnv: run}, &opened, hub.NewStatic(clock.Real{}), nil, time.Time{})
	defer closeAll(opened)
	defer x.Hub.Close()
	y := x.At(dir)
	defer y.Hub.Close()
	work, err := x.Hub.Port("work")
	if err != nil {
		t.Fatalf("Port with the hub off: %v", err)
	}
	if err := work.Write("work/state", kit.Load(t, "state/se-status.yaml")...); err != nil {
		t.Fatal(err)
	}
	agent, err := y.Hub.Port("agent")
	if err != nil {
		t.Fatal(err)
	}
	if v, err := agent.Read("work/state"); err != nil || !v.Provided {
		t.Errorf("a second lazy hub of the process: %+v %v; want the value", v, err)
	}
	if files, _ := os.ReadDir(run); len(files) != 0 {
		t.Errorf("the hub's runtime folder has %d files with the hub off", len(files))
	}
}

// Each hook of the agent has its own short time, however long a hub takes to start; a command waits for the hub.
func TestAHookHasItsOwnTime(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	for _, x := range []struct {
		args string
		end  time.Time
	}{
		{"hook SessionStart", now.Add(localdoor.StartWait)},
		{"hook PostToolUse", now.Add(hookport.HookWait)},
		{"hook SessionEnd", now.Add(hookport.HookWait)},
		{"status", time.Time{}},
		{"", time.Time{}},
	} {
		if end := hookEnd(strings.Fields(x.args), now); !end.Equal(x.end) {
			t.Errorf("se %s waits until %v, want %v", x.args, end, x.end)
		}
	}
}
