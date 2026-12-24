package learn

import (
	"errors"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// partHub is a workspace's hub on the bus b.
type partHub struct{ b *hub.Bus }

func (h partHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h partHub) Close()                             {}

// T4 TestLearnPartStarts (LN1.6): the learn part starts Learn in an SE workspace, with notes/open written from
// the start, and starts nothing in a foreign one.
func TestLearnPartStarts(t *testing.T) {
	for _, w := range []struct {
		what    string
		project bool
	}{{"an SE workspace", true}, {"a foreign workspace", false}} {
		c := clock.NewFake(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))
		b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		// Stand-ins for the Log element's store and for the agent's binding, which answer on their own names.
		log, _ := b.Port("log")
		if _, err := log.Answer("notes/local", func(msg.Message) ([]msg.Message, error) {
			return []msg.Message{&msg.Note{ID: "n-000000000001", Session: "s-41"}}, nil
		}); err != nil {
			t.Fatal(err)
		}
		agent, _ := b.Port("agent")
		if _, err := agent.Answer("notes/artifact", func(msg.Message) ([]msg.Message, error) { return nil, nil }); err != nil {
			t.Fatal(err)
		}
		stop := Starter(func(string) bool { return w.project })("/work/proj", partHub{b})
		pages, _ := b.Port("pages") // a reader of notes/open and a caller of notes/add
		v, _ := pages.Read("notes/open")
		for guard := time.Now().Add(2 * time.Second); w.project && len(v.Messages) == 0 && time.Now().Before(guard); {
			time.Sleep(5 * time.Millisecond) // hang guard only: the restore runs in its own goroutine
			v, _ = pages.Read("notes/open")
		}
		_, askErr := pages.Call("notes/add", &msg.Request{Kind: "notes/add", Args: map[string]any{"text": "x"}, Actor: "agent"})
		stop()
		b.Close()
		if v.Provided != w.project {
			t.Errorf("%s: notes/open written %v; want %v", w.what, v.Provided, w.project)
		}
		if w.project && len(v.Messages) != 1 {
			t.Errorf("%s: notes/open holds %v; want the one local note", w.what, v.Messages)
		}
		var no *msg.Refusal // ER1.4: the refusal has the ID that says why, and se note shows it first
		if !w.project && (!errors.As(askErr, &no) || no.ID != errid.NotesNoProject) {
			t.Errorf("%s: notes/add gave %v; want the refusal notes.no-project", w.what, askErr)
		}
	}
}
