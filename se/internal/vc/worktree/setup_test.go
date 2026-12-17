package worktree

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
)

// world is a repository on the git fake with one commit on main, and a programs fake that keeps each run with
// its folder and its environment.
type world struct {
	g     *vcs.Fake
	repo  string
	state string
	runs  []string            // "<folder>: <command line>", in order
	envs  map[string][]string // the environment of each run, by its line
	fail  map[string]sio.Result
	gone  map[string]bool // programs that are not installed
}

func newWorld(t *testing.T, tracked map[string]string) *world {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	for p, s := range tracked {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", true); err != nil {
		t.Fatal(err)
	}
	return &world{g: g, repo: filepath.FromSlash("/home/dev/project"), state: filepath.FromSlash("/home/dev/.local/state/se/project"),
		envs: map[string][]string{}, fail: map[string]sio.Result{}, gone: map[string]bool{}}
}

func (w *world) programs(dir string, env []string) sio.Programs {
	p := programs.NewFake()
	for name := range w.gone {
		p.Missing(name)
	}
	for _, name := range []string{"go", "uv", "npm"} {
		p.TeachProgram(name, func(args []string, _ string) sio.Result {
			line := programs.Line(name, args)
			key := filepath.ToSlash(strings.TrimPrefix(dir, w.dir())) + ": " + line
			w.runs = append(w.runs, key)
			w.envs[key] = env
			return w.fail[line]
		})
	}
	return p
}

func (w *world) dir() string { return Folder(w.state, "work/one") }

func (w *world) options() Options {
	return Options{VCS: w.g, Identity: w.g, Repo: w.repo, Dir: w.dir(), Branch: "work/one", Base: "main",
		Env: []string{"HOME=/home/dev", "PATH=/usr/bin"}, Programs: w.programs}
}

// refused checks that err is a Q5 refusal whose text holds each of want.
func refused(t *testing.T, err error, want ...string) {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) || r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
		t.Fatalf("want a refusal with cause, expectation and remedy; got %v", err)
	}
	text := r.Cause + " | " + r.Expectation + " | " + r.Remedy
	for _, s := range want {
		if !strings.Contains(text, s) {
			t.Errorf("the refusal %q does not say %q", text, s)
		}
	}
}

// untouched checks that no worktree, no branch and no run is left.
func (w *world) untouched(t *testing.T) {
	t.Helper()
	if _, _, _, ok := w.g.Worktree(w.dir()); ok {
		t.Error("a worktree is left")
	}
	if bs, _ := w.g.Branches(); !slices.Equal(bs, []string{"main"}) {
		t.Errorf("branches %v; want only main", bs)
	}
}

// W-1: one call gives a worktree on its own branch from base, its own hooks, and the dependencies installed, in
// this order.
func TestSetupMakesAReadyWorktree(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n", ".githooks/pre-commit": "#!/bin/sh\n"})
	r, err := Setup(w.options())
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	dir := w.dir()
	if r.Dir != dir || r.Branch != "work/one" {
		t.Fatalf("ready %q on %q; want %q on work/one", r.Dir, r.Branch, dir)
	}
	branch, hooks, set, ok := w.g.Worktree(dir)
	if !ok || branch != "work/one" {
		t.Fatalf("worktree on %q (there %v)", branch, ok)
	}
	if want := filepath.Join(dir, ".githooks"); !set || hooks != want {
		t.Errorf("hooks %q (set %v); want %q for this worktree only", hooks, set, want)
	}
	if !slices.Equal(w.runs, []string{": go mod download"}) {
		t.Errorf("runs %v; want go mod download in the worktree's top", w.runs)
	}
	want := []string{"worktree", "hooks", "go mod download"}
	if len(r.Steps) != len(want) {
		t.Fatalf("steps %q; want %q", r.Steps, want)
	}
	for i, s := range want {
		if !strings.HasPrefix(r.Steps[i], s) {
			t.Errorf("step %d is %q; want %q first", i, r.Steps[i], s)
		}
	}
}

// W-2: with no Git identity, Setup refuses before any change and names the remedy; it sets no identity itself.
func TestNoIdentityRefused(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n"})
	w.g.NoIdentity()
	_, err := Setup(w.options())
	refused(t, err, "identity", "git config --global user.name", "user.email")
	w.untouched(t)
	if len(w.runs) > 0 || len(w.g.Global) > 0 {
		t.Errorf("runs %v, global settings %v; want none", w.runs, w.g.Global)
	}
}

// W-3: a project with no .githooks folder gets no hooks at all in the worktree, not the main checkout's.
func TestNoHooksFolderClearsHooksPath(t *testing.T) {
	w := newWorld(t, map[string]string{"README.md": "x\n"})
	if _, err := Setup(w.options()); err != nil {
		t.Fatal(err)
	}
	if _, hooks, set, _ := w.g.Worktree(w.dir()); !set || hooks != "" {
		t.Errorf("hooks %q (set %v); want none, set for this worktree", hooks, set)
	}
}

