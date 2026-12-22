package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

var tiny = Size{"tiny", 60, 20}

// gap is a check go-git fails today (SP10 note, "Gaps"): the suite passes while the gap stays, and fails when
// go-git closes it, so the note can be corrected.
func gap(t *testing.T, v VC, failed bool, msg string, args ...any) {
	t.Helper()
	switch {
	case v.Name() == "go-git" && failed:
		t.Logf("gap: "+msg, args...)
	case v.Name() == "go-git":
		t.Errorf("go-git closed the gap %q: correct the note", msg)
	case failed:
		t.Errorf(msg, args...)
	}
}

func adapters(t *testing.T, repo string) []VC {
	t.Helper()
	k, err := OpenKept(repo)
	if err != nil {
		t.Fatal(err)
	}
	g, err := OpenGoGit(repo)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { k.Close() })
	return []VC{&Exec{Dir: repo}, k, g}
}

func setup(t *testing.T) (string, string) {
	if _, err := exec.LookPath("git"); err != nil { // se test cuts git off (C9)
		t.Skip("real git: set SE_REAL=1")
	}
	repo, remote, err := Setup(t.TempDir(), tiny)
	if err != nil {
		t.Fatal(err)
	}
	return repo, remote
}

// Each read gives the same answer on the three adapters.
func TestParity(t *testing.T) {
	repo, _ := setup(t)
	if err := Plant(repo, tiny); err != nil {
		t.Fatal(err)
	}
	vs := adapters(t, repo)
	reads := map[string]func(VC) (any, error){
		"Branch":   func(v VC) (any, error) { return v.Branch() },
		"Head":     func(v VC) (any, error) { return v.Head("feature") },
		"Log":      func(v VC) (any, error) { return v.Log("main") },
		"Show":     func(v VC) (any, error) { b, err := v.Show("main", itemPath(7)); return string(b), err },
		"Files":    func(v VC) (any, error) { return v.Files("feature") },
		"Changed":  func(v VC) (any, error) { return v.Changed() },
		"Branches": func(v VC) (any, error) { return v.Branches() },
	}
	for name, read := range reads {
		want, err := read(vs[0])
		if err != nil {
			t.Fatalf("%s exec: %v", name, err)
		}
		for _, v := range vs[1:] {
			got, err := read(v)
			if err != nil {
				t.Errorf("parity %s: %s: %v", name, v.Name(), err)
				continue
			}
			if !equal(want, got) {
				t.Errorf("parity %s: %s gives %v, exec %v", name, v.Name(), short(got), short(want))
			}
		}
	}
}

func equal(a, b any) bool {
	if sa, ok := a.([]string); ok {
		sb, _ := b.([]string)
		return slices.Equal(sa, sb)
	}
	return a == b
}

func short(x any) any {
	if s, ok := x.([]string); ok && len(s) > 4 {
		return append(s[:4:4], "...")
	}
	return x
}

// After a commit by another process, the kept process and go-git see the new head.
func TestFreshness(t *testing.T) {
	repo, _ := setup(t)
	vs := adapters(t, repo)
	for _, v := range vs[1:] {
		v.Head("HEAD")
	}
	os.WriteFile(filepath.Join(repo, itemPath(5)), []byte("fresh\n"), 0o644)
	id, err := (&Exec{Dir: repo}).Commit("fresh", []string{itemPath(5)})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vs[1:] {
		if got, _ := v.Head("HEAD"); got != id {
			t.Errorf("%s head stale: want %s, got %q", v.Name(), id, got)
		}
		if b, _ := v.Show("HEAD", itemPath(5)); string(b) != "fresh\n" {
			t.Errorf("%s show stale: %q", v.Name(), b)
		}
	}
}

