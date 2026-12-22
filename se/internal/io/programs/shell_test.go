package programs

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The test command of a project runs through sh, on Windows too: there Git brings the shell, and with Git's own choice of
// the PATH only the folder of git.exe is on it.
func TestTheShellRunsOnEachSystem(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is not installed")
	}
	if runtime.GOOS == "windows" {
		top := filepath.Dir(filepath.Dir(git))
		if strings.EqualFold(filepath.Base(top), "mingw64") {
			top = filepath.Dir(top)
		}
		t.Setenv("PATH", filepath.Join(top, "cmd"))
		if _, err := exec.LookPath("sh"); err == nil {
			t.Fatal("sh is on the PATH: this test proves nothing")
		}
	}
	r, err := Real{}.Run("sh", []string{"-c", "unset SE_WORKSPACE\necho \"one two\" && exit 3"}, "")
	if err != nil || r.Exit != 3 || strings.TrimSpace(r.Stdout) != "one two" {
		t.Errorf("%+v %v", r, err)
	}
}
