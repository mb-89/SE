package errshape_test

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/checks/errshape"
	"se/internal/errid/register"
	"se/internal/resolve"
)

// ER1.2 to ER1.5, new 6.5 sentence: err.shape gives no finding for the whole code of SE. That se help shows each declared ID is
// TestHelpShowsAnError.
func TestErrorsHaveTheirShape(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, m := range ms {
		for _, e := range m.Rules {
			ids[register.Name(e.Name)] = true
		}
	}
	top := filepath.Join("..", "..", "..")
	n := 0
	for _, root := range []string{"internal", "cmd", "process", "std", "tools", "tests"} {
		err := filepath.WalkDir(filepath.Join(top, filepath.FromSlash(root)), func(p string, d fs.DirEntry, err error) error {
			if d != nil && d.IsDir() && d.Name() == "testdata" {
				return fs.SkipDir
			}
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(top, p)
			own := "se/" + filepath.ToSlash(rel)
			doors := map[string]errshape.Door{}
			files, _ := filepath.Glob(filepath.Join(filepath.Dir(p), "*.go"))
			for _, f := range files {
				if b, err := os.ReadFile(f); err == nil && !strings.HasSuffix(f, "_test.go") {
					maps.Copy(doors, errshape.Doors(own, b))
				}
			}
			n += len(doors)
			for _, x := range errshape.Find(own, b, errshape.Project{Registered: func(name string) bool { return ids[name] }, Doors: doors}) {
				t.Errorf("%s:%d: %s; remedy: %s", rel, x.Line, x.Cause, x.Remedy)
			}
			return nil
		})
		if err != nil {
			t.Error(err)
		}
	}
	if n == 0 {
		t.Error("no door found; want those of the hub, the local door and the programs")
	}
}
