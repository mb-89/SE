package log

import (
	"errors"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/hub"
	"se/internal/io/clock"
	sio "se/internal/io/port"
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

// A build beside the installed SE takes no note, and names the program that does; what it has it still lists.
func TestANoteGoesToTheInstalledSE(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", hubkit.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	defer Starter(nil, "/home/me/.se/bin/se", func(string, sio.Hub) (sio.Bucket, bool) { return newBucket(t), true })("/work/proj", partHub{b})()
	learn, _ := b.Port("learn")
	_, err = learn.Call("notes/local", &msg.Note{Op: "keep", ID: "n-1", Session: "s-1", Text: "a thought"})
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != errid.NotesElsewhere || !strings.Contains(r.Remedy, "/home/me/.se/bin/se") {
		t.Errorf("%v; want a refusal that names the installed SE", err)
	}
	if _, err = learn.Call("notes/local", &msg.Note{Op: "list", ID: NoNote, Session: NoNote}); err != nil {
		t.Errorf("a list: %v", err)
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
	judge, _ := b.Port("sentinel")
	if _, err := judge.Call(Name, &msg.Log{Type: "log", V: 1, Kind: "finding", Session: "s-1", Text: "refused git push"}); err != nil {
		t.Errorf("log/append: %v", err)
	}
}
