package learn

import (
	"fmt"

	"se/internal/api"
	"se/internal/io/doorset"
	"se/internal/learn/notes"
)

// CommentsOn names the comments of reviews that wait on the files; "" for none, and where no hub knows them.
func CommentsOn(x doorset.IO, files []string) string {
	p, err := learnPort(x)
	if err != nil || len(files) == 0 {
		return ""
	}
	open, _ := notes.Listed{Local: notes.Local{Port: p}}.List()
	return api.CommentsWait(open, files...)
}

// OpenNotes gives the open notes of the project with their text, from this machine, for the preparation of a gate (F61.g).
// settle deletes them once each has its answer. A note that does not read is an error: "no notes" would be a guess.
func OpenNotes(x doorset.IO) (open []notes.Open, settle func() error, err error) {
	p, err := learnPort(x)
	if err != nil {
		return nil, nil, err
	}
	open, unread, err := notes.Read(p)
	if err == nil && len(unread) > 0 {
		err = fmt.Errorf("%d notes do not read", len(unread))
	}
	return open, func() error { return notes.Taken(p, open) }, err
}
