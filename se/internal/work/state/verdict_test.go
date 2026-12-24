package state

import (
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/vc/trail"
)

// serves: F61.d
// The merge of a blessed step says who, on which issue and when. A commit with no name blesses nothing.
func TestBlessIn(t *testing.T) {
	at := time.Date(2026, 12, 22, 21, 8, 0, 0, time.UTC)
	c := sio.Commit{ID: "c1", Date: at.Add(time.Hour), Trailers: sio.Trailers{{Key: trail.TrailerIssue, Value: "o/r#7"}, {Key: trail.TrailerBlessed, Value: "kim 2026-12-22T21:08:00Z"}}}
	if b, ok := BlessIn(c); !ok || b.By != "kim" || b.Issue != "o/r#7" || !b.At.Equal(at) || b.Commit != "c1" {
		t.Errorf("%+v, %v", b, ok)
	}
	c.Trailers = sio.Trailers{{Key: trail.TrailerBlessed, Value: "k"}}
	if b, ok := BlessIn(c); !ok || b.By != "k" || !b.At.Equal(c.Date) {
		t.Errorf("a short name, with no time: %+v, %v", b, ok)
	}
	for _, ts := range []sio.Trailers{nil, {{Key: trail.TrailerBlessed, Value: " "}}, {{Key: trail.TrailerIssue, Value: "o/r#7"}}} {
		if b, ok := BlessIn(sio.Commit{Trailers: ts}); ok {
			t.Errorf("%v: %+v", ts, b)
		}
	}
}
