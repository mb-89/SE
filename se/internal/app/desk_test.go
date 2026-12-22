package app

import (
	"errors"
	"strings"
	"testing"

	sio "se/internal/io"
)

// noWrite is a project whose disk takes no handover.
type noWrite struct{ sio.Files }

func (noWrite) Write(string, []byte, string) error { return errors.New("the disk is full") }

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
		_ = tree.Seed(note, []byte("---\nformat: handover/1\n---\n\nan old note\n"))
		if a := d.Answer(x, start(source)); strings.Contains(a.Context, "an old note") || strings.Contains(read(tree, note), "an old note") {
			t.Errorf("a %s with no end: %+v; want a new note", source, a)
		}
	}
	_ = tree.Seed(note, []byte("---\nformat: handover/1\n---\n\nan old note\n"))
	d.Answer(x, start("startup"))
	if !strings.Contains(read(tree, note), "an old note") {
		t.Error("a new session wrote a handover")
	}
	x.Files = noWrite{x.Files}
	if a := d.Answer(x, sio.Event{Kind: "pre-compact", Dialect: "claude", Chat: "c1"}); a.Context != "" || !strings.Contains(a.Notice, "the disk is full") {
		t.Errorf("a disk that takes no note: %+v; want a notice for the person", a)
	}
}
