package notes

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// LN1.6: after an idle stop the hub keeps no notes/open. At its start Learn lists the local store, asks the notes
// artifact's binding to refresh its mirror, and merges both by note ID.

// listCall is the scripted notes/local call that lists the kept notes; each id is of session s-41.
func listCall(ids ...string) fakehub.Call {
	ask, _ := json.Marshal(map[string]any{"op": "list"})
	var ans []map[string]any
	for _, id := range ids {
		ans = append(ans, map[string]any{"type": "note", "v": 1, "id": id, "session": "s-41"})
	}
	reply, _ := json.Marshal(map[string]any{"answer": ans})
	return fakehub.Call{Name: "notes/local", Ask: ask, Reply: reply}
}

// refreshCall is the scripted notes/artifact call that asks for a refresh of the mirror.
func refreshCall() fakehub.Call {
	ask, _ := json.Marshal(map[string]any{"op": "refresh"})
	reply, _ := json.Marshal(map[string]any{"answer": []any{}})
	return fakehub.Call{Name: "notes/artifact", Ask: ask, Reply: reply}
}

// restored gives Learn started as after an idle stop: nothing saved, then Restore.
func restored(t *testing.T, calls ...fakehub.Call) (*fakehub.Hub, *Learn) {
	t.Helper()
	h := fakehub.New(t, instance)
	h.Script(calls...)
	l := NewWith(h.Port(), Local{Port: h.Port()}, nil)
	stop, err := l.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	stopR, err := l.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	t.Cleanup(stopR)
	return h, l
}

func ids(o map[string]*msg.Note) []string {
	out := make([]string, 0, len(o))
	for id := range o {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// T1 TestOpenNotesAfterIdleStop (the card): two notes kept locally; a new Learn on a fresh hub writes notes/open
// with both, so N is 2.
func TestOpenNotesAfterIdleStop(t *testing.T) {
	h, _ := restored(t, listCall("n-000000000001", "n-000000000002"), refreshCall())
	o := open(t, h)
	if got := ids(o); !slices.Equal(got, []string{"n-000000000001", "n-000000000002"}) {
		t.Errorf("notes/open holds %v; want both local notes", got)
	}
	for _, n := range o {
		if n.Session != "s-41" || n.Text != "" {
			t.Errorf("the open note %+v; want its session and no text", n)
		}
	}
	h.Done()
}

// T3 TestMirrorMerges: a note that appears in notes/mirror joins notes/open; a note in both sources counts once.
func TestMirrorMerges(t *testing.T) {
	h, _ := restored(t, listCall("n-000000000001"), refreshCall())
	h.GivenMessages("notes/mirror",
		&msg.Note{ID: "n-000000000001", Session: "s-41"}, &msg.Note{ID: "n-000000000002", Session: "s-42"})
	o := open(t, h)
	if got := ids(o); !slices.Equal(got, []string{"n-000000000001", "n-000000000002"}) {
		t.Errorf("notes/open holds %v; want the local note and the mirror's, each once", got)
	}
	if o["n-000000000002"].Session != "s-42" {
		t.Errorf("the mirror's note: %+v; want its session s-42", o["n-000000000002"])
	}
	h.Done()
}

// A note that the artifact lost leaves notes/open; a note closed by a collect does not come back from the mirror.
func TestMirrorDropsAndClosed(t *testing.T) {
	h, l := restored(t, listCall(), refreshCall())
	h.GivenMessages("notes/mirror", &msg.Note{ID: "n-000000000001", Session: "s-41"},
		&msg.Note{ID: "n-000000000002", Session: "s-41"})
	if err := l.Close("n-000000000001"); err != nil {
		t.Fatalf("Close: %v", err)
	}
	h.GivenMessages("notes/mirror", &msg.Note{ID: "n-000000000001", Session: "s-41"})
	if got := ids(open(t, h)); len(got) != 0 {
		t.Errorf("notes/open holds %v; want none: the closed note stays closed, the lost one is gone", got)
	}
	h.Done()
}

// With a refusal of the local list or of the refresh, Learn still serves: the notes it can reach are open.
func TestRestoreSurvivesRefusals(t *testing.T) {
	refusal, _ := json.Marshal(map[string]any{"refused": map[string]any{"cause": "no artifacts here",
		"expectation": "the harness has artifact tools", "remedy": "keep the note with notes/local"}})
	r := refreshCall()
	r.Reply = refusal
	h, _ := restored(t, listCall("n-000000000001"), r)
	if got := ids(open(t, h)); !slices.Equal(got, []string{"n-000000000001"}) {
		t.Errorf("notes/open holds %v; want the local note", got)
	}
	h.Done()
}

// In the daemon the Log element's store may start after Learn: RestoreWhenReady asks again after a refused list, and
// writes the local notes once the store answers.
func TestRestoreWaitsForTheStore(t *testing.T) {
	refusal, _ := json.Marshal(map[string]any{"refused": map[string]any{"cause": "no responder for notes/local",
		"expectation": "the Log element answers notes/local", "remedy": "ask again"}})
	first := listCall()
	first.Reply = refusal
	h := fakehub.New(t, instance)
	h.Script(first, listCall("n-000000000001"), refreshCall())
	l := NewWith(h.Port(), Local{Port: h.Port()}, nil)
	stopServe, err := l.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	defer stopServe()
	asked := 0
	stop := l.RestoreWhenReady(5, time.Millisecond, func(time.Duration) { asked++ })
	for guard := time.Now().Add(2 * time.Second); len(open(t, h)) == 0 && time.Now().Before(guard); {
		time.Sleep(5 * time.Millisecond) // hang guard only: the restore runs in its own goroutine
	}
	stop()
	if got := ids(open(t, h)); !slices.Equal(got, []string{"n-000000000001"}) {
		t.Errorf("notes/open holds %v; want the local note", got)
	}
	if asked != 1 {
		t.Errorf("the restore waited %d times; want once, for the refused list", asked)
	}
	h.Done()
}
