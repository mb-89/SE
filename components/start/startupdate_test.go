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
	// The start runs the session's update: SE moves, the pins stay for the issue that owns them.
	r := updating(t)
	before := worktree(t, r.project)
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
	lineWith(t, lines, "Update at start: project pins lib ^1, newest 2.0.0: the pin stays")
	equal(t, worktree(t, r.project), before)
	file := filepath.Join(r.project, filepath.FromSlash(start.StartUpdateFile))
	equal(t, lines[len(lines)-1], "Update at start: Upgrade guide: follow 2 sections in this order, every step "+
		"and then its check, and commit after each: they are in "+filepath.ToSlash(file))
	if text := readFile(t, file); !strings.Contains(text, "## SE 3\n\nStep three.") || strings.Contains(text, "Lib step.") {
		t.Fatal(text)
	}
	again, moved := start.StartUpdate(ctx, r.world(), r.request())
	if moved {
		t.Fatal(again)
	}
	equal(t, again[len(again)-1], "Update at start: Upgrade guide: no section lies between the versions; the update is done")
	lineWith(t, again, "Update at start: SE: 3.0.0, current")
}

func TestASnapshotsSEMajorsBehindMovesToTheNewestReleaseAtStartAndNamesTheVersionItMovedFrom(t *testing.T) {
	// A cloud container restored from a cached snapshot (docs/install.md "Cloud sessions") holds
	// the clone the setup script made of main back then: on main, majors behind the newest release,
	// its origin/main as old as itself. The start alone moves it, no agent step, and its line names
	// the version the session came up on.
	r := updating(t)
	se := r.git.repos[r.se]
	old := r.upstream.tags["v1.0.0"]
	se.tracked["origin/main"] = old
	for tag := range se.tags {
		if tag != "v1.0.0" {
			delete(se.tags, tag)
		}
	}
	lines, moved := start.StartUpdate(ctx, r.world(), r.request())
	if !moved || version(t, r.se) != "3.0.0" {
		t.Fatal(moved, lines)
	}
	lineWith(t, lines, "Update at start: SE: 1.0.0 ("+old[:7]+") -> 3.0.0")
	equal(t, [2]string{se.branch, se.head}, [2]string{"main", r.upstream.tags["v3.0.0"]}) // fast-forwarded on main
}
