package app

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/vcport"
)

// noWrite is a project whose disk takes no handover.
type noWrite struct{ sio.Files }

func (noWrite) Write(string, []byte, string) error { return errors.New("the disk is full") }
func (noWrite) Update(string, string, func([]byte) ([]byte, error)) error {
	return errors.New("the disk is full")
}

// seNote is a handover as SE writes it: with the mark of its text. One without it is by hand, and SE keeps that.
func seNote(body string) []byte {
	sum := sha256.Sum256([]byte(body))
	return []byte("---\nformat: handover/1\nsum: " + hex.EncodeToString(sum[:4]) + "\n---\n\n" + body + "\n")
}

// The daemon answers the events that a hook of the harness brings: the start after a clear has the handover that the end
// before it wrote. A start whose end met no daemon gets one all the same. An event before the context goes gives the
// agent no text, for the harness takes none; a failure goes to the person.
func TestDeskKeepsTheHandover(t *testing.T) {
	const note = ".se/handover.md"
	start := func(source string) sio.Event {
		return sio.Event{Kind: "session-start", Dialect: "claude", Chat: "c2", Raw: []byte(`{"source":"` + source + `"}`)}
	}
	end := sio.Event{Kind: "session-end", Dialect: "claude", Chat: "c1", Args: "clear"}
	x, tree := world(t, true)
	var d Desk
	if a := d.Answer(x, end); a != (sio.Answer{Event: "session-end"}) || !strings.Contains(read(tree, note), "handover/1") {
		t.Errorf("a clear: %+v, note %q; want the note and no text", a, read(tree, note))
	}
	_ = tree.Seed(note, []byte("---\nformat: handover/1\n---\n\nthe note of the end\n"))
	if a := d.Answer(x, start("clear")); !strings.Contains(a.Context, "the note of the end") {
		t.Errorf("the start after it: %+v; want the note that is there", a)
	}
	for _, source := range []string{"clear", "compact"} { // no daemon met the end of these
		_ = tree.Seed(note, seNote("an old note"))
		if a := d.Answer(x, start(source)); strings.Contains(a.Context, "an old note") || strings.Contains(read(tree, note), "an old note") {
			t.Errorf("a %s with no end: %+v; want a new note", source, a)
		}
	}
	_ = tree.Seed(note, seNote("an old note"))
	d.Answer(x, start("startup"))
	if !strings.Contains(read(tree, note), "an old note") {
		t.Error("a new session wrote a handover")
	}
	x.Files = noWrite{x.Files}
	if a := d.Answer(x, sio.Event{Kind: "pre-compact", Dialect: "claude", Chat: "c1"}); a.Context != "" || !strings.Contains(a.Notice, "the disk is full") {
		t.Errorf("a disk that takes no note: %+v; want a notice for the person", a)
	}
}

// hangs is a git whose first read of the newest commit does not end before end is closed.
type hangs struct {
	vcport.VersionControl
	first      *atomic.Bool
	began, end chan bool
}

func (h hangs) Head(ref string) (sio.Commit, error) {
	if h.first.CompareAndSwap(false, true) {
		close(h.began)
		<-h.end
	}
	return h.VersionControl.Head(ref)
}

// A program that never ends costs the hook that started it: the start after a compaction that hangs waits no longer than
// that hook, and writes the handover itself.
func TestDeskGoesOnPastAnEventThatHangs(t *testing.T) {
	const note = ".se/handover.md"
	x, tree := world(t, true)
	_ = tree.Seed(note, seNote("an old note"))
	h := hangs{x.VCS, new(atomic.Bool), make(chan bool), make(chan bool)}
	x.VCS = h
	var d Desk
	first, next := make(chan bool), make(chan sio.Answer, 1)
	go func() {
		defer close(first)
		d.Answer(x, sio.Event{Kind: "pre-compact", Dialect: "claude", Chat: "c1"})
	}()
	<-h.began
	go func() {
		next <- d.Answer(x, sio.Event{Kind: "session-start", Dialect: "claude", Chat: "c1", Raw: []byte(`{"source":"compact"}`)})
	}()
	select {
	case a := <-next:
		t.Errorf("the start does not wait for the event before it: %+v", a)
	case <-time.After(50 * time.Millisecond):
	}
	x.Clock.(*clock.Fake).Advance(deskTurn)
	select {
	case a := <-next:
		if strings.Contains(read(tree, note), "an old note") || !strings.Contains(a.Context, "next: ") {
			t.Errorf("the start says %+v, with the note %q; want the state and a new note", a, read(tree, note))
		}
	case <-time.After(10 * time.Second): // hang safety
		t.Error("the start waits for the program that hangs")
	}
	close(h.end)
	<-first
}
