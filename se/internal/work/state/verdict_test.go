package state

import (
	"strings"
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

// Each form in which people write the line of a fix is one.
func TestEachFormOfAFixIsRead(t *testing.T) {
	const text = "Verdict: passed with fixes, by the reviewer\n\nFix: a\n- Fix: b\n1. Fix: c\n2) **Fix:** d\n- [x] Fix: e\n* [ ] Fix: f\n| Fix: g | |\n- Fix 1: h\n> Fix 2: i\n  which goes on\n" +
		"- another remark\nA Fix: in a sentence is none.\nFixed: neither\n"
	v, ok := proposal(text)
	if got := strings.Join(v.Fixes, ";"); !ok || got != "a;b;c;d;e;f;g;h;i which goes on" {
		t.Errorf("%q", got)
	}
}
