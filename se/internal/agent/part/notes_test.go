package part

import (
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/settings"
)

// Q21: the notes are read once in notesEvery, however often the band asks, and each ask gets what the last read gave. The modules of
// the workspace are made once.
func TestTheNotesAreReadOnceInAWhile(t *testing.T) {
	tree := files.NewFake(files.Rules{})
	_ = tree.Seed(settings.ProjectFile, []byte("project: {name: p}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	reads, opens := 0, 0
	c := Commands{ReleaseDue: func() func(sio.IO) (bool, error) {
		return func(sio.IO) (bool, error) { reads++; return reads == 1, nil }
	}}
	now := clock.NewFake(time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC))
	notes := c.notesOf(now, func() int { return 7 }, func(sio.IO) string { return "2026-12-09" }, func() (sio.IO, bool) {
		opens++
		return sio.IO{Files: tree, VCS: g, Clock: now, Home: "/h", Install: "/h/.se"}, true
	})
	for i, want := range []struct {
		wait  time.Duration
		reads int
		due   bool
	}{{0, 1, true}, {0, 1, true}, {notesEvery - 1, 1, true}, {1, 2, false}, {0, 2, false}} {
		now.Advance(want.wait)
		if n := notes(); n.ReleaseDue != want.due || n.Door != 7 || n.Date != "2026-12-09" || reads != want.reads || opens != 1 {
			t.Errorf("ask %d: %+v, %d reads, %d opens; want %+v", i, n, reads, opens, want)
		}
	}
}

// F7.e, Q21: the feed and the hooks ask for the notes of a project at the same moment, and share one reader: a second one asks Git
// for all of it again.
func TestTheNotesOfAProjectHaveOneReader(t *testing.T) {
	readers := 0
	c := Commands{ReleaseDue: func() func(sio.IO) (bool, error) {
		readers++
		return func(sio.IO) (bool, error) { return false, nil }
	}}
	notes := c.bandNotes(nil, nil, clock.Real{}, func() int { return 7 }, func(sio.IO) string { return "2026-12-09" }, nil)
	for _, top := range []string{"/w/a", "/w/b", "/w/a", "/w/a"} {
		if notes(top) == nil {
			t.Fatal("no notes")
		}
	}
	if readers != 2 {
		t.Errorf("%d readers for two projects", readers)
	}
}
