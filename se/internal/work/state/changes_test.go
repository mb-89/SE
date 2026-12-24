package state

import (
	"errors"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
)

// unread are files of which one place does not read.
type unread struct {
	sio.Files
	at string
}

var errUnread = errors.New("the disk does not answer")

func (s unread) Read(p string) ([]byte, error) {
	if p == s.at {
		return nil, errUnread
	}
	return s.Files.Read(p)
}

func (s unread) List(p string) ([]string, error) {
	if p == s.at {
		return nil, errUnread
	}
	return s.Files.List(p)
}

// F37.b: a change request that cannot be read is told, and the others stay. A project with no request has none.
func TestAChangeRequestThatDoesNotReadIsTold(t *testing.T) {
	f := files.NewFake(files.Rules{})
	if rs, err := OpenRequests(f); err != nil || len(rs) != 0 {
		t.Fatalf("no folder: %v %v", rs, err)
	}
	for _, id := range []string{"CR-1", "CR-2"} {
		c := Request{ID: id, Enters: "need", State: "open", Idea: "an idea"}
		_ = f.Seed(c.Path(), c.Text())
	}
	if rs, err := OpenRequests(unread{f, RequestPath("CR-1")}); !errors.Is(err, errUnread) || len(rs) != 1 || rs[0].ID != "CR-2" {
		t.Errorf("one file: %v %v", rs, err)
	}
	if rs, err := OpenRequests(unread{f, ChangesDir}); !errors.Is(err, errUnread) || len(rs) != 0 {
		t.Errorf("the folder: %v %v", rs, err)
	}
}
