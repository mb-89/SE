package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	sio "se/internal/io"
	"se/internal/io/vcs"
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
	if err := os.WriteFile(filepath.Join(top, "se.yaml"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	other, marked := t.TempDir(), t.TempDir() // marked: se.yaml in no repository is foreign (C13 error 1)
	if err := os.WriteFile(filepath.Join(marked, "se.yaml"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]string{top: "SE", sub: "SE", other: "foreign", marked: "foreign"} {
		var opened []*vcs.Real
		x := modules(other, nil, &opened, func(string) sio.Hub { return nil }, nil).At(dir)
		defer closeAll(opened)
		if m := state.Mode(x); m != want {
			t.Errorf("%s: %s", dir, m)
		}
		if want == "SE" {
			if p, err := x.Files.Rel(filepath.Join(top, "notes", "a.md")); err != nil || p != "notes/a.md" {
				t.Errorf("%s: %q %v", dir, p, err)
			}
		}
	}
}

func closeAll(gs []*vcs.Real) {
	for _, g := range gs {
		_ = g.Close()
	}
}
