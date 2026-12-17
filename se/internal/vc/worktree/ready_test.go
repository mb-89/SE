package worktree

import (
	"errors"
	"os"
	"path/filepath"
	"se/internal/msg/kit"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
)

// ready makes a worktree with Setup on the fakes, forgets the runs of Setup, and gives the options of Check with
// the worker's environment from Setup.
func (w *world) ready(t *testing.T) CheckOptions {
	t.Helper()
	r, err := Setup(w.options())
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	w.runs, w.envs = nil, map[string][]string{}
	return CheckOptions{VCS: w.g, Identity: w.g, Dir: r.Dir, Branch: r.Branch, Env: r.Env, Programs: w.programs}
}

// rules gives the rule and severity of each finding, in order.
func rules(fs []msg.Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule+" "+f.Severity)
	}
	return out
}

func check(t *testing.T, o CheckOptions) []msg.Finding {
	t.Helper()
	fs, err := Check(o)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return fs
}

// one checks that fs is exactly one finding of the rule and severity, whose text holds each of want.
func one(t *testing.T, fs []msg.Finding, rule, severity string, want ...string) msg.Finding {
	t.Helper()
	if len(fs) != 1 || fs[0].Rule != rule || fs[0].Severity != severity {
		t.Fatalf("findings %q; want one %s %s", rules(fs), rule, severity)
	}
	text := fs[0].Cause + " | " + fs[0].Expectation + " | " + fs[0].Remedy
	for _, s := range want {
		if !strings.Contains(text, s) {
			t.Errorf("the finding %q does not say %q", text, s)
		}
	}
	return fs[0]
}

// R-1: a worktree from Setup, with every answer fine, gives no finding.
func TestReadyWorktreeGivesNoFinding(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n", "web/package-lock.json": "{}\n", ".githooks/pre-commit": "#!/bin/sh\n"})
	o := w.ready(t)
	if fs := check(t, o); len(fs) != 0 {
		t.Fatalf("findings %q; want none", rules(fs))
	}
	if !slices.Equal(w.runs, []string{": go mod download", "/web: npm ls --offline"}) {
		t.Errorf("runs %q; want one offline question per marker", w.runs)
	}
	w = newWorld(t, map[string]string{"README.md": "no dependencies\n"})
	if fs := check(t, w.ready(t)); len(fs) != 0 || len(w.runs) != 0 {
		t.Fatalf("a project with no marker: findings %q, runs %q; want none", rules(fs), w.runs)
	}
}

// R-2 (card): dependencies not installed give one critical finding with the marker and the tool's output.
func TestNoDependencies(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n"})
	o := w.ready(t)
	w.fail["go mod download"] = sio.Result{Exit: 1, Stderr: "module lookup disabled by GOPROXY=off"}
	f := one(t, check(t, o), "worktree.deps", "critical", "go.mod", "GOPROXY=off", "go mod download")
	if f.Path != "go.mod" {
		t.Errorf("path %q; want go.mod", f.Path)
	}
}

// R-2b: uv answers 0 but would make the project environment: the dependencies are not installed.
func TestUvWouldCreateEnvironment(t *testing.T) {
	w := newWorld(t, map[string]string{"py/uv.lock": "x\n"})
	o := w.ready(t)
	w.fail["uv sync --locked --check --offline"] = sio.Result{Stderr: "Would create project environment at: .venv\nWould make no changes"}
	one(t, check(t, o), "worktree.deps", "critical", "py/uv.lock", "uv sync --frozen")
}

// R-3 (card): another project's hooks give one critical finding: set for the worktree, or leaking in from the
// repository's or the global settings.
func TestOtherProjectsHooks(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n", ".githooks/pre-commit": "#!/bin/sh\n"})
	o := w.ready(t)
	other := filepath.FromSlash("/home/dev/other/.githooks")
	if err := w.g.WorktreeHooks(o.Dir, other); err != nil {
		t.Fatal(err)
	}
	one(t, check(t, o), "worktree.hooks", "critical", other, filepath.Join(o.Dir, ".githooks"))

	w = newWorld(t, map[string]string{"go.mod": "module x\n"})
	o = w.ready(t)
	dir := Folder(w.state, "work/two")
	if err := w.g.AddWorktree(dir, "work/two", "main"); err != nil {
		t.Fatal(err)
	}
	w.g.SetConfig("core.hooksPath", other)
	o.Dir, o.Branch = dir, "work/two"
	one(t, check(t, o), "worktree.hooks", "critical", other, os.DevNull)
}

// R-4 (card): no Git identity gives one critical finding with the remedy of WE1.1.
func TestNoIdentity(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n"})
	o := w.ready(t)
	w.g.NoIdentity()
	one(t, check(t, o), "worktree.identity", "critical", "git config --global user.name", "user.email")
}

// R-5 (card): an inherited virtual environment gives exactly one info finding that names the variable and the
// PATH folder.
func TestInheritedVirtualEnvironment(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n"})
	o := w.ready(t)
	venv := filepath.FromSlash("/home/dev/other/.venv")
	o.Env = append(o.Env, "VIRTUAL_ENV="+venv)
	for i, kv := range o.Env {
		if strings.HasPrefix(kv, "PATH=") {
			o.Env[i] = "PATH=" + filepath.Join(venv, "bin") + string(filepath.ListSeparator) + strings.TrimPrefix(kv, "PATH=")
		}
	}
	one(t, check(t, o), "worktree.env", "info", "VIRTUAL_ENV", filepath.Join(venv, "bin"))
}

