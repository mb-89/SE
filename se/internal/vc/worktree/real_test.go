package worktree

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	sio "se/internal/io"
	"se/internal/io/git"
	"se/internal/io/programs"
	"se/tests/sandbox"
)

// D-2 (door, SE_REAL=1): the card's test. A bare sandbox in a temp folder, reset to the seed by SB1 and given a Go
// module; after Setup, go build and go test pass in the worktree at the first run. No network.
func TestRealSandboxWorktreePassesTheGate(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git and go: set SE_REAL=1")
	}
	d := t.TempDir()
	author := []string{"GIT_AUTHOR_NAME=SE Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=SE Test", "GIT_COMMITTER_EMAIL=test@example.invalid", "GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1"}
	run := func(in string, args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir, c.Env = in, append(os.Environ(), author...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	bare := filepath.Join(d, "sandbox.git")
	run(d, "init", "-q", "--bare", "-b", "main", bare)
	run(d, "clone", "-q", bare, "clone")
	clone := filepath.Join(d, "clone")
	o := sandbox.Real(clone, bare, author...)
	if _, err := sandbox.Reset(o); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	module := map[string]string{
		"go.mod":               "module sandbox\n\ngo 1.22\n",
		"greet.go":             "package sandbox\n\n// Greet gives the greeting.\nfunc Greet() string { return \"hello\" }\n",
		"greet_test.go":        "package sandbox\n\nimport \"testing\"\n\nfunc TestGreet(t *testing.T) {\n\tif Greet() != \"hello\" {\n\t\tt.Fatal(Greet())\n\t}\n}\n",
		".githooks/pre-commit": "#!/bin/sh\nexit 0\n",
	}
	var paths []string
	for p, s := range module {
		if err := o.Tree.Write(p, []byte(s), ""); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	g := o.Git.(*git.Real)
	t.Cleanup(func() { _ = g.Close() })
	if _, err := g.Commit("a Go module", nil, paths); err != nil {
		t.Fatal(err)
	}

	env := append(os.Environ(), "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local")
	prog := func(dir string, env []string) sio.Programs {
		return programs.Real{Dir: dir, Env: env}
	}
	dir := Folder(filepath.Join(d, "state"), "work/one")
	r, err := Setup(Options{Git: g, Identity: git.RealIdentity{Env: author}, Repo: clone, Dir: dir, Branch: "work/one",
		Base: "main", Env: env, Programs: prog})
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if r.Dir == "" || !filepath.IsAbs(r.Dir) || r.Dir != dir {
		t.Fatalf("ready in %q; want %q", r.Dir, dir) // never run go in another folder: it would run this test again
	}
	t.Logf("steps: %q", r.Steps)
	for _, args := range [][]string{{"build", "./..."}, {"test", "./..."}} {
		res, err := prog(r.Dir, r.Env).Run("go", args, "")
		if err != nil || res.Exit != 0 {
			t.Fatalf("go %v in the worktree: %v exit %d\n%s%s", args, err, res.Exit, res.Stdout, res.Stderr)
		}
	}
}
