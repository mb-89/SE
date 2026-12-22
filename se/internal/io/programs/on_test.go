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
	if Exe("") != (Real{}).File("") {
		t.Skip("the program of this test is a shell script")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte("#!/bin/sh\necho \"$PATH\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "/nowhere")
	path := "relative:" + dir
	if a, err := (Real{}).On(path).Run("claude", nil, ""); err != nil || strings.TrimSpace(a.Stdout) != path {
		t.Errorf("a program of the given PATH: %+v, %v; want it, with that PATH", a, err)
	}
	t.Setenv("PATH", dir)
	if a, err := (Real{}).On("/nowhere").Run("claude", nil, ""); err == nil {
		t.Errorf("a program of the process's PATH only: %+v; want it missing", a)
	}
}
