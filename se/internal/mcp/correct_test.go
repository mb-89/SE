package mcp_test

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/mcp"
	"se/internal/msg"
	"se/internal/registry"
	"se/internal/testkit/fakehub"
)

// T5 of RG1.4 (card): the agent's near-miss argument name and value are corrected, and the tool's text starts with
// the corrections; a two-way miss is a tool error that names both readings.
func TestAgentArgsAreCorrected(t *testing.T) {
	reg := tools(t)
	h := fakehub.New(t, mcp.Instance)
	reply, _ := sample(t, "settings")
	h.Script(fakehub.Call{Name: "cfg/set", Reply: reply})
	s := mcp.Server{Tools: reg, Hub: h.Hub(), Answered: func(string) bool { return true }}
	got, out := serve(t, s, call(1, "se_cfg_set", map[string]any{"key": "a", "value": "b", "scope": "sesion", "btach": true}))
	h.Done()
	if len(got) != 1 || got[0].Result.IsError {
		t.Fatalf("the call is an error: %s", out)
	}
	if want := "se: corrected: btach -> batch\nse: corrected: scope sesion -> session\n"; !strings.HasPrefix(text(got[0]), want) {
		t.Errorf("the text %q does not start with %q", text(got[0]), want)
	}
	var sent msg.Request
	if err := json.Unmarshal(h.Made()[0].Ask, &sent); err != nil || sent.Args["scope"] != "session" || sent.Args["batch"] != true {
		t.Errorf("sent %s, want scope session and batch", h.Made()[0].Ask)
	}
	r, err := registry.New([]*registry.Manifest{{Element: "test", Commands: []registry.Command{{
		Name: "level set", Purpose: "set a level", Request: "cfg/set", Places: map[string]string{registry.PlaceTool: "sets it"},
		Inputs: []registry.Input{{Name: "level", Type: "text", Help: "the level", Values: []string{"on", "off"}}},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	got, out = serve(t, mcp.Server{Tools: r, Answered: func(string) bool { return true }}, call(1, "se_level_set", map[string]any{"level": "of"}))
	if len(got) != 1 || !got[0].Result.IsError || !strings.Contains(text(got[0]), "on") || !strings.Contains(text(got[0]), "off") ||
		!strings.HasPrefix(text(got[0]), "se: refused: ") {
		t.Errorf("of: %s; want a tool error that names on and off", out)
	}
}
