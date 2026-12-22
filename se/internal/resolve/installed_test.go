package resolve_test

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/resolve"
)

// The component list of se.yaml names the installed modules of a project: not se, and not a template module that names
// its own source.
func TestTheComponentListNamesModules(t *testing.T) {
	for text, want := range map[string]string{
		"":                                   "",
		"project: {name: x}\n":               "",
		"components: {se: {connect: {}}}\n":  "",
		"components: {twin: {}, echo: {}}\n": "echo twin",
		"components:\n  acme: {dev: true, path: ../acme, version: v1.0.0}\n  far: {remote: x, version: v1.0.0}\n  echo: {optional: true}\n": "echo",
	} {
		p, err := resolve.ReadProject([]byte(text))
		if err != nil || strings.Join(p.Modules, " ") != want || p.Modules == nil {
			t.Errorf("%q: %#v %v; want %q", text, p.Modules, err, want)
		}
		if slices.Contains(p.Optional, "echo") != strings.Contains(text, "optional") {
			t.Errorf("%q: optional %v", text, p.Optional)
		}
	}
}

// A program row with a fault is refused with its field, and takes no other module down.
func TestAFaultInAProgramRow(t *testing.T) {
	fsys := fstest.MapFS{"good/module.yaml": {Data: []byte("template: manifest/1\nelement: good\nprogram: {file: g, version: 1.0.0, names: [good/ask]}\n")}}
	for name, row := range map[string]string{
		"file":    "{file: ../x, version: 1.0.0, names: [a/b]}",
		"version": "{file: x, names: [a/b]}",
		"names":   "{file: x, version: 1.0.0}",
		"form":    "{file: x, version: 1.0.0, names: [ab]}",
		"twice":   "{file: x, version: 1.0.0, names: [a/b, a/b]}",
		"field":   "{file: x, version: 1.0.0, names: [a/b], colour: red}",
	} {
		fsys[name+"/module.yaml"] = &fstest.MapFile{Data: []byte("template: manifest/1\nelement: " + name + "\nprogram: " + row + "\n")}
	}
	ms, bad := resolve.Installed(fsys, "/m", nil)
	if len(ms) != 1 || ms[0].Element != "good" || len(bad) != 6 {
		t.Fatalf("%d modules, %d refused; want good alone and 6 refused", len(ms), len(bad))
	}
	for _, r := range bad {
		if !strings.HasPrefix(r.Cause, "the module folder /m/") || r.Remedy == "" {
			t.Errorf("%+v", r)
		}
	}
}

// Two modules that answer one request: the first in the order of the names has it.
func TestOneModuleAnswersARequest(t *testing.T) {
	of := func(e string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("template: manifest/1\nelement: " + e + "\nprogram: {file: x, version: 1.0.0, names: [a/ask]}\n")}
	}
	ms, bad := resolve.Installed(fstest.MapFS{"a/module.yaml": of("a"), "b/module.yaml": of("b")}, "/m", nil)
	if len(ms) != 1 || ms[0].Element != "a" || len(bad) != 1 || !strings.Contains(bad[0].Cause, "a/ask has an answer already, from a") {
		t.Errorf("%v %+v", ms, bad)
	}
}
