package log

import (
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/testkit/hubkit"
)

type partHub struct{ b *hub.Bus }

func (h partHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h partHub) Close()                             {}

// T4 TestLogPartStarts (LN1.6): the log part answers notes/local in an SE workspace, and in a foreign one it
// answers nothing and opens no store.
func TestLogPartStarts(t *testing.T) {
	for _, w := range []struct {
		what    string
		project bool
	}{{"an SE workspace", true}, {"a foreign workspace", false}} {
		c := clock.NewFake(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))
		b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", hubkit.Contracts(t), hub.Options{Wait: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		opened := 0
		start := Starter(nil, "", func(string, sio.Hub) (sio.Bucket, bool) {
			if !w.project {
				return nil, false
			}
			opened++
			return newBucket(t), true
		})
		stop := start("/work/proj", partHub{b})
		learn, _ := b.Port("learn")
		_, err = learn.Call("notes/local", &msg.Note{Op: "list", ID: NoNote, Session: NoNote})
		stop()
		b.Close()
		if w.project && (err != nil || opened != 1) {
			t.Errorf("%s: list gave %v after %d stores opened; want an answer from one store", w.what, err, opened)
		}
		if !w.project && err == nil {
			t.Errorf("%s: notes/local answered; want no responder", w.what)
		}
	}
}

// A program whose records do not last takes no new note: it names the program that keeps it. What it kept before is there still.
func TestANoteIsKeptElsewhere(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", hubkit.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	kept := newBucket(t)
	open := func(string, sio.Hub) (sio.Bucket, bool) { return kept, true }
	learn, _ := b.Port("learn")
	note := func(op, id string) error {
		_, err := learn.Call("notes/local", &msg.Note{Op: op, ID: id, Session: "s-1", Text: "a gap"})
		return err
	}
	stop := Starter(nil, "", open)("/work/proj", partHub{b})
	if err := note("keep", "n-1"); err != nil {
		t.Fatal(err)
	}
	stop()
	defer Starter(nil, "/h/.se/bin/se", open)("/work/proj", partHub{b})()
	if err := note("keep", "n-2"); err == nil || !strings.Contains(err.Error(), "log-014") || !strings.Contains(err.Error(), "/h/.se/bin/se") {
		t.Errorf("a new note: %v; want a refusal that names the installed SE", err)
	}
	if ids, _ := kept.Keys(); len(ids) != 1 || note("return", "n-1") != nil || note("delete", "n-1") != nil {
		t.Errorf("the store holds %q; want the old note, to read and to delete", ids)
	}
}

// The part answers the log too: a line that an element sends is kept, and a read gives it back.
func TestTheLogIsAnswered(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))
	r := hub.NewStatic(c)
	b, err := hub.OpenStatic(r, c, "proj-0000abcd", hubkit.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	s, err := OpenStream(r.Conn(), "proj-0000abcd")
	if err != nil {
		t.Fatal(err)
	}
	defer serveLog(partHub{b}, s)()
	guard, _ := b.Port("process")
	if _, err := guard.Call(Name, &msg.Log{Type: "log", V: 1, Kind: "finding", Session: "s-1", Text: "refused git push"}); err != nil {
		t.Errorf("log/append: %v", err)
	}
}
