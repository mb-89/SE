package sandbox

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// R1 (door, SE_REAL=1): the card's test with real git, on a bare sandbox in a temp folder. No network.
func TestRealResetAfterAPlantedChange(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: set SE_REAL=1")
	}
	dir := t.TempDir()
	env := []string{"GIT_AUTHOR_NAME=SE Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=SE Test", "GIT_COMMITTER_EMAIL=test@example.invalid", "GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1"}
	run := func(in string, args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir, c.Env = in, append(os.Environ(), env...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	bare := filepath.Join(dir, "sandbox.git")
	run(dir, "init", "-q", "--bare", "-b", "main", bare)
	run(dir, "clone", "-q", bare, "one")
	run(dir, "clone", "-q", bare, "two")
	one := filepath.Join(dir, "one")

	reset := func() Result {
		t.Helper()
		o := Real(one, bare, env...)
		defer o.Close()
		r, err := Reset(o)
		if err != nil {
			t.Fatalf("Reset: %v", err)
		}
		return r
	}
	if r := reset(); !r.Changed {
		t.Fatalf("the first reset gave %+v; want the seed committed", r)
	}

	two := filepath.Join(dir, "two")
	run(two, "pull", "-q", "origin", "main")
	if err := os.WriteFile(filepath.Join(two, "README.md"), []byte("planted\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(two, "extra.txt"), []byte("planted\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(two, "docs", "F1.md")); err != nil {
		t.Fatal(err)
	}
	run(two, "add", "-A")
	run(two, "commit", "-q", "-m", "a planted change")
	run(two, "push", "-q", "origin", "main")

	if r := reset(); !r.Changed {
		t.Fatalf("the reset after the plant gave %+v; want a change", r)
	}
	if r := reset(); r.Changed {
		t.Errorf("a reset at the seed gave %+v; want no change", r)
	}

	run(dir, "clone", "-q", bare, "check")
	check := filepath.Join(dir, "check")
	var got []string
	err := filepath.WalkDir(check, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(check, p)
		got = append(got, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	seed := Seed()
	if len(got) != len(seed) {
		t.Errorf("a fresh clone holds %v; want the seed %v", got, keys(seed))
	}
	for p, want := range seed {
		b, err := os.ReadFile(filepath.Join(check, filepath.FromSlash(p)))
		if err != nil || !bytes.Equal(b, want) {
			t.Errorf("%s in a fresh clone: %q, %v; want the seed's bytes", p, b, err)
		}
	}
}
