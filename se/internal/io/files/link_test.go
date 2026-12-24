package files

import (
	"os"
	"path/filepath"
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
}
