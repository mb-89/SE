package files

import (
	"os"
	"path/filepath"
	"testing"
)

// The real code follows a link of the disk. /proc/self/cwd is one that Linux keeps itself, so the test makes none
// (tst-006).
func TestRealPathFollowsALink(t *testing.T) {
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
