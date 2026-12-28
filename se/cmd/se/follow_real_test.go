package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/testkit/real"
)

// SE_REAL=1: se next agrees with the tree at once, and work/state soon, whatever changes: an owned file of any kind, a
// file that goes, a linked worktree, a folder that becomes a project, a repository that is cloned again, and a daemon
// that a hook of git started.
func TestRealNextFollowsTheTree(t *testing.T) {
	r := newFaultRig(t)
	root := t.TempDir()
	at := func(name string) { r.proj = filepath.Join(root, name) }
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...)
		c.Dir, c.Env = r.proj, r.env
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(p, text string) {
		t.Helper()
		f := filepath.Join(r.proj, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	project := func() {
		write("se.yaml", "{}\n")
		write("process/p.cue", "package model\n\n#K: #StepDef & {\n\t#params: close({owned: string})\n\twith: #params\n"+
			"\ttags: {kickoff: true}\n\towns: [with.owned]\n}\n\nuses: {\n\t\"1.0\": #K & {with: owned: \"docs/goals.md\"}\n"+
			"\t\"2.0\": #K & {with: owned: \"src/\"}\n}\n")
	}
	next := func(what, want string) {
		t.Helper()
		if got := r.run("next"); !strings.Contains(got, want) {
			t.Errorf("%s: se next says %q; want %q", what, got, want)
		}
	}
	state := func(what, want string) { // se status reads work/state and derives nothing
		t.Helper()
		r.until(what, 10*time.Second, func() bool { return strings.HasPrefix(r.run("status"), want) })
	}
	done := "done: every step is green"

	at("demo")
	if err := os.MkdirAll(r.proj, 0o700); err != nil {
		t.Fatal(err)
	}
	git("init", "-q", "-b", "main")
	next("a folder with no se.yaml", "foreign: demo")
	project()
	next("the folder is a project now, with no commit", "next: 1.0: out of date (no checkpoint yet)")
	write("docs/goals.md", "g\n")
	git("add", "se.yaml", "process", "docs") // not .se/, where the hub writes at any time
	git("commit", "-q", "-m", "1", "-m", "SE-Step: 1.0")
	write("src/x.go", "package x\n")
	git("add", "src")
	git("commit", "-q", "-m", "2", "-m", "SE-Step: 2.0")
	next("both checkpoints", done)

	write("src/x.go", "package y\n")
	state("work/state after an edit of a file that is no Markdown", "step 2.0")
	next("the edit", "next: 2.0: out of date (changed: src/x.go)")
	git("checkout", "-q", "src")
	next("the edit is undone", done)
	if err := os.Remove(filepath.Join(r.proj, "docs", "goals.md")); err != nil {
		t.Fatal(err)
	}
	state("work/state after a file is gone", "step 1.0")
	next("a file is gone", "next: 1.0: out of date (changed: docs/goals.md)")
	git("checkout", "-q", "docs")

	git("worktree", "add", "-q", "-b", "wt", "../wt")
	at("wt")
	next("a linked worktree", done)
	write("docs/goals.md", "h\n")
	state("work/state after an edit in a linked worktree", "step 1.0")
	git("commit", "-q", "-a", "-m", "only here")

	at("")
	git("clone", "-q", "demo", "again")
	at("again")
	next("a clone", done)
	// Windows deletes no folder in which a program runs: the hub's reads by git end, and the folder is the person's again.
	r.until("the folder of the clone can be deleted", 10*time.Second, func() bool { return os.RemoveAll(r.proj) == nil })
	at("")
	git("clone", "-q", "demo", "again")
	at("again")
	next("the same folder cloned again", done)
	write("docs/goals.md", "h\n")
	state("work/state after an edit in the new clone", "step 1.0")

	real.StopHub(r.pid()) // the next daemon gets the variables that git gives a hook
	at("wt")
	env := r.env
	r.env = append(r.env[:len(r.env):len(r.env)], "GIT_DIR="+filepath.Join(root, "demo", ".git", "worktrees", "wt"),
		"GIT_INDEX_FILE="+filepath.Join(root, "demo", ".git", "worktrees", "wt", "index"))
	r.run("next")
	r.env = env
	at("demo")
	next("a daemon that a hook in a worktree started", done)
}
