package learn

import (
	"testing"
)

// F57.h: which files are the report of a retro, with its report on the notes.
func TestIsFile(t *testing.T) {
	for p, want := range map[string]bool{"docs/retros/x.md": true, "docs/retros/retro-1.md": true, "ch7/i2/night1/retro.md": true, "a\\Retro-12.MD": true,
		"retro.md": true, ".se/retros/retro-2.md": false, ".se/retros/retro-2/manifest.md": false, "docs/retro/notes-3.md": true, ".se/retros/notes-3.md": false,
		"docs/retro-notes.md": false, "se/internal/learn/retro.go": false, "retro-a.md": false} {
		if got := IsFile(p); got != want {
			t.Errorf("%s: %v, want %v", p, got, want)
		}
	}
}
