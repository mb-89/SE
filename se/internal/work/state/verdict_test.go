package state

import (
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/vc"
)

// serves: F61.d
// The merge of a blessed step says who, on which issue and when. A commit with no name blesses nothing.
func TestBlessIn(t *testing.T) {
	at := time.Date(2026, 12, 22, 21, 8, 0, 0, time.UTC)
	c := sio.Commit{ID: "c1", Date: at.Add(time.Hour), Trailers: sio.Trailers{{Key: vc.TrailerIssue, Value: "o/r#7"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-22T21:08:00Z"}}}
	if b, ok := BlessIn(c); !ok || b.By != "kim" || b.Issue != "o/r#7" || !b.At.Equal(at) || b.Commit != "c1" {
		t.Errorf("%+v, %v", b, ok)
	}
	c.Trailers = sio.Trailers{{Key: vc.TrailerBlessed, Value: "k"}}
	if b, ok := BlessIn(c); !ok || b.By != "k" || !b.At.Equal(c.Date) {
		t.Errorf("a short name, with no time: %+v, %v", b, ok)
	}
	for _, ts := range []sio.Trailers{nil, {{Key: vc.TrailerBlessed, Value: " "}}, {{Key: vc.TrailerIssue, Value: "o/r#7"}}} {
		if b, ok := BlessIn(sio.Commit{Trailers: ts}); ok {
			t.Errorf("%v: %+v", ts, b)
		}
	}
}

// The answer of the author stands behind the sentence of the reviewer. What the reviewer cites or says in the middle of it answers nothing.
func TestTheWordsOfTheReviewerAnswerNoFix(t *testing.T) {
	for fix, open := range map[string]bool{
		"strike the row that says Done: a.md:1": true, "the log has \"All is well. Done: a.md:1\", and a.md lacks it": true, "take `x. Not done: later` out": true,
		"the words “It works. Done: yes” prove nothing": true, "name the unit": true, "name the unit. Done:": true, "a row Not done: with no reason": true,
		"name the unit. Done: a.md:1": false, "name the unit. Not done: it is a quotation": false, "strike the row \"Done: x\". Done: `a.md:1`": false,
		"name **the unit.** Done: a.md:1": false, "is it `s` or `ms`? Done: a.md:1": false, "strike the row that says Done: a.md:1. Not done: it is true": false,
	} {
		v := Said{Word: WithFixes, Fixes: []string{fix}}
		if got := len(v.Unanswered()) == 1; got != open {
			t.Errorf("Fix: %s: open %v; want %v", fix, got, open)
		}
	}
}