// A push with a stale lease is refused as moved; the remote stays; a fresh lease is accepted.
func TestLease(t *testing.T) {
	for _, mk := range []func(string) VC{
		func(r string) VC { return &Exec{Dir: r} },
		func(r string) VC { g, _ := OpenGoGit(r); return g },
	} {
		repo, remote := setup(t)
		v := mk(repo)
		x := &Exec{Dir: repo}
		seen, _ := x.Head("origin/main")
		// another worker moves the remote first
		other := filepath.Join(t.TempDir(), "other")
		git(repo, nil, "clone", "-q", remote, other)
		os.WriteFile(filepath.Join(other, "o.md"), []byte("o\n"), 0o644)
		(&Exec{Dir: other}).Commit("other", []string{"o.md"})
		git(other, nil, "push", "-q", "origin", "main")
		moved, _ := (&Exec{Dir: remote}).Head("main")
		os.WriteFile(filepath.Join(repo, "mine.md"), []byte("m\n"), 0o644)
		if _, err := v.Commit("mine", []string{"mine.md"}); err != nil {
			t.Fatal(err)
		}
		err := v.PushWithLease("origin", "main", seen)
		if !errors.Is(err, ErrMoved) {
			t.Errorf("%s: stale lease: want moved, got %v", v.Name(), err)
		}
		if now, _ := (&Exec{Dir: remote}).Head("main"); now != moved {
			t.Errorf("%s: remote changed by a stale push", v.Name())
		}
		if err := v.Fetch("origin"); err != nil {
			t.Fatalf("%s fetch: %v", v.Name(), err)
		}
		git(repo, nil, "merge", "-q", "--no-edit", "origin/main")
		if err := v.PushWithLease("origin", "main", moved); err != nil {
			t.Errorf("%s: fetch, merge and a fresh lease: %v", v.Name(), err)
		}
		mine, _ := x.Head("main")
		if now, _ := (&Exec{Dir: remote}).Head("main"); now != mine {
			t.Errorf("%s: remote not at the pushed head", v.Name())
		}
	}
}

// Commit commits the named paths only; what else is staged stays staged (today's Real, C37).
func TestCommitOnly(t *testing.T) {
	for i := range 3 {
		repo, _ := setup(t)
		v := adapters(t, repo)[i]
		x := &Exec{Dir: repo}
		os.WriteFile(filepath.Join(repo, "staged.md"), []byte("s\n"), 0o644)
		git(repo, nil, "add", "staged.md")
		os.WriteFile(filepath.Join(repo, "named.md"), []byte("n\n"), 0o644)
		if _, err := v.Commit("named", []string{"named.md"}); err != nil {
			t.Fatalf("%s: %v", v.Name(), err)
		}
		files, _ := x.Files("HEAD")
		gap(t, v, slices.Contains(files, "staged.md"), "%s: commit took a staged path it was not given", v.Name())
	}
}

// A commit-msg hook that refuses stops the commit.
func TestHooks(t *testing.T) {
	for i := range 3 {
		repo, _ := setup(t)
		v := adapters(t, repo)[i]
		hook := filepath.Join(repo, ".git", "hooks", "commit-msg")
		os.WriteFile(hook, []byte("#!/bin/sh\necho refused >&2\nexit 1\n"), 0o755)
		os.WriteFile(filepath.Join(repo, "h.md"), []byte("h\n"), 0o644)
		_, err := v.Commit("h", []string{"h.md"})
		gap(t, v, err == nil, "%s: a refusing commit-msg hook did not stop the commit", v.Name())
	}
}

// A merge of a branch that is not a fast-forward makes a merge commit.
func TestMerge(t *testing.T) {
	for i := range 3 {
		repo, _ := setup(t)
		v := adapters(t, repo)[i]
		os.WriteFile(filepath.Join(repo, "m.md"), []byte("m\n"), 0o644)
		(&Exec{Dir: repo}).Commit("m", []string{"m.md"})
		err := v.Merge("feature")
		gap(t, v, err != nil, "%s: merge: %v", v.Name(), err)
	}
}

// A fast-forward moves the branch and the working tree.
func TestFastForward(t *testing.T) {
	for i := range 3 {
		repo, _ := setup(t)
		v := adapters(t, repo)[i]
		if err := v.FastForward("feature"); err != nil {
			t.Fatalf("%s: %v", v.Name(), err)
		}
		b, _ := os.ReadFile(filepath.Join(repo, itemPath(tiny.Files-1)))
		if want := itemBody(tiny.Files-1, 9001); string(b) != want {
			t.Errorf("%s: working tree not moved", v.Name())
		}
		if ch, _ := (&Exec{Dir: repo}).Changed(); len(ch) > 0 {
			t.Errorf("%s: working tree differs after fast-forward: %v", v.Name(), ch)
		}
	}
}
