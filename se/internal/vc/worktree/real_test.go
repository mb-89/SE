package worktree

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/io/vcs"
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
	g := o.VCS.(*vcs.Real)
	t.Cleanup(func() { _ = g.Close() })
	if _, err := g.Commit("a Go module", nil, paths); err != nil {
		t.Fatal(err)
	}

	env := append(os.Environ(), "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local")
	prog := func(dir string, env []string) sio.Programs {
		return programs.Real{Dir: dir, Env: env}
	}
	dir := Folder(filepath.Join(d, "state"), "work/one")
	r, err := Setup(Options{VCS: g, Identity: vcs.RealIdentity{Env: author}, Repo: clone, Dir: dir, Branch: "work/one",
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

// proxy writes a Go module proxy in a folder with one module, example.com/dep v1.0.0, and gives its file URL. The
// door test installs from it, so no network is used.
func proxy(t *testing.T, d string) string {
	t.Helper()
	at := filepath.Join(d, "proxy", "example.com", "dep", "@v")
	if err := os.MkdirAll(at, 0o755); err != nil {
		t.Fatal(err)
	}
	mod := "module example.com/dep\n\ngo 1.22\n"
	var zb bytes.Buffer
	z := zip.NewWriter(&zb)
	for name, text := range map[string]string{"go.mod": mod, "dep.go": "package dep\n\n// N is one.\nconst N = 1\n"} {
		w, err := z.Create("example.com/dep@v1.0.0/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string][]byte{"list": []byte("v1.0.0\n"), "v1.0.0.info": []byte(`{"Version":"v1.0.0"}`),
		"v1.0.0.mod": []byte(mod), "v1.0.0.zip": zb.Bytes()} {
		if err := os.WriteFile(filepath.Join(at, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return "file:///" + strings.TrimPrefix(filepath.ToSlash(filepath.Join(d, "proxy")), "/") // C:/ has none
}

// D-4 (door, SE_REAL=1): the card's test on real Git and Go. A worktree from Setup gives no finding; each planted
// gap gives exactly one finding of its rule.
func TestRealPlantedGapsGiveOneFindingEach(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git and go: set SE_REAL=1")
	}
	d := t.TempDir()
	author := []string{"GIT_AUTHOR_NAME=SE Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=SE Test", "GIT_COMMITTER_EMAIL=test@example.invalid", "GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1"}
	repo := filepath.Join(d, "repo")
	sh := func(in string, args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir, c.Env = in, append(os.Environ(), author...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	sh(d, "init", "-q", "-b", "main", repo)
	module := map[string]string{
		"go.mod":               "module sandbox\n\ngo 1.22\n\nrequire example.com/dep v1.0.0\n",
		"use.go":               "package sandbox\n\nimport \"example.com/dep\"\n\n// N is the dependency's N.\nconst N = dep.N\n",
		".githooks/pre-commit": "#!/bin/sh\nexit 0\n",
	}
	for p, s := range module {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(repo, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sh(repo, "add", ".")
	sh(repo, "commit", "-q", "-m", "a Go module with one dependency")

	cache := filepath.Join(d, "modcache")
	env := append(os.Environ(), append(author, "GOFLAGS=-mod=mod -modcacherw", "GOTOOLCHAIN=local", "GOSUMDB=off",
		"GOPROXY="+proxy(t, d), "GOMODCACHE="+cache)...)
	prog := func(dir string, env []string) sio.Programs { return programs.Real{Dir: dir, Env: env} }
	g := &vcs.Real{Dir: repo, Env: author}
	t.Cleanup(func() { _ = g.Close() })
	dir := Folder(filepath.Join(d, "state"), "work/one")
	r, err := Setup(Options{VCS: g, Identity: vcs.RealIdentity{Env: author}, Repo: repo, Dir: dir, Branch: "work/one",
		Base: "main", Env: env, Programs: prog})
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	base := func() CheckOptions {
		return CheckOptions{VCS: g, Identity: vcs.RealIdentity{Env: author}, Dir: r.Dir, Branch: r.Branch,
			Env: slices.Clone(r.Env), Programs: prog}
	}
	expect := func(what string, o CheckOptions, want ...string) {
		t.Helper()
		fs, err := Check(o)
		if err != nil {
			t.Fatalf("%s: Check: %v", what, err)
		}
		var got []string
		for _, f := range fs {
			got = append(got, f.Rule+" "+f.Severity)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("%s: findings %q; want %q\n%+v", what, got, want, fs)
		}
	}
	expect("ready", base())

	o := base()
	o.Env = append(o.Env, "GOMODCACHE="+filepath.Join(d, "empty-cache"))
	expect("no dependencies", o, "worktree.deps critical")

	sh(r.Dir, "config", "--worktree", "core.hooksPath", filepath.Join(d, "other", ".githooks"))
	expect("another project's hooks", base(), "worktree.hooks critical")
	sh(r.Dir, "config", "--worktree", "core.hooksPath", filepath.Join(r.Dir, ".githooks"))

	o = base()
	o.Identity = vcs.RealIdentity{Env: []string{"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=user.useConfigOnly", "GIT_CONFIG_VALUE_0=true"}}
	expect("no identity", o, "worktree.identity critical")

	o = base()
	venv := filepath.Join(d, "other", ".venv")
	o.Env = append(o.Env, "VIRTUAL_ENV="+venv, "PATH="+filepath.Join(venv, "bin")+string(filepath.ListSeparator)+os.Getenv("PATH"))
	expect("an inherited virtual environment", o, "worktree.env info")
}
