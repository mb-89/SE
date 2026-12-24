package testsel

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/cli"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// legWorld is a project with the leg a: a module that uses the module b (with a contract), the module n (with only its
// module.yaml) and the package s (in no module). Its tests alone use the package t. The module c is not its. The Go
// module is in the folder se, as SE's own.
func legWorld(t *testing.T) (doorset.IO, *fakefiles.Fake) {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	for _, p := range []string{"se.yaml", "se/go.mod", "se/a/module.yaml", "se/a/a.go", "se/a/contract_test.go", "se/a/part/part.go",
		"se/b/module.yaml", "se/b/examples.cue", "se/b/b.go", "se/b/door_contract_test.go", "se/b/b_test.go", "se/b/inner/inner.go", "se/n/module.yaml", "se/n/n.go", "se/s/s.go",
		"se/t/t.go", "se/c/module.yaml", "se/c/examples.cue", "se/c/c.go", "docs/a.md", ".github/workflows/leg.yml", "se/ab/ab.go"} {
		if err := tree.Seed(p, []byte("{}\n")); err != nil {
			t.Fatal(err)
		}
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	p.Teach(programs.Line("go", inModule("se", goListArgs())), sio.Result{Stdout: `{"ImportPath": "m/b/inner", "Dir": "/r/se/b/inner", "GoFiles": ["inner.go"]}
{"ImportPath": "m/b", "Dir": "/r/se/b", "GoFiles": ["b.go"], "TestGoFiles": ["b_test.go", "door_contract_test.go"], "Deps": ["m/b/inner"]}
{"ImportPath": "m/n", "Dir": "/r/se/n", "GoFiles": ["n.go"]}
{"ImportPath": "m/s", "Dir": "/r/se/s", "GoFiles": ["s.go"], "IgnoredGoFiles": ["s_windows.go"]}
{"ImportPath": "m/t", "Dir": "/r/se/t", "GoFiles": ["t.go"]}
{"ImportPath": "m/c", "Dir": "/r/se/c", "GoFiles": ["c.go"]}
{"ImportPath": "m/ab", "Dir": "/r/se/ab", "GoFiles": ["ab.go"]}
{"ImportPath": "m/a", "Dir": "/r/se/a", "GoFiles": ["a.go"], "TestGoFiles": ["contract_test.go"], "Deps": ["m/b", "m/b/inner", "m/n", "m/s", "os"]}
{"ImportPath": "m/a.test", "Dir": "/tmp/go-build", "Deps": ["m/a [m/a.test]", "m/b", "m/b/inner", "m/n", "m/s", "m/t", "testing"]}
`})
	return doorset.IO{Files: tree, VCS: g, Programs: p, Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Harness: harness.NewFake(nil),
		Hub: hub.NewLazy(func() (*hub.Bus, error) { t.Error("the question asked the hub"); return nil, errors.New("no hub") })}, tree
}

// F29.c: a change to a platform module's code or contract selects its leg, and so does the contract of a module that it
// uses, and code that no contract stands before. A change elsewhere selects none.
func TestLegRunsOnItsModuleOrContract(t *testing.T) {
	for _, c := range []struct{ change, want, why string }{
		{"se/a/a.go", "run", "below se/a"},
		{"se/a/contract_test.go", "run", "below se/a"},
		{"se/a/part/part.go", "run", "below se/a"},
		{".github/workflows/leg.yml", "run", "below .github/workflows/leg.yml"},
		{"se/go.mod", "run", "rules the build"},
		{"se/s/s.go", "run", "no module"},
		{"se/s/s_windows.go", "run", "no module"},
		{"se/n/n.go", "run", "no contract"},
		{"se/b/examples.cue", "run", "contract of se/b"},
		{"se/b/module.yaml", "run", "contract of se/b"},
		{"se/b/door_contract_test.go", "run", "contract of se/b"},
		{"se/b/b.go", "skip", ""},
		{"se/b/b_test.go", "skip", ""},
		{"se/b/inner/inner.go", "skip", ""}, // a package inside the module b
		{"se/c/c.go", "skip", ""},
		{"se/c/examples.cue", "skip", ""},
		{"se/t/t.go", "skip", ""},
		{"se/ab/ab.go", "skip", ""}, // se/a is not se/ab
		{"docs/a.md", "skip", ""},
	} {
		x, tree := legWorld(t)
		_ = tree.Seed(c.change, []byte("changed\n"))
		a := Test(x, []string{"--leg", "se/a", ".github/workflows/leg.yml"}, nil)
		first, rest, _ := strings.Cut(a.Result, "\n")
		if a.Kind != cli.Done || a.Exit != 0 || first != c.want || c.why != "" && (!strings.Contains(rest, c.change+": ") || !strings.Contains(rest, c.why)) {
			t.Errorf("%s: %+v; want %s, with %q", c.change, a, c.want, c.why)
		}
	}
	x, tree := legWorld(t)
	tree.Delete("se/s/s.go")
	if a := Test(x, []string{"--leg", "se/a"}, nil); !strings.HasPrefix(a.Result, "run\nse/s/s.go: ") {
		t.Errorf("a file that is gone: %+v", a)
	}
	x, _ = legWorld(t)
	if a := Test(x, []string{"--leg", "se/a", "--since", "4b825dc"}, nil); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "run\n") || !strings.Contains(a.Result, "4b825dc") {
		t.Errorf("a commit that Git does not know: %+v", a)
	}
	if a := Test(x, []string{"--leg", "se/a", "--since", "HEAD"}, nil); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "skip") {
		t.Errorf("nothing changed: %+v", a)
	}
}

