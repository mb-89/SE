package programs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The daemon runs a session's programs from the PATH of the session, and not from its own: a program that came with a
// tool after the daemon started is there for the edits.
func TestAProgramComesFromTheGivenPath(t *testing.T) {
	b, err := os.ReadFile(os.Args[0]) // this test program under another name: a program runs on each system, a shell script does not
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, Real{}.File("claude")), b, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(takerEnv, "stdout")
	t.Setenv(asEnv, "path")
	t.Setenv("PATH", "/nowhere")
	path := "relative" + string(os.PathListSeparator) + dir
	if a, err := (Real{}).On(path).Run("claude", nil, ""); err != nil || strings.TrimSpace(a.Stdout) != path {
		t.Errorf("a program of the given PATH: %+v, %v; want it, with that PATH", a, err)
	}
	t.Setenv("PATH", dir)
	if a, err := (Real{}).On("/nowhere").Run("claude", nil, ""); err == nil {
		t.Errorf("a program of the process's PATH only: %+v; want it missing", a)
	}
}
