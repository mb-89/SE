package part

import (
	"testing"

	sio "se/internal/io"
	"se/internal/io/clock"
)

// F7.e, Q21: the feed and the hooks ask for the notes of a project at the same moment, and share one reader: a second one asks Git
// for all of it again.
func TestTheNotesOfAProjectHaveOneReader(t *testing.T) {
	readers := 0
	c := Commands{ReleaseDue: func() func(sio.IO) (bool, error) {
		readers++
		return func(sio.IO) (bool, error) { return false, nil }
	}}
	notes := c.bandNotes(nil, nil, clock.Real{}, func() int { return 7 })
	for _, top := range []string{"/w/a", "/w/b", "/w/a", "/w/a"} {
		if notes(top) == nil {
			t.Fatal("no notes")
		}
	}
	if readers != 2 {
		t.Errorf("%d readers for two projects", readers)
	}
}
