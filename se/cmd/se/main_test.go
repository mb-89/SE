package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"se/internal/state"
)

// Finding 4 of the wave 2 review (C13): se in a subfolder of a project, and a hook event from one, work on the
// repository's top folder.
func TestSubfolder(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real modules: set SE_REAL=1")
	}
	top := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", top).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	sub := filepath.Join(top, "ch6", "designs")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(top, "se.toml"), []byte("format = \"settings/1\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	for dir, want := range map[string]string{top: "SE", sub: "SE", other: "foreign"} {
		x := modules(other, nil).At(dir)
		if m := state.Mode(x.Files); m != want {
			t.Errorf("%s: %s", dir, m)
		}
		if want == "SE" {
			if p, err := x.Files.Rel(filepath.Join(top, "notes", "a.md")); err != nil || p != "notes/a.md" {
				t.Errorf("%s: %q %v", dir, p, err)
			}
		}
	}
}
