package resolve_test

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
	"se/internal/testkit/shipped"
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

// F66.c: the candidates of a plan are the hub's own parts and the installed folders that the component list names.
// SE's own modules are default entries of the list and take the same way as any other module.
func TestInstalledModulesAreNamedByComponents(t *testing.T) {
	names, err := fakehub.Contracts(t).Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	core, err := resolve.Core()
	if err != nil {
		t.Fatal(err)
	}
	im, err := resolve.Installed(installedEcho(), "/h/.se/modules")
	if err != nil || len(im) != 1 || im[0].Element != "echo" || im[0].Program == nil || im[0].Program.File != "echo" ||
		im[0].Dir() != "/h/.se/modules/echo" {
		t.Fatalf("installed: %+v %v", im, err)
	}
	own, err := resolve.Installed(shipped.FS(), "/h/.se/modules")
	if err != nil {
		t.Fatal(err)
	}
	noWork := slices.DeleteFunc(slices.Clone(own), func(m *resolve.Manifest) bool { return m.Element == "work" })
	for _, tc := range []struct {
		name, yaml string
		ms         []*resolve.Manifest
		missing    string // the component the refusal names; "" for a plan
	}{
		{"an added module", "components:\n  se: {}\n  echo: {}\n", slices.Concat(core, own, im), ""},
		{"the default list", "", slices.Concat(core, own), ""},
		{"a default entry named again", "components:\n  help: {}\n", slices.Concat(core, own), ""},
		{"a module nobody installed", "components:\n  ghost: {}\n", slices.Concat(core, own), "ghost"},
		{"a template module with its own source", "components:\n  acme: {dev: true, path: ../acme, version: v1.0.0}\n", slices.Concat(core, own), ""},
		{"a door of the hub is no module", "components:\n  clock: {}\n", slices.Concat(core, own), "clock"},
		{"SE's own module, not installed", "", slices.Concat(core, noWork), "work"},
		{"nothing installed", "", core, "agent, benchmark, checks"},
	} {
		plan, errs := resolve.Check(project(t, tc.yaml), names, tc.ms)
		if tc.missing == "" {
			if len(errs) > 0 {
				t.Errorf("%s: %v", tc.name, errs)
			}
			continue
		}
		if plan != nil || !slices.ContainsFunc(errs, func(r *msg.Refusal) bool {
			return r.ID == resolve.IDComponentUnknown && strings.Contains(r.Cause, "names "+tc.missing)
		}) {
			t.Errorf("%s: plan %v, errors %v; want %s for %s", tc.name, plan != nil, errs, resolve.IDComponentUnknown, tc.missing)
		}
	}
	if p := project(t, "components:\n  se: {}\n  echo: {}\n"); !slices.Contains(p.Components, "echo") ||
		!slices.Contains(p.Components, "work") || slices.Contains(p.Components, "se") {
		t.Errorf("components %v; want echo beside the default entries, without se", p.Components)
	}
}

// F66.c: an installed module that the list does not name is in no plan (MOD1 D4).
func TestUnlistedModuleIsInNoPlan(t *testing.T) {
	ms := modules(t, echoMod, logMod)
	plan, errs := resolve.Check(resolve.Project{Components: []string{"echo"}}, tinyNames(), ms)
	if len(errs) > 0 || len(plan.Modules) != 1 || plan.Modules[0].Element != "echo" {
		t.Errorf("plan %+v, errors %v; want echo alone", plan, errs)
	}
}

// MOD1.11: the default list and the folders the installer writes are the same modules, and each folder of SE is
// either a module or a part of the hub.
func TestDefaultListIsWhatTheInstallerWrites(t *testing.T) {
	own, err := resolve.Installed(shipped.FS(), "/m")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range own {
		got = append(got, m.Element)
	}
	slices.Sort(got)
	if want := resolve.Defaults(); !slices.Equal(got, want) {
		t.Errorf("the installer writes %v; components.yaml names %v", got, want)
	}
	core, err := resolve.Core()
	if err != nil {
		t.Fatal(err)
	}
	every, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	if len(core)+len(own) != len(every) {
		t.Errorf("%d parts of the hub and %d modules; want the %d of SE", len(core), len(own), len(every))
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
