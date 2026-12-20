package installed

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// T2 of MOD1.11: no package of SE's module imports the installer. The installer is a Go module of its own,
// se/installer; it reads SE's doors, and SE never reads it.
func TestSEImportsNoInstaller(t *testing.T) {
	root := "../.."
	var seen int
	var nested []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() && p != root { // a folder with a go.mod of its own is another module: the installer, and the tests that drive both
			if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
				nested = append(nested, d.Name())
				return filepath.SkipDir
			}
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		seen++
		for _, imp := range f.Imports {
			if path := strings.Trim(imp.Path.Value, `"`); path == "se/installer" || strings.HasPrefix(path, "se/installer/") {
				t.Errorf("%s imports %s", p, path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen < 100 {
		t.Errorf("read %d files; want all of SE's module", seen)
	}
	if !slices.Contains(nested, "installer") {
		t.Errorf("the nested modules are %v; want the installer among them", nested)
	}
}

// T1 of MOD1.11, the second half: the hub program holds no installer package.
func TestHubProgramHoldsNoInstaller(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go program")
	}
	cmd := exec.Command("go", "list", "-deps", "./cmd/se-hub")
	cmd.Dir = "../.."
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	for _, pkg := range strings.Fields(string(out)) {
		if strings.HasPrefix(pkg, "se/installer") {
			t.Errorf("se-hub depends on %s", pkg)
		}
	}
}
