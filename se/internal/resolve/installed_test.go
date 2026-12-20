package resolve_test

import (
	"slices"
	"testing"
	"testing/fstest"

	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// installedEcho is the module folder of an installed module with a program (MOD1.11 P2).
func installedEcho() fstest.MapFS {
	return fstest.MapFS{
		"echo/module.yaml": {Data: []byte("template: manifest/1\nelement: echo\nprogram: {file: echo, version: 1.0.0, names: [echo/ask]}\n")},
		"echo/echo":        {Data: []byte("program")},
		"README.md":        {Data: []byte("not a module folder")},
		"empty/x":          {Data: []byte("a folder with no module.yaml is no module")},
	}
}

// MOD1.11: the resolver reads installed module folders beside the built-in modules, and a project's components name
// which of them are candidates.
func TestInstalledModulesAreNamedByComponents(t *testing.T) {
	names, err := fakehub.Contracts(t).Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	im, err := resolve.Installed(installedEcho(), "/h/.se/modules")
	if err != nil || len(im) != 1 || im[0].Element != "echo" || im[0].Program == nil || im[0].Program.File != "echo" ||
		im[0].Dir() != "/h/.se/modules/echo" {
		t.Fatalf("installed: %+v %v", im, err)
	}
	all := slices.Concat(ms, im)
	for _, tc := range []struct {
		yaml string
		ok   bool
		id   string
	}{
		{"components:\n  se: {}\n  echo: {}\n", true, ""},
		{"components:\n  se: {}\n", true, ""},
		{"components:\n  se: {}\n  ghost: {}\n", false, resolve.IDComponentUnknown},
		{"components:\n  se: {}\n  help: {}\n", false, resolve.IDComponentUnknown}, // a built-in module is no installed one
	} {
		p, err := resolve.ReadProject([]byte(tc.yaml))
		if err != nil {
			t.Fatal(err)
		}
		plan, errs := resolve.Check(p, names, all)
		if tc.ok != (len(errs) == 0) || (!tc.ok && errs[0].ID != tc.id) {
			t.Errorf("%q: plan %v errors %v; want ok %v %s", tc.yaml, plan != nil, errs, tc.ok, tc.id)
		}
	}
	p, _ := resolve.ReadProject([]byte("components:\n  se: {}\n  echo: {}\n  alpha: {}\n"))
	if !slices.Equal(p.Components, []string{"alpha", "echo"}) {
		t.Errorf("components %v; want alpha, echo", p.Components)
	}
}

// MOD1.11: an installed module's folder is named by its element, and its program is a file name.
func TestInstalledFolderIsRefusedWhenBroken(t *testing.T) {
	wrong := fstest.MapFS{"echo/module.yaml": {Data: []byte("template: manifest/1\nelement: other\n")}}
	if _, err := resolve.Installed(wrong, "/m"); err == nil {
		t.Error("a folder named echo with the element other passed")
	}
	far := fstest.MapFS{"echo/module.yaml": {Data: []byte("template: manifest/1\nelement: echo\nprogram: {file: ../echo, version: 1.0.0}\n")}}
	if _, err := resolve.Installed(far, "/m"); err == nil {
		t.Error("a program outside the module's folder passed")
	}
	if ms, err := resolve.Installed(fstest.MapFS{}, "/m"); err != nil || len(ms) != 0 {
		t.Errorf("an empty folder: %v %v", ms, err)
	}
}
