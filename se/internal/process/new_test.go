package process_test

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/resolve"
	"se/internal/state"
)

// made is se new in an empty folder with the starters, on the fakes and the owners of the built-in modules.
func made(t *testing.T, name string, starters ...state.Starter) (sio.IO, *files.Fake, cli.Answer) {
	t.Helper()
	b := resolve.BuiltinTable()
	tree := files.NewFake(files.Rules{Owners: files.Owners(b.Owners), Local: b.Local})
	x := sio.IO{Files: tree, VCS: vcs.NewFake(tree), Env: map[string]string{}}
	return x, tree, state.New(x, cli.Term{}, false, []string{name}, starters...)
}

// T1 and T2 of PS6.1 (F11.h): a module is a project whose se.yaml says that it is a module, with a folder for its
// skills. The rest is a project's, byte for byte, and all of it is in the first commit.
func TestModuleRepository(t *testing.T) {
	starter, err := process.Module("demo")
	if err != nil {
		t.Fatal(err)
	}
	x, tree, a := made(t, "demo", starter)
	if a.Kind != cli.Done {
		t.Fatalf("se new --module demo: %+v", a)
	}
	log, err := x.VCS.Log("HEAD")
	if err != nil || len(log) != 1 || log[0].Trailers.Get("SE-Version") == "" {
		t.Fatalf("the commits %+v, %v", log, err)
	}
	_, project, _ := made(t, "demo")
	want := project.Snapshot()
	want["se.yaml"] = append(want["se.yaml"], "module:\n  template: manifest/1\n  short: dem\n"...)
	want["skills/.gitkeep"] = nil
	got := tree.Snapshot()
	delete(got, ".se/settings/se.yaml.json") // the record of the writes, which stays on this machine
	if !slices.Equal(slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want))) {
		t.Errorf("a module holds %v, want %v", slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)))
	}
	for p, b := range want {
		if string(got[p]) != string(b) {
			t.Errorf("%s of a module: %q, want %q", p, got[p], b)
		}
		if c, err := x.VCS.Show("HEAD", p); err != nil || string(c) != string(b) {
			t.Errorf("%s in the first commit: %q, %v", p, c, err)
		}
	}
	if sio.MarkOf(got["se.yaml"]) != sio.Marked {
		t.Error("a module is no SE project")
	}
}

// T3 of PS6.1 (F11.h): a name that a module cannot have is refused, with what to do.
func TestModuleNameIsRefused(t *testing.T) {
	for _, name := range []string{"Demo", "demo_1", "1demo", "a/b", "", "demo\n"} {
		_, err := process.Module(name)
		var r *msg.Refusal
		if !errors.As(err, &r) || r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
			t.Errorf("the name %q: %v", name, err)
		}
	}
	for _, name := range []string{"null", "true", "a-1"} { // words that YAML reads as something else
		if _, err := process.Module(name); err != nil {
			t.Errorf("the name %q: %v", name, err)
		}
	}
}

// T5 of PS6.1 (F11.h): the shell line of the registry reads the kind; a project is the one with no flag.
func TestNewTakesAKind(t *testing.T) {
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	tool, _ := reg.Get("new")
	for kind, words := range map[string][]string{"module": {"--module", "demo"}, "project": {"demo"}} {
		args, _, err := cli.ParseCorrected(tool, words)
		if err != nil || !maps.Equal(args, map[string]any{"name": "demo", "kind": kind}) {
			t.Errorf("se new %v: %v, %v", words, args, err)
		}
	}
	if h := cli.Help(tool); !strings.Contains(h, "[--project | --module]") {
		t.Errorf("the usage: %s", h)
	}
}
