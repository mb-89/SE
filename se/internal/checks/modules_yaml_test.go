package checks

import (
	"reflect"
	"strings"
	"testing"

	"se/internal/checks/worktree"
	"se/internal/cli"
	"se/internal/io/files"
	"se/internal/resolve"
)

// T3 (ST1.9 D3a): modules.yaml lists the modules in order; an unknown key is refused; no file is said, and is
// not a project with no modules.
func TestModulesYAML(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	if ms, err := worktree.Modules(tree); ms != nil || err == nil || err.Error() != "not checked: modules.yaml is missing" {
		t.Fatalf("no file: %+v %v", ms, err)
	}
	_ = tree.Seed("modules.yaml", []byte("format: modules/1\nmodule:\n"+
		"  - {name: gitio, folder: gitio, io: true, suite: gitio/g_test.go, blocks: [\"exec.Command(\\\"git\\\"\", net/http]}\n"+
		"  - {name: s, folder: s}\n"))
	ms, err := worktree.Modules(tree)
	want := []worktree.Module{{Name: "gitio", Folder: "gitio", Suite: "gitio/g_test.go", IO: true, Blocks: []string{`exec.Command("git"`, "net/http"}},
		{Name: "s", Folder: "s"}}
	if err != nil || !reflect.DeepEqual(ms, want) {
		t.Fatalf("%+v %v", ms, err)
	}
	_ = tree.Seed("modules.yaml", []byte("format: modules/1\nmodule:\n  - {name: s, colour: red}\n"))
	if _, err := worktree.Modules(tree); err == nil || !strings.Contains(err.Error(), "colour") {
		t.Errorf("unknown key: %v", err)
	}
}

// T2a (ST1.9 D2a): a process file in CUE has no format line and gives no chk-038.
func TestProcessNoFormatLine(t *testing.T) {
	if f := formatOf(resolve.BuiltinTable().Formats, "process/steps.cue"); f != "" {
		t.Errorf("process/steps.cue asks format %s", f)
	}
}

// The rules that read modules.yaml tell with the answer that they did not run, once per run; a file that does not read
// stops the check: "0 findings" would be false.
func TestMissingModulesAreSaid(t *testing.T) {
	x := ruleWorld(t, map[string]string{"a/a.go": "// serves: Q9\npackage a\n", "a/b.go": "// serves: Q9\npackage a\n"})
	a := Check(x, []string{"--all"})
	if a.Kind != cli.Done || len(a.Warnings) != 1 ||
		a.Warnings[0].Cause != "chk-033, chk-036 not checked: modules.yaml is missing" || a.Warnings[0].Remedy == "" {
		t.Errorf("no modules.yaml: %+v; want one warning that names the two rules", a)
	}
	if first, _, _ := strings.Cut(a.Result, "\n"); first != "checked 3 files: 2 findings, 2 rules not checked" {
		t.Errorf("the first line is %q; want the rules that did not run beside the count", first)
	}
	own := ruleWorld(t, map[string]string{"a/a.go": "package a\n", "a/module.yaml": "template: manifest/1\nelement: rig\nshort: rig\n"})
	if a := Check(own, []string{"--all"}); a.Kind != cli.Done || len(a.Warnings) != 0 || strings.Contains(a.Result, "not checked") {
		t.Errorf("each module has a manifest: %+v; want no list asked for", a)
	}
	tree := x.Files.(*files.Fake)
	_ = tree.Seed("modules.yaml", []byte("format: modules/1\nmodule: []\n"))
	if a := Check(x, []string{"--all"}); a.Kind != cli.Done || len(a.Warnings) != 0 || strings.Contains(a.Result, "not checked") {
		t.Errorf("a list with no module: %+v; want no warning", a)
	}
	_ = tree.Seed("modules.yaml", []byte("module: [\n"))
	if a := Check(x, []string{"--all"}); a.Kind == cli.Done || !strings.Contains(a.Note.Cause, "not checked: modules.yaml cannot be read") {
		t.Errorf("a broken modules.yaml: %+v; want the check to fail", a)
	}
}
