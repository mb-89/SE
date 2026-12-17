package checks

import (
	"reflect"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/resolve"
)

// T3 (ST1.9 D3a): modules.yaml lists the modules in order; an unknown key is refused; no file is no modules.
func TestModulesYAML(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	if ms, err := Modules(tree); err != nil || ms != nil {
		t.Fatalf("no file: %+v %v", ms, err)
	}
	_ = tree.Seed("modules.yaml", []byte("format: modules/1\nmodule:\n"+
		"  - {name: gitio, folder: gitio, io: true, suite: gitio/g_test.go, blocks: [\"exec.Command(\\\"git\\\"\", net/http]}\n"+
		"  - {name: s, folder: s}\n"))
	ms, err := Modules(tree)
	want := []Module{{Name: "gitio", Folder: "gitio", Suite: "gitio/g_test.go", IO: true, Blocks: []string{`exec.Command("git"`, "net/http"}},
		{Name: "s", Folder: "s"}}
	if err != nil || !reflect.DeepEqual(ms, want) {
		t.Fatalf("%+v %v", ms, err)
	}
	_ = tree.Seed("modules.yaml", []byte("format: modules/1\nmodule:\n  - {name: s, colour: red}\n"))
	if _, err := Modules(tree); err == nil || !strings.Contains(err.Error(), "colour") {
		t.Errorf("unknown key: %v", err)
	}
}

// T2a (ST1.9 D2a): a process file in CUE has no format line and gives no se-002.
func TestProcessNoFormatLine(t *testing.T) {
	if f := formatOf(resolve.BuiltinTable().Formats, "process/steps.cue"); f != "" {
		t.Errorf("process/steps.cue asks format %s", f)
	}
}