// W-4: the variables that bind to another project are gone from the worker's environment, and so are the PATH
// entries of another virtual environment; the rest stays.
func TestInheritedEnvironmentDropped(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n"})
	o := w.options()
	sep := string(filepath.ListSeparator)
	venv := filepath.FromSlash("/home/dev/other/.venv")
	conda := filepath.FromSlash("/opt/conda/envs/old")
	marked := filepath.FromSlash("/home/dev/third/env/bin")
	path := strings.Join([]string{filepath.Join(venv, "bin"), filepath.FromSlash("/usr/local/bin"), filepath.Join(conda, "bin"),
		marked, filepath.FromSlash("/usr/bin")}, sep)
	o.Env = []string{"HOME=/home/dev", "LANG=C.UTF-8", "GOFLAGS=-mod=mod", "VIRTUAL_ENV=" + venv, "CONDA_PREFIX=" + conda,
		"PYTHONPATH=/x", "PYTHONHOME=/y", "NODE_PATH=/z", "GIT_DIR=/p/.git", "GIT_WORK_TREE=/p", "GIT_INDEX_FILE=/p/i",
		"GIT_CONFIG_GLOBAL=/p/c", "GIT_CONFIG_COUNT=1", "GIT_CONFIG=/p/d", "PATH=" + path}
	o.Venv = func(dir string) bool { return dir == marked }
	r, err := Setup(o)
	if err != nil {
		t.Fatal(err)
	}
	wantPath := "PATH=" + filepath.FromSlash("/usr/local/bin") + sep + filepath.FromSlash("/usr/bin")
	want := []string{"HOME=/home/dev", "LANG=C.UTF-8", "GOFLAGS=-mod=mod", wantPath}
	if !slices.Equal(r.Env, want) {
		t.Errorf("env %q;\nwant %q", r.Env, want)
	}
	if got := w.envs[": go mod download"]; !slices.Equal(got, want) {
		t.Errorf("the dependency step ran with %q; want the worker's environment", got)
	}
}

// W-5: one dependency step per marker file at the top or in a top-level folder; none without a marker.
func TestDependencyStepPerMarker(t *testing.T) {
	for _, c := range []struct {
		name    string
		tracked map[string]string
		want    []string
	}{
		{"go", map[string]string{"go.mod": "module x\n"}, []string{": go mod download"}},
		{"uv", map[string]string{"uv.lock": "x\n"}, []string{": uv sync --frozen"}},
		{"npm", map[string]string{"package-lock.json": "{}\n"}, []string{": npm ci"}},
		{"none", map[string]string{"README.md": "x\n", "a/b/go.mod": "module deep\n"}, nil},
		{"folders", map[string]string{"se/go.mod": "module se\n", "obs/uv.lock": "x\n", "pages/package-lock.json": "{}\n",
			"go.mod": "module top\n"}, []string{": go mod download", "/obs: uv sync --frozen", "/pages: npm ci", "/se: go mod download"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t, c.tracked)
			r, err := Setup(w.options())
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(w.runs, c.want) {
				t.Errorf("runs %q; want %q", w.runs, c.want)
			}
			if len(r.Steps) != 2+len(c.want) {
				t.Errorf("steps %q", r.Steps)
			}
		})
	}
}

// W-6: a failing step removes the worktree and its branch again, and the refusal carries the step's output; a
// missing program is a refusal that names RUNME.
func TestFailedStepLeavesNothing(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n"})
	w.fail["go mod download"] = sio.Result{Exit: 1, Stderr: "go: example.com/x@v1: no such module"}
	_, err := Setup(w.options())
	refused(t, err, "go mod download", "no such module")
	w.untouched(t)

	w = newWorld(t, map[string]string{"uv.lock": "x\n"})
	w.gone["uv"] = true
	_, err = Setup(w.options())
	refused(t, err, "uv", "RUNME")
	w.untouched(t)
}

// W-7: a folder or a branch that is there already is refused, and Setup changes nothing.
func TestExistingFolderOrBranchRefused(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n"})
	w.g.Occupy(w.dir())
	_, err := Setup(w.options())
	refused(t, err, w.dir())
	w.untouched(t)
	if len(w.runs) > 0 {
		t.Errorf("runs %v", w.runs)
	}

	w = newWorld(t, map[string]string{"go.mod": "module x\n"})
	if err := w.g.CheckoutNew("work/one"); err != nil {
		t.Fatal(err)
	}
	if err := w.g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	_, err = Setup(w.options())
	refused(t, err, "work/one")
	if _, _, _, ok := w.g.Worktree(w.dir()); ok || len(w.runs) > 0 {
		t.Errorf("a worktree or a run is left: %v", w.runs)
	}
}

// W-8: the worktree's folder is in the state folder, never in the repository; a folder in the repository is
// refused.
func TestFolderOutsideRepository(t *testing.T) {
	w := newWorld(t, map[string]string{"go.mod": "module x\n"})
	if got, want := Folder(w.state, "work/one"), filepath.Join(w.state, "worktrees", "work-one"); got != want {
		t.Errorf("Folder %q; want %q", got, want)
	}
	o := w.options()
	o.Dir = filepath.Join(w.repo, ".worktrees", "work-one")
	_, err := Setup(o)
	refused(t, err, "inside the repository")
	w.untouched(t)
}