// R-6 (card): the four gaps at once give four findings, one per rule; the blocking ones are critical.
func TestEachGapOneFinding(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n"})
	o := w.ready(t)
	w.fail["go mod download"] = sio.Result{Exit: 1, Stderr: "missing"}
	if err := w.g.WorktreeHooks(o.Dir, "/elsewhere/.githooks"); err != nil {
		t.Fatal(err)
	}
	w.g.NoIdentity()
	o.Env = append(o.Env, "VIRTUAL_ENV=/elsewhere/.venv")
	got := rules(check(t, o))
	want := []string{"worktree.identity critical", "worktree.hooks critical", "worktree.deps critical", "worktree.env info"}
	if !slices.Equal(got, want) {
		t.Fatalf("findings %q; want %q", got, want)
	}
}

// R-7: the check asks offline and installs nothing; the repository does not change.
func TestCheckChangesNothing(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n", "py/uv.lock": "x\n", "web/package-lock.json": "{}\n"})
	o := w.ready(t)
	before, _ := w.g.Branches()
	_, hooks, _, _ := w.g.Worktree(o.Dir)
	check(t, o)
	want := []string{": go mod download", "/py: uv sync --locked --check --offline", "/web: npm ls --offline"}
	if !slices.Equal(w.runs, want) {
		t.Fatalf("runs %q; want %q", w.runs, want)
	}
	if env := w.envs[": go mod download"]; !slices.Contains(env, "GOPROXY=off") {
		t.Errorf("go asked with %q; want GOPROXY=off", env)
	}
	after, _ := w.g.Branches()
	_, hooks2, _, _ := w.g.Worktree(o.Dir)
	if !slices.Equal(before, after) || hooks != hooks2 {
		t.Errorf("the repository changed: branches %v to %v, hooks %q to %q", before, after, hooks, hooks2)
	}
}

// R-8: a tool that is not installed, or too old to answer offline, gives info worktree.unchecked, never "ready".
func TestToolMissingIsUnchecked(t *testing.T) {
	w := newWorld(t, map[string]string{"py/uv.lock": "x\n", "web/package-lock.json": "{}\n"})
	o := w.ready(t)
	w.gone["npm"] = true
	w.fail["uv sync --locked --check --offline"] = sio.Result{Exit: 2, Stderr: "error: unexpected argument '--check' found"}
	got := rules(check(t, o))
	if want := []string{"worktree.unchecked info", "worktree.unchecked info"}; !slices.Equal(got, want) {
		t.Fatalf("findings %q; want %q", got, want)
	}
}

// R-9: each finding meets the finding type; the ids are unique.
func TestFindingsMeetTheType(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n", "web/package-lock.json": "{}\n"})
	o := w.ready(t)
	w.fail["go mod download"] = sio.Result{Exit: 1, Stderr: "missing"}
	w.gone["npm"] = true
	w.g.NoIdentity()
	if err := w.g.WorktreeHooks(o.Dir, "/elsewhere"); err != nil {
		t.Fatal(err)
	}
	o.Env = append(o.Env, "NODE_PATH=/elsewhere")
	fs := check(t, o)
	if len(fs) != 5 {
		t.Fatalf("findings %q; want 5", rules(fs))
	}
	ids := map[string]bool{}
	check := kit.Checker(t) // the rules of #Finding are CUE's: the bus checks each finding (MSG1.4)
	for _, f := range fs {
		if err := check(&f); err != nil {
			t.Errorf("%s: %v", f.ID, err)
		}
		if f.Type != "finding" || f.V != msg.Version("finding") || f.Link == "" {
			t.Errorf("%s: stamp %q v%d, link %q", f.ID, f.Type, f.V, f.Link)
		}
		if ids[f.ID] {
			t.Errorf("id %s twice", f.ID)
		}
		ids[f.ID] = true
	}
}

// refusedWith checks that err is a Q5 refusal with the ID in detail.id (DEC-U81).
func refusedWith(t *testing.T, err error, id string) {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) || r.Cause == "" || r.Expectation == "" || r.Remedy == "" || r.Detail["id"] != id {
		t.Fatalf("want a refusal %s with cause, expectation and remedy; got %#v", id, err)
	}
}

// R-10: facts that break #Facts give a refusal, not an empty list.
func TestBadFactsRefused(t *testing.T) {
	fs, err := findings(facts{})
	if fs != nil {
		t.Errorf("findings %q; want none", rules(fs))
	}
	refusedWith(t, err, "worktree.check.facts")
}

// R-11: a port that fails gives a refusal and no findings.
func TestPortFaultRefused(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n"})
	o := w.ready(t)
	o.Dir = Folder(w.state, "work/none") // no working tree there
	fs, err := Check(o)
	if fs != nil {
		t.Errorf("findings %q; want none", rules(fs))
	}
	refusedWith(t, err, "worktree.check.port")
}
