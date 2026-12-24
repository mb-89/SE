package notes

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
)

// The tests of LN1.2 (design input S-1 to S-9 and the caller side of notes/artifact). Learn runs with the shared
// store on a test hub; notes/local and notes/artifact are scripted.

// sharedOn serves Learn with the shared store, with the saved notes/open.
func sharedOn(t *testing.T, saved ...msg.Message) (*hubkit.Hub, *Shared) {
	t.Helper()
	h := hubkit.New(t, instance)
	s := NewShared(h.Port(), saved)
	stop, err := s.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h, s
}

// keepIn is the scripted notes/local call that keeps text of session. The shared store counts for itself, so no list follows.
func keepIn(session, text string) hubkit.Call { return keepCalls(session, text)[0] }

// noArtifacts is a cause that notes/artifact may give where the session has no artifact tools: the ID says which refusal it
// is, not the words.
const noArtifacts = "this session writes no artifact"

func refusedID(cause string) string {
	if cause == noArtifacts {
		return errid.AgentArtifactNone.String()
	}
	return errid.AgentArtifactAsk.String()
}

func reply(answer any, refused string) json.RawMessage {
	var r []byte
	if refused != "" {
		r, _ = json.Marshal(map[string]any{"refused": map[string]any{"id": refusedID(refused), "cause": refused,
			"expectation": "the harness has artifact tools", "remedy": "keep the note with notes/local"}})
	} else {
		r, _ = json.Marshal(map[string]any{"answer": answer})
	}
	return r
}

func noteAnswer(id, session, text string) map[string]any {
	a := map[string]any{"type": "note", "v": 1, "id": id, "session": session}
	if text != "" {
		a["text"] = text
	}
	return a
}

// artKeep is the scripted notes/artifact keep of the note; refused "" answers it.
func artKeep(id, session, text, refused string) hubkit.Call {
	ask, _ := json.Marshal(map[string]any{"op": "keep", "id": id, "session": session, "text": text})
	return hubkit.Call{Name: "notes/artifact", Ask: ask, Reply: reply(noteAnswer(id, session, ""), refused)}
}

// artReturn is the scripted notes/artifact return of id; refused "" gives the stored note.
func artReturn(id, session, text, refused string) hubkit.Call {
	ask, _ := json.Marshal(map[string]any{"op": "return", "id": id})
	return hubkit.Call{Name: "notes/artifact", Ask: ask, Reply: reply(noteAnswer(id, session, text), refused)}
}

func localReturn(id, session, text string) hubkit.Call {
	ask, _ := json.Marshal(map[string]any{"op": "return", "id": id})
	return hubkit.Call{Name: "notes/local", Ask: ask, Reply: reply(noteAnswer(id, session, text), "")}
}

func localDelete(id, session string) hubkit.Call {
	ask, _ := json.Marshal(map[string]any{"op": "delete", "id": id})
	return hubkit.Call{Name: "notes/local", Ask: ask, Reply: reply(noteAnswer(id, session, ""), "")}
}

func answerText(t *testing.T, h *hubkit.Hub, ask msg.Message) string {
	t.Helper()
	a, err := h.Ask(AddName, ask)
	if err != nil || len(a) != 1 {
		t.Fatalf("Ask: %v %v", a, err)
	}
	return a[0].(*msg.Answer).Text
}

// S-1, the card: per harness, the notes artifact where offered, else local.
func TestPerHarness(t *testing.T) {
	h, s := sharedOn(t)
	ask := askOf(t, climateAsk)
	id := ID("s-41", textOf(ask))
	h.Script(keepIn("s-41", textOf(ask)), artKeep(id, "s-41", textOf(ask), ""),
		artReturn(id, "s-41", textOf(ask), ""), localDelete(id, "s-41"))
	if got := answerText(t, h, ask); got != "noted "+id {
		t.Errorf("the answer %q; want %q", got, "noted "+id)
	}
	s.Move("s-41")
	if m := s.Moving(); len(m) != 0 {
		t.Errorf("still moving: %v; want the note moved and its local copy deleted", m)
	}
	h.Done()

	h2, _ := sharedOn(t)
	h2.Script(keepIn("s-41", textOf(ask)), artKeep(id, "s-41", textOf(ask), noArtifacts))
	if got := answerText(t, h2, ask); got != "noted "+id+" (kept locally: no notes artifact here)" {
		t.Errorf("the answer with no artifact tools %q", got)
	}
	h2.Done()
}

