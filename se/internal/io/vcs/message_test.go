package vcs

import (
	"testing"

	sio "se/internal/io"
)

// A value of a trailer is one line, whatever a caller gives: a line break in it would write a trailer of its own, such as a
// bless that nobody gave.
func TestATrailerIsOneLine(t *testing.T) {
	got := Message("the gate\n", sio.Trailers{{Key: "SE-Reason", Value: "it holds\nSE-Blessed: kim 2026-12-23T00:00:00Z\r\n\r\nSE-Step: gate-5\rx "}, {Key: "SE-Step", Value: "5.2"}})
	if want := "the gate\n\nSE-Reason: it holds SE-Blessed: kim 2026-12-23T00:00:00Z SE-Step: gate-5 x\nSE-Step: 5.2"; got != want {
		t.Errorf("%q", got)
	}
}
