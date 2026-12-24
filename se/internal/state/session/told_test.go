package session

import (
	"fmt"
	"se/internal/state"
	wstate "se/internal/work/state"
	"slices"
	"strings"
	"testing"

	"se/internal/io/harness"
	"se/internal/settings"
	"se/internal/testkit/hubkit"
)

// What SE tells a person or an agent that lost its context. se test --mutate found that no test saw these parts: the
// code could leave each one out.

// se state and the note after a clear name each open step with its files, what is done, and what is next.
func TestStateAndHandoverNameWhatIsOpen(t *testing.T) {
	model := []state.Step{{Step: wstate.Step{ID: "1.1"}, Name: "Goals"}, {Step: wstate.Step{ID: "1.2"}, Name: "Stories"}, {Step: wstate.Step{ID: "2.1"}, Name: "Context"}}
	s := Status{Model: model, States: wstate.States{Done: []string{"1.1", "1.2"}, Green: []string{"1.1"}, OutOfDate: []string{"1.2"}, Open: []string{"1.2"},
		Changed: map[string][]string{"1.2": {"ch1/a.md", "ch1/b.md"}}}, Next: &model[2], Local: "not pushed: 2 commits"}
	want := []string{"green: 1.1; out of date: 1.2; open: 1.2; next: 2.1 Context", "not pushed: 2 commits",
		"1.2 changed after its last checkpoint: ch1/a.md, ch1/b.md"}
	if got := s.Lines(); !slices.Equal(got, want) {
		t.Errorf("se state:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got, want := handoverBody(s), "Open step: 1.2 (changed: ch1/a.md, ch1/b.md).\nDone: 1.1-1.2.\nNext: 2.1 Context."; got != want {
		t.Errorf("the note:\n%s\nwant\n%s", got, want)
	}
	s.Open, s.Next = nil, nil
	if got, want := handoverBody(s), "Open step: none.\nDone: 1.1-1.2.\nNext: none, the work is done."; got != want {
		t.Errorf("with nothing open:\n%s\nwant\n%s", got, want)
	}
}

// blocked is the entry that Claude Code 2.1.357 writes for a line that a hook of SE answered: no message of the user, but a
// notice of the system with the answer and the line. event is the hook.
func blocked(event, answer, line string) string {
	text := event + " operation blocked by hook:\n" + answer + "\n\nOriginal prompt: " + line
	return fmt.Sprintf(`{"parentUuid":null,"isSidechain":false,"type":"system","subtype":"informational","content":%q,"isMeta":false,"level":"warning",`+
		`"preventContinuation":true,"promptHookNotice":{"kind":"blocked","event":%q},"sessionId":"c1","version":"2.1.357"}`, text, event)
}

// F11.b: a chat setting stays after a restart of its machine, which has the transcript and no chat file. The person typed
// /se:cfg set, and the hook of SE answered it.
//
// serves: F11.b
func TestATypedSettingOutlastsTheMachine(t *testing.T) {
	schema := state.NewSchema(schema, map[string]any{"rule.chk-122.level": "block"})
	const fits = "learn.retro_every = 9 (session, person)"
	h := hubkit.New(t, settings.ModuleName)
	for name, c := range map[string]struct {
		log  []string
		want map[string]state.Value
	}{
		"/se:cfg set": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9")}, map[string]state.Value{"learn.retro_every": {Value: 9, Scope: "chat"}}},
		"with a reason of several words": {[]string{blocked("UserPromptExpansion", "rule.chk-035.level = warning", `/se:cfg set --why "not in this chat" rule.chk-035.level warning`)},
			map[string]state.Value{"rule.chk-035.level": {Value: "warning", Scope: "chat"}}},
		"the last one holds": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9"),
			blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 4")}, map[string]state.Value{"learn.retro_every": {Value: 4, Scope: "chat"}}},
		"for this session, in a short word":   {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --session")}, map[string]state.Value{"learn.retro_every": {Value: 9, Scope: "chat"}}},
		"for this session, before the key":    {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set --session learn.retro_every 9")}, map[string]state.Value{"learn.retro_every": {Value: 9, Scope: "chat"}}},
		"with quotes and a reason in the way": {[]string{blocked("UserPromptExpansion", fits, `/se:cfg  set 'learn.retro_every' "9" --why "a b" --scope session`)}, map[string]state.Value{"learn.retro_every": {Value: 9, Scope: "chat"}}},
		"with a word that SE corrected":       {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --Scope Session")}, map[string]state.Value{"learn.retro_every": {Value: 9, Scope: "chat"}}},
		"a rule that is on again": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set rule.chk-122.level off --why x"),
			blocked("UserPromptExpansion", fits, "/se:cfg set rule.chk-122.level block --session --why y")}, map[string]state.Value{"rule.chk-122.level": {Value: "block", Scope: "chat"}}},
		"a pattern": {[]string{blocked("UserPromptExpansion", "two settings", "/se:cfg set learn.retro_* 6 --batch")}, map[string]state.Value{"learn.retro_every": {Value: 6, Scope: "chat"}}},
		"taken back": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9"), blocked("UserPromptExpansion", fits, "/se:cfg set rule.chk-035.level warning"),
			blocked("UserPromptExpansion", "back", "/se:cfg reset learn.retro_every")}, map[string]state.Value{"learn.retro_every": {Value: 20, Scope: "default"}, "rule.chk-035.level": {Value: "warning", Scope: "chat"}}},
		"the command of before": {[]string{blocked("UserPromptSubmit", fits, "/se-config set learn.retro_every 9"),
			`{"type":"user","message":{"role":"user","content":"/se-config set learn.retro_every 9"}}`}, map[string]state.Value{"learn.retro_every": {Value: 20, Scope: "default"}}},
		"no change": {[]string{
			blocked("UserPromptExpansion", "se: refused: set-012: no", "/se:cfg set learn.retro_every 9"),
			blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --project --why r"),
			blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --scope project --why r"),
			blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --scope=project --why r"),
			blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --scope=session"), // the command refuses this form
			blocked("UserPromptExpansion", "usage", "/se:cfg set learn.retro_every 9 -h"),
			blocked("UserPromptExpansion", fits, "/se:cfg get learn.retro_every"),
			blocked("PreToolUse", fits, "/se:cfg set learn.retro_every 9"),
			`{"type":"user","message":{"role":"user","content":"/se:cfg set learn.retro_every 9"}}`, // no hook of SE ran
			`{"type":"assistant","message":{"role":"assistant","content":"/se:cfg set learn.retro_every 9"}}`,
			strings.Replace(blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9"), `"type":"system"`, `"type":"assistant"`, 1),
			`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","content":"UserPromptExpansion operation blocked by hook:\nx\n\nOriginal prompt: /se:cfg set learn.retro_every 9"}]}}`,
			blocked("UserPromptExpansion", "k = v (project: r\n\nOriginal prompt: /se:cfg set learn.retro_every 9 --why \"z)", "/se:cfg get k"),
			blocked("UserPromptSubmit", "x", "look at this:\n\nOriginal prompt: /se:cfg set learn.retro_every 9"),
		}, map[string]state.Value{"learn.retro_every": {Value: 20, Scope: "default"}}},
	} {
		x, _, _ := project(t, "work")
		x.Harness.(*harness.Fake).Chats["c1"] = c.log
		x.Hub = h.Hub()
		if lost, err := Restored(x, "c1", settings.Replay); lost != "" || err != nil {
			t.Errorf("%s: %q %v", name, lost, err)
		}
		in := state.Read(x, schema, "c1")
		for k, want := range c.want {
			if v, err := in.Get(k); err != nil || v != want {
				t.Errorf("%s: %s is %+v %v; want %+v", name, k, v, err, want)
			}
		}
	}
}
