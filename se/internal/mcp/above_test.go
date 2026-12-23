package mcp_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"se/internal/mcp"
	"se/internal/testkit/hubkit"
)

// In a folder above several projects each tool of a project takes the argument project. The call goes to the hub of that
// project without the argument, and the answer names the project. With none known the refusal reaches the agent.
func TestAToolAboveProjects(t *testing.T) {
	h := hubkit.New(t, mcp.Instance)
	reply := json.RawMessage(`{"answer":{"type":"answer","v":1,"text":"noted","needs_person":false}}`)
	h.Script(hubkit.Call{Name: "notes/add", Reply: reply}, hubkit.Call{Name: "notes/add", Reply: reply})
	last := ""
	s := mcp.Server{Tools: tools(t), Session: "s-1", Project: func(name string, words []string) (mcp.Project, error) {
		switch {
		case words[0] == "id":
			return mcp.Project{}, nil
		case name != "":
			return mcp.Project{Name: name, Hub: h.Hub()}, nil
		case last != "":
			return mcp.Project{Name: last, Why: "this session worked there last", Hub: h.Hub()}, nil
		}
		return mcp.Project{}, errors.New("which one: ant, bee")
	}}
	got, out := serve(t, s, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, call(2, "se_note", map[string]any{"text": "a gap"}),
		call(3, "se_note", map[string]any{"text": "a gap", "project": "bee"}))
	if len(got) != 3 {
		t.Fatal(out)
	}
	for _, tl := range got[0].Result.Tools {
		_, has := tl.InputSchema["properties"].(map[string]any)["project"]
		if want := tl.Name != "se_help" && tl.Name != "se_new" && tl.Name != "se_cockpit" && tl.Name != "se_services"; has != want {
			t.Errorf("%s takes a project: %v; want %v", tl.Name, has, want)
		}
	}
	if !got[1].Result.IsError || !strings.Contains(text(got[1]), "ant, bee") {
		t.Errorf("no project is known: %q", text(got[1]))
	}
	if text(got[2]) != "in bee\nnoted" {
		t.Errorf("the project bee: %q", text(got[2]))
	}
	last = "ant"
	if got, _ = serve(t, s, call(4, "se_note", map[string]any{"text": "a gap"})); text(got[0]) != "in ant: this session worked there last\nnoted" {
		t.Errorf("after work in ant: %q", text(got[0]))
	}
	h.Done()
	for _, c := range h.Made() {
		if strings.Contains(string(c.Ask), "project") {
			t.Errorf("the request has the project: %s", c.Ask)
		}
	}
	s.Project = nil // in a project, as before
	s.Stands, s.Hub = "ant", h.Hub()
	h.Script(hubkit.Call{Name: "notes/add", Reply: reply})
	got, _ = serve(t, s, call(6, "se_note", map[string]any{"text": "x", "project": "ant"}), call(7, "se_note", map[string]any{"text": "x", "project": "bee"}))
	if got[0].Result.IsError || !got[1].Result.IsError {
		t.Errorf("a server in ant: for ant %q, for bee %q; want a refusal for bee alone", text(got[0]), text(got[1]))
	}
	h.Done()
	got, _ = serve(t, s, `{"jsonrpc":"2.0","id":5,"method":"tools/list"}`)
	for _, tl := range got[0].Result.Tools {
		if _, has := tl.InputSchema["properties"].(map[string]any)["project"]; has {
			t.Errorf("%s takes a project in a project", tl.Name)
		}
	}
}