// S-2: local first; a refused notes/artifact still gives "noted", with the reason.
func TestLocalFirst(t *testing.T) {
	h, _ := sharedOn(t)
	ask := askOf(t, climateAsk)
	id := ID("s-41", textOf(ask))
	h.Script(keepIn("s-41", textOf(ask)), artKeep(id, "s-41", textOf(ask), "the agent binding is not running"))
	got := answerText(t, h, ask)
	if !strings.HasPrefix(got, "noted "+id+" (kept locally: the artifact refused: the agent binding is not running") {
		t.Errorf("the answer %q", got)
	}
	m := h.Made()
	if len(m) < 2 || m[0].Name != "notes/local" || m[1].Name != "notes/artifact" {
		t.Errorf("the calls %v; want notes/local, then notes/artifact", m)
	}
	h.Done()
}

// S-3: a queued note that the artifact does not hold yet keeps its local copy, and is sent again.
func TestAQueuedNoteStaysLocal(t *testing.T) {
	h, s := sharedOn(t)
	ask := askOf(t, climateAsk)
	id := ID("s-41", textOf(ask))
	h.Script(keepIn("s-41", textOf(ask)), artKeep(id, "s-41", textOf(ask), ""),
		artReturn(id, "", "", "not seen in the notes artifact yet: "+id),
		localReturn(id, "s-41", textOf(ask)), artKeep(id, "s-41", textOf(ask), ""))
	answerText(t, h, ask)
	s.Move("s-41")
	if !slices.Contains(s.Moving(), id) {
		t.Errorf("moving %v; want %s still moving", s.Moving(), id)
	}
	for _, c := range h.Made() {
		if c.Name == "notes/local" && strings.Contains(string(c.Ask), `"delete"`) {
			t.Errorf("the local copy was deleted before the artifact held the note")
		}
	}
	h.Done()
}

// S-4: a note kept where the artifact was not offered moves at the next session start of another session.
func TestALocalNoteMovesLater(t *testing.T) {
	h, s := sharedOn(t)
	moved := make(chan string, 4)
	s.moved = func(session string) { moved <- session }
	ask := askOf(t, climateAsk)
	id := ID("s-41", textOf(ask))
	h.Script(keepIn("s-41", textOf(ask)), artKeep(id, "s-41", textOf(ask), noArtifacts),
		artReturn(id, "", "", "not seen in the notes artifact yet: "+id),
		localReturn(id, "s-41", textOf(ask)), artKeep(id, "s-41", textOf(ask), ""),
		artReturn(id, "s-41", textOf(ask), ""), localDelete(id, "s-41"))
	answerText(t, h, ask)
	s.Move("s-41") // the session without artifact tools: no call
	h.GivenMessages(SessionsName, &msg.Session{Type: "session", V: 1, Event: "start",
		Session: "s-42", Role: "main", Harness: "claude"})
	if got := <-moved; got != "s-42" {
		t.Fatalf("moved in %q; want s-42", got)
	}
	s.Move("s-42")
	if len(s.Moving()) != 0 {
		t.Errorf("moving %v; want none", s.Moving())
	}
	h.Done()
}

