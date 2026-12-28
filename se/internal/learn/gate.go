package learn

import (
	"maps"
	"slices"

	sio "se/internal/io"
	"se/internal/learn/notes"
)

// OpenNotes gives the open notes of the project with their text, from this machine, for the preparation of a gate (F61.g).
// settle deletes those of them that have their answer. unread names each note that does not read; it stays open.
func OpenNotes(x sio.IO) (open []notes.Open, unread []string, settle func([]notes.Open) error, err error) {
	p, err := learnPort(x)
	if err != nil {
		return nil, nil, nil, err
	}
	open, bad, err := notes.Read(p)
	return open, slices.Sorted(maps.Keys(bad)), func(done []notes.Open) error { return notes.Taken(p, done) }, err
}
