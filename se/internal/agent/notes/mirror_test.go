package notes

import (
	"slices"
	"testing"

	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// LN1.6: refresh queues a query in the agent's next hint, and each change of the mirror is written to the value
// notes/mirror (ids and sessions, never the text).

// mirrorOf gives notes/mirror as Learn reads it: ids and sessions, sorted by the writer.
func mirrorOf(t *testing.T, h *fakehub.Hub) map[string]*msg.Note {
	t.Helper()
	out := map[string]*msg.Note{}
	for _, m := range h.Read("notes/mirror").Messages {
		n := m.(*msg.Note)
		if n.Text != "" || n.Op != "" {
			t.Errorf("notes/mirror holds %+v; want no text and no op", n)
		}
		out[n.ID] = n
	}
	return out
}

// refresh asks the binding to refresh its mirror, as Learn does, and gives the answer.
func refresh(t *testing.T, h *fakehub.Hub) []msg.Message {
	t.Helper()
	a, err := h.AskAs("learn", ArtifactName, &msg.Note{Op: "refresh"})
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	return a
}

// TestRefreshFillsTheMirror: the refresh queues one query for the next hint; its result lands in notes/mirror,
// with the notes of other sessions and machines.
func TestRefreshFillsTheMirror(t *testing.T) {
	db := newDB()
	db.docs["n-000000000007"] = doc{version: 1, data: map[string]any{"project": "p", "session": "s-7", "text": "from machine B"}}
	b := New("p", link)
	h := agentOn(t, b)
	if got := mirrorOf(t, h); len(got) != 0 {
		t.Errorf("notes/mirror before any read holds %v; want none", got)
	}
	if a := refresh(t, h); len(a) != 0 {
		t.Errorf("the refresh answered %v; want an empty answer", a)
	}
	hint := step(t, b, db, start("claude", "s-41"))
	if hint == "" {
		t.Fatal("no hint after the refresh; want one query")
	}
	m := mirrorOf(t, h)
	if len(m) != 1 || m["n-000000000007"] == nil || m["n-000000000007"].Session != "s-7" {
		t.Errorf("notes/mirror holds %v; want the note n-000000000007 of s-7", m)
	}
	if hint2 := b.Hint(post("s-41", "Bash", `{}`, "ok")); hint2 != "" {
		t.Errorf("a second hint %q; the query is done", hint2)
	}
	h.Done()
}

// TestMirrorFollowsWritesAndDeletes: a note the agent wrote joins notes/mirror; a deleted note leaves it.
func TestMirrorFollowsWritesAndDeletes(t *testing.T) {
	db := newDB()
	b := New("p", link)
	h := agentOn(t, b)
	if _, err := keep(t, b, "n-000000000001", "s-41", "a note"); err != nil {
		t.Fatalf("keep: %v", err)
	}
	step(t, b, db, start("claude", "s-41"))
	if got := mirrorOf(t, h); !slices.Equal(keys(got), []string{"n-000000000001"}) {
		t.Fatalf("notes/mirror holds %v; want the written note", keys(got))
	}
	if _, err := ask(t, b, "delete", "n-000000000001"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	step(t, b, db, post("s-41", "Bash", `{}`, "ok"))
	if got := mirrorOf(t, h); len(got) != 0 {
		t.Errorf("notes/mirror holds %v after the delete; want none", keys(got))
	}
	h.Done()
}

func keys(m map[string]*msg.Note) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
