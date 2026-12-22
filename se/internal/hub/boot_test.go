package hub

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/testkit/shipped"
)

// F66.c: what the hub starts at its own start are the installed modules on the default component list: a module that
// is not installed, and an installed module that the list does not name, are not started.
func TestBootModulesComeFromTheList(t *testing.T) {
	boot, hosted, err := bootModules(shipped.FS(), "/m")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"checks", "learn", "sedoc", "work"}; !slices.Equal(hosted, want) || !boot["agent"] || !boot["vc"] {
		t.Errorf("boot %v, hosted %v; want the default list, and the parts of %v", boot, hosted, want)
	}
	extra := fstest.MapFS{
		"work/module.yaml": {Data: []byte("template: manifest/1\nelement: work\npart: true\n")},
		"echo/module.yaml": {Data: []byte("template: manifest/1\nelement: echo\npart: true\n")},
	}
	boot, hosted, err = bootModules(extra, "/m")
	if err != nil || len(boot) != 1 || !slices.Equal(hosted, []string{"work"}) {
		t.Errorf("boot %v, hosted %v, %v; want work alone", boot, hosted, err)
	}
	if boot, hosted, err = bootModules(noFolder{}, "/m"); err != nil || len(boot)+len(hosted) != 0 {
		t.Errorf("nothing installed: boot %v, hosted %v, %v; want none", boot, hosted, err)
	}
}

// F66.c, the inspection: the hub's code reads no module that is compiled into a program.
func TestHubReadsNoCompiledModule(t *testing.T) {
	for _, dir := range []string{".", "../../cmd/se-hub"} {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			b, err := os.ReadFile(p)
			for _, w := range []string{"resolve.Builtin", "resolve.Shipped", "se.Modules"} {
				if strings.Contains(string(b), w) {
					t.Errorf("%s reads %s", p, w)
				}
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
