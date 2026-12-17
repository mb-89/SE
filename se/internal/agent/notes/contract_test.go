package notes

import (
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of the instance agent for AB7 (verification.md, AB7: notes/artifact 3).

func agentOn(t *testing.T, b *Binding) *fakehub.Hub {
	t.Helper()
	h := fakehub.New(t, "agent")
	stop, err := b.Serve(h.Port())
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h
}

const climate = "check whether the cold start test needs a climate chamber"

// C1: the example "Learn stores a note" (harness with artifacts): the answer has the id.
func TestContractLearnStoresANote(t *testing.T) {
	h := agentOn(t, New("p", link))
	a, err := h.AskAs("learn", ArtifactName, &msg.Note{Op: "keep", ID: "n-1", Session: "s-41", Text: climate})
	if err != nil || len(a) != 1 || a[0].(*msg.Note).ID != "n-1" {
		t.Fatalf("keep: %v %v; want the note n-1", a, err)
	}
	h.Done()
}

// C2: the error "the harness has no artifact tools": the contract's cause, expectation and remedy.
func TestContractNoArtifactTools(t *testing.T) {
	b := New("p", link)
	b.Hint(start("copilot", "s-41"))
	h := agentOn(t, b)
	_, err := h.AskAs("learn", ArtifactName, &msg.Note{Op: "keep", ID: "n-1", Session: "s-41", Text: climate})
	r := kit.Refused(t, err)
	if r != nil && (r.Cause != "no artifacts here" || r.Expectation != "the harness has artifact tools" ||
		r.Remedy != "keep the note with notes/local") {
		t.Errorf("the refusal %+v; want the contract's", r)
	}
	h.Done()
}

// C3: an ask outside assume (a keep with no text) is refused with Q5.
func TestContractKeepWithoutText(t *testing.T) {
	h := agentOn(t, New("p", link))
	_, err := h.AskAs("learn", ArtifactName, &msg.Note{Op: "keep", ID: "n-1", Session: "s-41"})
	if r := kit.Refused(t, err); r != nil && (r.Remedy == "" || !strings.Contains(r.Cause+r.Expectation, "text")) {
		t.Errorf("the refusal %+v; want a Q5 refusal about the text", r)
	}
	h.Done()
}
