package log

import (
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/statedir"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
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
		b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		opened := 0
		start := Starter(func(top string) (NoteStore, bool) {
			if !w.project {
				return nil, false
			}
			opened++
			return statedir.NewFake(), true
		})
		stop := start("/work/proj", partHub{b})
		learn, _ := b.Port("learn")
		_, err = learn.Call("notes/local", &msg.Note{Op: "list"})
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
