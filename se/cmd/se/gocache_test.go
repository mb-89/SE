package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"se/internal/io/files"
	"se/internal/io/vcs"
)

// The files port reads Go's build cache also where the environment puts it outside the home folder: without the types there the choice of
// tests goes by files. It writes nothing there, and reads no folder beside it.
func TestTheFilesPortReadsTheCacheOfGo(t *testing.T) {
	top := t.TempDir()
	far, err := os.MkdirTemp(filepath.Dir(filepath.Dir(top)), "cache") // not in the repository
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(far) })
	t.Setenv("TMPDIR", filepath.Join(top, "tmp")) // else all of it is the temp folder
	t.Setenv("TMP", filepath.Join(top, "tmp"))
	for _, d := range []string{"cache", "other"} {
		if err := os.MkdirAll(filepath.Join(far, d), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(far, d, "x"), []byte("types"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"HOME": filepath.Join(top, "home"), "USERPROFILE": filepath.Join(top, "home"), "GOCACHE": filepath.Join(far, "cache")}
	fs := modules(top, env, new([]*vcs.Real), nil, nil, time.Time{}).Files
	if b, err := fs.Read(filepath.ToSlash(filepath.Join(far, "cache", "x"))); err != nil || string(b) != "types" {
		t.Errorf("the cache: %q %v", b, err)
	}
	if _, err := fs.Read(filepath.ToSlash(filepath.Join(far, "other", "x"))); err == nil {
		t.Error("a folder beside the cache is read too")
	}
	for _, by := range []string{"checks", files.Installer} {
		if err := fs.Write(filepath.ToSlash(filepath.Join(far, "cache", "x")), []byte("y"), by); err == nil {
			t.Errorf("a write into the cache by %s passes", by)
		}
	}
	t.Chdir(filepath.Dir(top))
	link := "/proc/self/cwd" // a link to the folder above that Linux keeps itself: a test makes none (test.link)
	if to, err := os.Readlink(link); err != nil || to == "" {
		link = top // the system keeps none here
	}
	for _, d := range []string{filepath.Dir(top), top, "cache", link} {
		if got := goCache(map[string]string{"GOCACHE": d}, top); got != nil {
			t.Errorf("GOCACHE=%s: %q; a folder above the repository is no cache", d, got)
		}
	}
	env["GOCACHE"] = filepath.Join(top, "build") // in the repository a file stays one of the repository
	if rel, err := modules(top, env, new([]*vcs.Real), nil, nil, time.Time{}).Files.Rel(filepath.ToSlash(filepath.Join(top, "build", "a.go"))); err != nil || rel != "build/a.go" {
		t.Errorf("a cache in the repository: %q %v", rel, err)
	}
}