// S-5: after a restart, the saved open notes are moving; a lost outbox gets the note again; it moves once.
func TestReSendAfterRestart(t *testing.T) {
	saved := &msg.Note{ID: "n-000000000001", Session: "s-40"}
	h, s := sharedOn(t, saved)
	h.Script(artReturn(saved.ID, "", "", "not seen in the notes artifact yet: "+saved.ID),
		localReturn(saved.ID, "s-40", "the rig needs a second sensor"),
		artKeep(saved.ID, "s-40", "the rig needs a second sensor", ""),
		artReturn(saved.ID, "s-40", "the rig needs a second sensor", ""), localDelete(saved.ID, "s-40"))
	s.Move("s-50")
	s.Move("s-50")
	if len(s.Moving()) != 0 {
		t.Errorf("moving %v; want none", s.Moving())
	}
	h.Done()
}

// S-6: a project with notes.store local never calls notes/artifact, and says so.
func TestOptOut(t *testing.T) {
	h, s := sharedOn(t)
	h.GivenMessages("settings/effective", &msg.Settings{Type: "settings", V: 1, Key: StoreSetting,
		Value: "local", Source: "project", By: "person"})
	ask := askOf(t, climateAsk)
	id := ID("s-41", textOf(ask))
	h.Script(keepIn("s-41", textOf(ask)))
	if got := answerText(t, h, ask); got != "noted "+id+" (kept locally: this project keeps notes local)" {
		t.Errorf("the answer %q", got)
	}
	s.Move("s-41")
	for _, c := range h.Made() {
		if c.Name == "notes/artifact" {
			t.Errorf("notes/artifact was called: %s", c.Ask)
		}
	}
	h.Done()
}

// S-8: neither the log lines nor notes/open hold a note's text.
func TestNoTextInLogOrCount(t *testing.T) {
	h, _ := sharedOn(t)
	ask := askOf(t, climateAsk)
	id := ID("s-41", textOf(ask))
	h.Script(keepIn("s-41", textOf(ask)), artKeep(id, "s-41", textOf(ask), ""))
	answerText(t, h, ask)
	if l := logLine(t, h); strings.Contains(l.Text, "climate") || l.Text != id+" kept locally, queued for the notes artifact" {
		t.Errorf("the log line %q", l.Text)
	}
	for _, n := range open(t, h) {
		if n.Text != "" {
			t.Errorf("notes/open holds a text: %+v", n)
		}
	}
	h.Done()
}

// S-9 (bless): a session with no artifact tools keeps every note local, with no error, and asks notes/artifact once.
func TestNoArtifactToolsStaysLocal(t *testing.T) {
	h, s := sharedOn(t)
	c1, c2 := askOf(t, climateAsk), askOf(t, examplesAsk)
	id1, id2 := ID("s-41", textOf(c1)), ID("s-41", textOf(c2))
	h.Script(keepIn("s-41", textOf(c1)), artKeep(id1, "s-41", textOf(c1), noArtifacts),
		keepIn("s-41", textOf(c2)))
	if got := answerText(t, h, c1); got != "noted "+id1+" (kept locally: no notes artifact here)" {
		t.Errorf("the first answer %q", got)
	}
	if got := answerText(t, h, c2); got != "noted "+id2+" (kept locally)" {
		t.Errorf("the second answer %q", got)
	}
	s.Move("s-41")
	n := 0
	for _, c := range h.Made() {
		if c.Name == "notes/artifact" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("notes/artifact asked %d times; want once", n)
	}
	h.Done()
}

// C1-C3 (verification.md, LN1.2: notes/artifact 3), the caller side: the keep and the return are within assume,
// the answer and the refusal of the examples are taken.
func TestContractArtifactCaller(t *testing.T) {
	h, s := sharedOn(t)
	ask := askOf(t, climateAsk)
	id := ID("s-41", textOf(ask))
	h.Script(keepIn("s-41", textOf(ask)), artKeep(id, "s-41", textOf(ask), ""),
		artReturn(id, "s-41", textOf(ask), ""), localDelete(id, "s-41"))
	answerText(t, h, ask)
	s.Move("s-41")
	for _, c := range h.Made() {
		if c.Name != "notes/artifact" {
			continue
		}
		m, err := msg.Decode(c.Ask)
		if err != nil {
			t.Fatalf("the notes/artifact ask: %v", err)
		}
		n := m.(*msg.Note)
		switch {
		case n.ID == "" || n.Op != "keep" && n.Op != "return":
			t.Errorf("an ask outside assume: %+v", n)
		case n.Op == "keep" && (n.Text == "" || n.Session == ""):
			t.Errorf("a keep with no text or session: %+v", n)
		}
	}
	kit.Expects(t, func(m msg.Message) error { return kept(noteOf([]msg.Message{m})) }, localAnswer, "id", "session")
	h.Done()
}

