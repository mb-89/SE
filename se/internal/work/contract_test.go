package work

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
)

// The contract tests of next/get for its responder, the instance work (contracts.md). Each example gives only
// steps/resolved (and trace/current): no step states were derived yet, so the answer names that, and no call is
// made. The examples script no call, so a call of vc/read fails the test.

// ask gives the request of an example: no args.
func nextAsk(actor, session string) *msg.Request {
	return &msg.Request{Type: "request", V: msg.Version("request"), Kind: "next/get",
		Args: map[string]any{}, Actor: actor, Proof: "typed command", Session: session}
}

// contract asks next/get on the test hub as caller and checks the guarantee: one answer with a text.
func contract(t *testing.T, h *hubkit.Hub, caller string, ask *msg.Request) string {
	t.Helper()
	m := &Module{Port: h.Port()}
	stop, err := m.Serve()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	got, err := h.AskAs(caller, "next/get", ask)
	if err != nil || len(got) != 1 {
		t.Fatalf("next/get: %v, %v", got, err)
	}
	a, ok := got[0].(*msg.Answer)
	if !ok || kit.Check(t, a) != nil || strings.TrimSpace(a.Text) == "" {
		t.Fatalf("next/get gave %#v", got[0])
	}
	h.Done()
	return a.Text
}

// Example "/se:next in story 3".
//
// Contract: CT.work.next/get.1
func TestContractNextInStory3(t *testing.T) {
	h := hubkit.New(t, "work")
	h.Given("steps/resolved", "step/brake-test-rig-iteration-2-step-3.2.yaml")
	text := contract(t, h, "agent", nextAsk("person", "s-41"))
	if !strings.HasPrefix(text, "broken: the step states are not derived yet") || strings.Contains(text, "next:") {
		t.Fatalf("text %q", text)
	}
}

// Example "se next".
//
// Contract: CT.work.next/get.2
func TestContractSeNext(t *testing.T) {
	h := hubkit.New(t, "work")
	h.Given("steps/resolved", "step/brake-test-rig-iteration-2-step-3.2.yaml")
	contract(t, h, "shell", nextAsk("person", ""))
}

// Example "/se:next with CR-4": with work/state written, 3.1 is next and the steps that read from it wait for it.
//
// Contract: CT.work.next/get.3
func TestContractNextWithCR4(t *testing.T) {
	h := hubkit.New(t, "work")
	h.Given("steps/resolved", "step/cr-4-at-chapter-3.yaml")
	h.Given("trace/current", "trace/cr-4-suspects.yaml")
	contract(t, h, "agent", nextAsk("person", "s-41"))
	st := &msg.State{Type: "state", V: msg.Version("state"), Kind: "status", Values: map[string]any{
		"Q": 0, "N": 0, "S": 2, "I": 0, "W": 0, "E": 0, "C": 0, "out_of_date": []string{"3.1"},
		"steps": map[string]string{"3.1": "out of date", "3.2": "unknown", "3.3": "unknown"}}}
	if err := h.Port().Write("work/state", st); err != nil {
		t.Fatal(err)
	}
	text := contract(t, h, "agent", nextAsk("person", "s-41"))
	if text != "next: 3.1: out of date\nthen: 3.2 3.3 wait until 3.1 is green\n"+notKnown {
		t.Fatalf("text %q", text)
	}
}

// A newer major version is refused (MSG1 G2).
//
// Contract: CT.work.next/get.4
func TestContractNextRefusesANewerVersion(t *testing.T) {
	b, _ := json.Marshal(nextAsk("person", "s-41"))
	var raw map[string]any
	_ = json.Unmarshal(b, &raw)
	raw["v"] = msg.Version("request") + 1
	newer, _ := json.Marshal(raw)
	_, err := (&Module{}).Raw(newer)
	kit.Refused(t, err)
}

// Story 3.2, F37.d: /se:next names what no requirement needs any more, once no look at a changed text is open.
func TestNextNamesWhatNothingNeeds(t *testing.T) {
	many := []string{"D1", "D2", "D3", "D4", "D5", "D6", "D7", "D8", "D9", "D10", "D11"}
	for _, c := range []struct {
		orphans  []string
		suspects map[string][]string
		want     string
	}{
		{[]string{"D4", "fee.py"}, nil, "\nno requirement needs any more: D4, fee.py; ask the person, and remove them only on their yes; se check --trace says why"},
		{[]string{"D4"}, map[string][]string{"R1": {"D1"}}, ""},
		{nil, nil, ""},
		{many, nil, "D9, D10 and 1 more; ask the person"},
	} {
		h := hubkit.New(t, "work")
		h.Given("steps/resolved", "step/brake-test-rig-iteration-2-step-3.2.yaml")
		tr := &msg.Trace{Type: "trace", V: msg.Version("trace"), Links: map[string][]string{}, Orphans: append([]string{}, c.orphans...), Suspects: c.suspects, Clipped: []string{}}
		if tr.Suspects == nil {
			tr.Suspects = map[string][]string{}
		}
		h.GivenMessages("trace/current", tr)
		if text := contract(t, h, "agent", nextAsk("person", "s-41")); !strings.Contains(text, c.want) || c.want == "" && strings.Contains(text, "no requirement") {
			t.Errorf("%v, %v: %q; want in it %q", c.orphans, c.suspects, text, c.want)
		}
	}
}

// F37.d, in a project with the flow tool: what nothing needs goes with the issue that made it so, and the person's bless of
// that issue is the yes. So the answer sends nobody to ask in the chat.
func TestNextNamesTheIssueForWhatNothingNeeds(t *testing.T) {
	for _, c := range []struct {
		flow bool
		want string
	}{
		{true, "no requirement needs any more: D4, fee.py; remove them on the branch of the issue that made them so, and name each in its hand-in; se check --trace says why"},
		{false, "no requirement needs any more: D4, fee.py; ask the person, and remove them only on their yes; se check --trace says why"},
	} {
		tree := fakefiles.NewFake(filerules.Rules{})
		seeds := map[string]string{"se.yaml": "project: {name: lamp}\n"}
		if c.flow {
			seeds[".flow/flow.html"] = "the flow tool\n"
		}
		for p, s := range seeds {
			if err := tree.Seed(p, []byte(s)); err != nil {
				t.Fatal(err)
			}
		}
		m := &Module{Files: tree}
		if got := m.unneededText([]string{"D4", "fee.py"}); got != c.want {
			t.Errorf("flow %v: %q; want %q", c.flow, got, c.want)
		}
	}
}
