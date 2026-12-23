package osdoor_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/hub"
	"se/internal/io/vcs"
)

// HUB1.3 (Windows; SE_REAL=1): Windows gives one folder under many names: a short one, and each letter large or small. A session
// in any of them has the hub's place of the same project, or two sessions of one project would not see each other.
//
// serves: Q17
func TestRealOneProjectForEachSpelling(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	top := filepath.Join(t.TempDir(), "a long folder name", "Project")
	if err := os.MkdirAll(filepath.Join(top, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if b, err := exec.Command("git", "init", "-q", top).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, b)
	}
	of := func(dir string) string {
		r := vcs.At(dir)
		t.Cleanup(func() { _ = r.Close() })
		return hub.Workspace(r.Dir)
	}
	want := of(top)
	for what, dir := range map[string]string{"small letters": strings.ToLower(top), "large letters": strings.ToUpper(top), "a short name": shortName(t, top),
		"slashes": filepath.ToSlash(top), "a folder in it": filepath.Join(strings.ToUpper(top), "SUB")} {
		if got := of(dir); got != want {
			t.Errorf("%s: %s is the project %s; want %s", what, dir, got, want)
		}
	}
}
