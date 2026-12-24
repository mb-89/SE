package part

import (
	"strings"
	"testing"

	"se/internal/derived"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/testkit/hubkit"
)

// T10 (SET1.1): the four requests through the hub, as the agent sends them: create, a refused patch with the
// allowed values, a right patch, get and render. T2 of MOD1.9.2: the same through the module host's subjects.
func TestRequestsOnTheHub(t *testing.T) {
	t.Run("in the daemon", func(t *testing.T) { requestsOnTheHub(t, false) })
	t.Run("in the module host", func(t *testing.T) { requestsOnTheHub(t, true) })
}

func requestsOnTheHub(t *testing.T, forwarded bool) {
	h := hubkit.New(t, sedoc.ModuleName)
	s, fs := service(t)
	port := h.Port()
	if forwarded {
		port = h.Forwarded()
	}
	stop, err := s.Serve(port)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	ask := func(name string, a map[string]any) (*msg.Answer, error) {
		ms, err := h.AskAs("agent", name, &msg.Request{Kind: name, Args: a, Actor: "agent", Session: "s-41"})
		if err != nil {
			return nil, err
		}
		if len(ms) != 1 {
			t.Fatalf("%s: %d messages", name, len(ms))
		}
		return ms[0].(*msg.Answer), nil
	}
	a, err := ask(sedoc.CreateName, map[string]any{"template": "pugh", "path": "docs/transport.md", "state": "complete", "instance": transport(t)})
	if err != nil || !strings.HasPrefix(a.Text, "created docs/transport.md") {
		t.Fatalf("create: %+v %v", a, err)
	}
	_, err = ask(sedoc.PatchName, map[string]any{"path": "docs/transport.md",
		"patch": []any{map[string]any{"op": "replace", "path": "/candidates/1/marks/cost/mark", "value": 3}}})
	r, ok := err.(*msg.Refusal)
	if !ok || !strings.Contains(r.Cause, "/candidates/1/marks/cost/mark is 3; allowed: -2, -1, 0, 1, 2") {
		t.Fatalf("patch to 3: %v; want a refusal with the allowed values", err)
	}
	if _, err := ask(sedoc.PatchName, map[string]any{"path": "docs/transport.md",
		"patch": []any{map[string]any{"op": "replace", "path": "/candidates/1/marks/cost/mark", "value": 2}}}); err != nil {
		t.Fatalf("patch to 2: %v", err)
	}
	g, err := ask(sedoc.GetName, map[string]any{"path": "docs/transport.md"})
	if err != nil || !strings.Contains(g.Lines[0], `"cost":{"because":"the passes cost less than fuel and parking","mark":2}`) {
		t.Fatalf("get: %+v %v", g, err)
	}
	rd, err := ask(sedoc.RenderName, map[string]any{"path": "docs/transport.md"})
	if err != nil || rd.Link != "docs/transport.html" {
		t.Fatalf("render: %+v %v", rd, err)
	}
	page, err := fs.Read("docs/transport.html")
	if err != nil || !strings.Contains(string(page), `id="se-instance"`) {
		t.Fatalf("the page: %v", err)
	}
	if from, ok := derived.From("docs/transport.html", page); !ok || from != "docs/transport.md" { // PS2.4
		t.Errorf("the page says that it comes from %q", from)
	}
	back, err := ask(sedoc.GetName, map[string]any{"from": "docs/transport.html"})
	if err != nil || back.Lines[0] != g.Lines[0] {
		t.Errorf("get --from the page: %+v %v; want %s", back, err, g.Lines[0])
	}
}