// In a project with a modules.yaml the suite of a module is its contract.
func TestLegReadsModulesYAML(t *testing.T) {
	for change, want := range map[string]string{"c/c.go": "skip", "c/contract_test.go": "run", "b/b.go": "run"} {
		x, tree, p := contractWorld(t)
		p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: `{"ImportPath": "m/c", "Dir": "/r/c", "GoFiles": ["c.go"], "TestGoFiles": ["contract_test.go"]}
{"ImportPath": "m/b", "Dir": "/r/b", "GoFiles": ["b.go"], "Deps": ["m/c"]}
`})
		_ = tree.Seed(change, []byte("package x\n\n// changed\n"))
		if a := Test(x, []string{"--leg", "b"}, nil); !strings.HasPrefix(a.Result, want) {
			t.Errorf("%s: %+v; want %s", change, a, want)
		}
	}
}

// The question changes nothing: it writes no file and asks no hub (legWorld fails each use). A wrong question is refused,
// for a leg that names no file would never run.
func TestLegCommandKeepsNothing(t *testing.T) {
	x, tree := legWorld(t)
	_ = tree.Seed("se/a/a.go", []byte("changed\n"))
	before := tree.Snapshot()
	if a := Test(x, []string{"--leg", "se/a"}, nil); !strings.HasPrefix(a.Result, "run\n") {
		t.Errorf("%+v", a)
	}
	if after := tree.Snapshot(); len(after) != len(before) {
		t.Errorf("%d files before, %d after", len(before), len(after))
	}
	for _, args := range [][]string{{"--leg"}, {"--leg", "se/gone"}, {"--leg", "se/a", "--since"}, {"--since", "HEAD"}, {"--leg", "se/a", "--all"}} {
		if a := Test(x, args, nil); a.Kind != cli.Refusal {
			t.Errorf("%q: %+v; want a refusal", args, a)
		}
	}
	x.Programs = missing{x.Programs}
	if a := Test(x, []string{"--leg", "se/a"}, nil); a.Kind == cli.Done { // the caller then runs the leg
		t.Errorf("go did not run: %+v", a)
	}
}

// F29.c: each job of the workflows on a Windows runner waits for a job that asks whether the change reaches it. One that only a
// person starts by hand does not ask.
func TestEveryWindowsJobAsksFirst(t *testing.T) {
	workflows, err := filepath.Glob("../../../.github/workflows/*.yml")
	if err != nil || len(workflows) == 0 {
		t.Fatalf("no workflows: %v", err)
	}
	windows := 0
	for _, w := range workflows {
		b, err := os.ReadFile(w)
		if err != nil {
			t.Fatal(err)
		}
		n, silent := windowsJobs(t, b)
		windows += n
		for _, j := range silent {
			t.Errorf("%s: the job %s runs on Windows and waits for no job with the action .github/actions/leg", w, j)
		}
	}
	if windows == 0 {
		t.Error("no Windows job found: the test looks for the wrong words")
	}
	if n, silent := windowsJobs(t, []byte("jobs:\n  a: {runs-on: windows-latest}\n  b: {runs-on: '${{ matrix.os }}', strategy: {matrix: {os: [windows-latest]}}}\n  c: {runs-on: ubuntu-latest}\n")); n != 2 || len(silent) != 2 {
		t.Errorf("a sample: %d Windows jobs, %q do not ask", n, silent)
	}
	const job = "jobs:\n  a: {runs-on: windows-latest}\n"
	if n, _ := windowsJobs(t, []byte("on: {workflow_dispatch: {inputs: {tests: {default: ''}}}}\n"+job)); n != 0 {
		t.Errorf("by hand alone: %d jobs must ask; want none", n)
	}
	if n, silent := windowsJobs(t, []byte("on: {workflow_dispatch: {inputs: {}}, push: {branches: [main]}}\n"+job)); n != 1 || len(silent) != 1 {
		t.Errorf("by hand and at a push: %d jobs, %q do not ask", n, silent)
	}
}

// windowsJobs gives the number of jobs of the workflow that can run on Windows, and those of them that do not ask first.
// A job whose systems come from another job counts: the text of the job does not say them.
func windowsJobs(t *testing.T, workflow []byte) (n int, silent []string) {
	t.Helper()
	type job struct {
		RunsOn   any       `yaml:"runs-on"`
		Strategy any       `yaml:"strategy"`
		Needs    yaml.Node `yaml:"needs"`
		Steps    []struct {
			Uses string `yaml:"uses"`
		} `yaml:"steps"`
	}
	var w struct {
		On   any `yaml:"on"`
		Jobs map[string]job
	}
	if err := yaml.Unmarshal(workflow, &w); err != nil {
		t.Fatal(err)
	}
	if on, ok := w.On.(map[string]any); ok && len(on) == 1 && on["workflow_dispatch"] != nil { // only a person starts it, so nobody has to ask
		return 0, nil
	}
	for name, j := range w.Jobs {
		where, _ := yaml.Marshal([]any{j.RunsOn, j.Strategy})
		if !strings.Contains(string(where), "windows") && !strings.Contains(string(where), "needs.") {
			continue
		}
		n++
		asks := false
		for _, need := range append(j.Needs.Content, &j.Needs) {
			for _, s := range w.Jobs[need.Value].Steps {
				asks = asks || s.Uses == "./.github/actions/leg"
			}
		}
		if !asks {
			silent = append(silent, name)
		}
	}
	return n, silent
}
