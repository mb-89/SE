package pages

import (
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

func served(t *testing.T, repo string) *fakehub.Hub {
	t.Helper()
	h := fakehub.New(t, ModuleName)
	stop, err := Serve(h.Port(), func() string { return repo })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return h
}

// pages/open: "se cockpit" and "/se:cockpit" are answered with se-flow's link; the element makes no call.
func TestContractOpenAnswersTheExamples(t *testing.T) {
	for repo, want := range map[string]string{"acme/app": CockpitBase + "#repos=acme/app", "": CockpitBase} {
		h := served(t, repo)
		for _, session := range []string{"", "s-41"} {
			ms, err := h.Ask(OpenName, &msg.Request{Kind: OpenName, Args: map[string]any{}, Actor: "person", Proof: "typed command", Session: session})
			if err != nil || len(ms) != 1 {
				t.Fatalf("%v %v", ms, err)
			}
			if a := ms[0].(*msg.Answer); a.Link != want || !strings.Contains(a.Text, want) {
				t.Errorf("session %q: %+v; want se-flow's link %s", session, a, want)
			}
		}
		h.Done()
		if len(h.Made()) != 0 {
			t.Errorf("calls %v; want none", h.Made())
		}
	}
}

// Another page and a request with v: 2 are refused with Q5.
func TestContractOpenRefuses(t *testing.T) {
	h := served(t, "")
	ask := &msg.Request{Kind: OpenName, Args: map[string]any{"page": "plan"}, Actor: "person", Proof: "typed command"}
	_, err := h.Ask(OpenName, ask)
	kit.Refused(t, err)
	ask.Args = map[string]any{}
	b, err := msg.Encode(ask)
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.AskRaw(OpenName, []byte(strings.Replace(string(b), `"v":1`, `"v":2`, 1)))
	kit.Refused(t, err)
}
