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
	return x, tree, state.New(x, []string{name}, starters...)
}

// T1 and T2 of PS6.1 (F11.h): a module's first commit holds the files of a project, byte for byte, with the module.yaml
// that names it and its folder of skills.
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
	for _, p := range []string{"se.yaml", ".gitignore", "module.yaml", "skills/.gitkeep"} {
		if _, err := x.VCS.Show("HEAD", p); err != nil {
			t.Errorf("the first commit holds no %s: %v", p, err)
		}
	}
	b, _ := tree.Read("module.yaml")
	if m, err := resolve.Parse("module.yaml", b); err != nil || m.Element != "demo" || m.Title != "demo" {
		t.Errorf("module.yaml reads as %+v, %v:\n%s", m, err, b)
	}
	_, project, _ := made(t, "demo")
	for _, p := range []string{"se.yaml", ".gitignore"} {
		m, _ := tree.Read(p)
		if want, err := project.Read(p); err != nil || string(m) != string(want) {
			t.Errorf("%s of a module %q, of a project %q, %v", p, m, want, err)
		}
	}
}

// T3 of PS6.1 (F11.h): a name that a module.yaml cannot have is refused, with what to do.
func TestModuleNameIsRefused(t *testing.T) {
	for _, name := range []string{"Demo", "demo_1", "1demo", "a/b", "", "demo\n"} {
		_, err := process.Module(name)
		var r *msg.Refusal
		if !errors.As(err, &r) || r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
			t.Errorf("the name %q: %v", name, err)
		}
	}
	for _, name := range []string{"null", "true", "a-1"} { // words that YAML reads as something else
		if _, err := process.ModuleFiles(name); err != nil {
			t.Errorf("the name %q: %v", name, err)
		}
	}
}

// T4 of PS6.1 (Q17.d): a module brings its module.yaml and its own skills, and nothing else.
func TestModuleFilesAreItsOwn(t *testing.T) {
	fs, err := process.ModuleFiles("demo")
	if err != nil || len(fs) != 2 {
		t.Fatalf("%v, %v", fs, err)
	}
	for _, p := range slices.Sorted(maps.Keys(fs)) {
		if p != "module.yaml" && !strings.HasPrefix(p, "skills/") {
			t.Errorf("a module gets %s", p)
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