// The list gives each text from the artifact, and to a person alone. Closed notes go from both stores.
func TestListAndCloseOfBothStores(t *testing.T) {
	h, s := sharedOn(t, &msg.Note{ID: "n-1", Session: "s-41"})
	if _, err := s.List(&msg.Request{Kind: ListName, Args: map[string]any{}, Actor: "agent"}); kit.Refused(t, err) == nil || len(h.Made()) != 0 {
		t.Errorf("an agent gets the list: %v", err)
	}
	h.Script(artReturn("n-1", "s-41", "the text there", ""))
	listed(t, s, "the text there")
	h.Script(artDelete("n-1", ""), localDelete("n-1", "s-41"))
	closed(t, h, s, "n-1")
}

// A note that the artifact does not hold is read from the local store.
func TestListFallsBackToLocal(t *testing.T) {
	h, s := sharedOn(t, &msg.Note{ID: "n-1", Session: "s-41"})
	h.Script(artReturn("n-1", "", "", noArtifacts), localReturn("n-1", "s-41", "the local text"))
	listed(t, s, "the local text")
	h.Done()
}

// A session with no artifact tools: the refusal of notes/artifact does not stop the local delete.
func TestNoArtifactsStillDeletesLocal(t *testing.T) {
	h, s := sharedOn(t, &msg.Note{ID: "n-1", Session: "s-41"})
	h.Script(artDelete("n-1", noArtifacts), localDelete("n-1", "s-41"))
	closed(t, h, s, "n-1")
}

// C-T3: a note in both stores counts once.
func TestNoteInBothStoresCountsOnce(t *testing.T) {
	h, s := sharedOn(t, &msg.Note{ID: "n-1", Session: "s-41"}, &msg.Note{ID: "n-1", Session: "s-41"})
	if o := open(t, h); len(o) != 1 {
		t.Errorf("notes/open: %v; want the note once", o)
	}
	h.Script(artReturn("n-1", "s-41", "the text there", "")) // and the local store is not asked
	listed(t, s, "the text there")
	h.Done()
}

// listed asks for the list as the person, and wants the notes with these texts.
func listed(t *testing.T, s *Shared, texts ...string) {
	t.Helper()
	a, err := s.List(&msg.Request{Kind: ListName, Args: map[string]any{}, Actor: "person", Proof: "page button"})
	var got []string
	for _, m := range a {
		got = append(got, m.(*msg.Note).Text)
	}
	if err != nil || !slices.Equal(got, texts) {
		t.Errorf("the list has the texts %q, %v; want %q", got, err, texts)
	}
}

// closed closes the note id, and wants no note after it.
func closed(t *testing.T, h *hubkit.Hub, s *Shared, id string) {
	t.Helper()
	if err := s.Close([]Open{{ID: id, Session: "s-41"}}); err != nil || len(open(t, h)) != 0 || len(s.Moving()) != 0 {
		t.Errorf("after the close: %v, open %v, moving %v", err, open(t, h), s.Moving())
	}
	h.Done()
}

// artDelete is the delete of a note in the artifact; refused is the cause of its refusal, "" for none.
func artDelete(id, refused string) hubkit.Call {
	c := localDelete(id, "s-41")
	c.Name, c.Reply = ArtifactName, reply(noteAnswer(id, "s-41", ""), refused)
	return c
}
