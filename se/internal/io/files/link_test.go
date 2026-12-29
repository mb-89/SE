package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The real code follows a link of the disk. /proc/self/cwd is one that Linux keeps itself, so the test makes none
// (test.link).
func TestRealPathFollowsALink(t *testing.T) {
	if _, err := os.Readlink("/proc/self/cwd"); err != nil {
		t.Skip("no link that the system keeps itself here")
	}
	wd, err := os.Getwd()
	if err == nil {
		wd, err = filepath.EvalSymlinks(wd)
	}
	if err != nil {
		t.Fatal(err)
	}
	if got, want := realPath("/proc/self/cwd/new.txt"), filepath.ToSlash(wd)+"/new.txt"; got != want {
		t.Errorf("realPath = %s; want %s", got, want)
	}
	// a glance sees that link too, below it as well, and that a folder is none
	g := newGlance(isLink, realPath)
	for _, p := range []string{"/proc/self/cwd", "/proc/self/cwd/new.txt"} {
		if got, want := filepath.ToSlash(g.real(p)), realPath(p); got != want || got == p {
			t.Errorf("the glance at %s: %s; want %s", p, got, want)
		}
	}
	if !isLink("/proc/self/cwd") || isLink(wd) {
		t.Error("a link, or a folder, is taken for the other")
	}
}

// The ways of a link: relative to its folder, to a target that is not there yet, a link to a link, and a loop, which ends.
func TestTheWaysOfALink(t *testing.T) {
	top := filepath.ToSlash(realPath(t.TempDir()))
	links := map[string]string{"near": "a/b", "new": top + "/far/new", "chain": "new", "loop": "loop2", "loop2": "loop"}
	readlink := func(p string) (string, error) {
		name, below := strings.CutPrefix(filepath.ToSlash(p), top+"/")
		if to, ok := links[name]; ok && below {
			return filepath.FromSlash(to), nil
		}
		return "", os.ErrInvalid
	}
	eval := func(p string) (string, error) { // of all that is there, only the folder top
		if filepath.ToSlash(p) == top {
			return p, nil
		}
		return "", os.ErrNotExist
	}
	for p, want := range map[string]string{"near": "a/b", "near/x/y": "a/b/x/y", "new": "far/new", "chain/z": "far/new/z", "plain/x": "plain/x"} {
		if got := follow(top+"/"+p, eval, readlink); got != top+"/"+want {
			t.Errorf("%s leads to %s; want %s", p, got, top+"/"+want)
		}
	}
	if got := follow(top+"/loop/x", eval, readlink); got != top+"/loop/x" && got != top+"/loop2/x" {
		t.Errorf("a loop leads to %s", got)
	}
}
