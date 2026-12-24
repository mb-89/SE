package bridgehead

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/sentinel"
	"se/internal/testkit/hubkit"
)

// serves: F51.e
//
// The end of a call goes to the project where it started, also when it left the session elsewhere. A call whose end nobody told is looked at
// with the next prompt, and at once where its project has no se.yaml any more; a call that ended is not.
func TestACallWhoseEndNobodyTold(t *testing.T) {
	h := hubkit.New(t, Instance)
	tree := files.NewFake(files.Rules{Owners: files.Owners{"se.yaml": "settings"}})
	set := func(text string) { _ = tree.Seed("se.yaml", []byte(text)) }
	set("project: {name: x}\n")
	b := Bridge{Calls: &Calls{}, At: func(cwd string) (Place, bool) {
		if cwd == "/w" {
			return Place{Top: "/w", Files: files.NewFake(files.Rules{})}, true
		}
		return Place{Top: "/w/p", Hub: h.Hub(), Files: tree}, true
	}}
	post := func(event, cwd, id string) string {
		body, _ := json.Marshal(map[string]any{"hook_event_name": event, "session_id": "s-1", "cwd": cwd, "tool_use_id": id, "tool_name": "Bash", "tool_input": map[string]any{"command": "make x"}})
		return string(b.Route("claude", body, noHeader))
	}
	expect := func(act, person string) {
		ask, _ := json.Marshal(map[string]any{"act": act})
		if act == "" {
			ask = nil
		}
		h.Script(hubkit.Call{Name: "sentinel/check", Ask: ask, Reply: reply(&msg.Verdict{Allow: true, Rule: "settings.files", Cause: person, Reason: "r", Person: person})})
	}
	expect("", "")
	post("PreToolUse", "/w/p", "1")
	expect(sentinel.After, "SE put it back")
	if got := post("PostToolUse", "/w", "1"); !strings.Contains(got, `"systemMessage":"SE put it back"`) {
		t.Errorf("an end in another folder: %s", got)
	}
	if got := post("UserPromptSubmit", "/w/p", ""); strings.Contains(got, "SE put") {
		t.Errorf("a prompt after a call that ended: %s", got)
	}
	expect("", "")
	post("PreToolUse", "/w/p", "2")
	expect(sentinel.Unended, "look at it")
	if got := post("UserPromptSubmit", "/w/p", ""); !strings.Contains(got, "look at it") || !json.Valid([]byte(got)) {
		t.Errorf("a prompt after a call with no end: %s", got)
	}
	expect("", "")
	post("PreToolUse", "/w/p", "3")
	set("tool: x\n")
	expect(sentinel.Open, "SE put it back")
	if got := post("PreToolUse", "/w/p", "4"); !strings.Contains(got, "SE put it back") {
		t.Errorf("a call after the project lost its mark: %s", got)
	}
	h.Done()
}
