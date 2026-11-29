package start_test

import (
	"path/filepath"
	"strings"
	"testing"

	"se/components/start"
)

// The update at the session's start (docs/start.md "Start and refresh"): the update every
// session's start runs before its agent gets control, on the update's git simulation and fakes.

func TestTheStartRunsTheUpdateAcrossAMajorAndHandsTheGuideOverInAFile(t *testing.T) {
	r := updating(t)
	lines, moved := start.StartUpdate(ctx, r.world(), r.request())
	if !moved || version(t, r.se) != "3.0.0" {
		t.Fatal(moved, lines)
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "Update at start: ") || strings.Contains(line, "SE update of ") {
			t.Fatalf("%q in %q", line, lines)
		}
	}
	lineWith(t, lines, "Update at start: Checkout: main at "+r.git.repos[r.project].head[:7]+", current with origin/main")
	lineWith(t, lines, "Update at start: lib: pin ^1 -> ^2.0.0 (se.toml; commit it)")
	file := filepath.Join(r.project, filepath.FromSlash(start.StartUpdateFile))
	equal(t, lines[len(lines)-1], "Update at start: Upgrade guide: follow 3 sections in this order, every step "+
		"and then its check, and commit after each: they are in "+filepath.ToSlash(file))
	if text := readFile(t, file); !strings.Contains(text, "## SE 3\n\nStep three.") || !strings.Contains(text, "Lib step.") {
		t.Fatal(text)
	}
	again, moved := start.StartUpdate(ctx, r.world(), r.request())
	if moved {
		t.Fatal(again)
	}
	equal(t, again[len(again)-2:], []string{"Update at start: SE: 3.0.0, current",
		"Update at start: Upgrade guide: no section lies between the versions; the update is done"})
}
