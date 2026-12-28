package state

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/io/harness"
	st "se/internal/settings"
)

// What SE tells a person or an agent that lost its context. se test --mutate found that no test saw these parts: the
// code could leave each one out.

// A setting that the person took back stays taken back when the chat file is built again from the transcript.
func TestResetIsRebuiltToo(t *testing.T) {
	x, _, _ := project(t, "work")
	user := func(text string) string {
		return `{"type":"user","sessionId":"c1","message":{"role":"user","content":` + strconv.Quote(text) + `}}`
	}
	x.Harness.(*harness.Fake).Chats["c1"] = []string{
		user("/se-config set learn.retro_every 7"),
		user("/se-config set rule.chk-035.level warning"),
		user("/se-config reset rule.chk-035.level"),
	}
	Start(x, schema, startEvent("resume"))
	in := Read(x, schema, "c1")
	if v, err := in.Get("rule.chk-035.level"); err != nil || v != (Value{"error", "default"}) {
		t.Errorf("the reset key: %+v %v; want the default again", v, err)
	}
	if v, err := in.Get("learn.retro_every"); err != nil || v != (Value{7, "chat"}) {
		t.Errorf("the key that stays: %+v %v", v, err)
	}
}

// A push to dev names the chat settings that differ from their defaults, sorted: the commit says under which rules it
// was checked (F11). The project's settings and those at their default are no chat settings.
func TestChatSettingsInForce(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-035.level: warning\nlearn.retro_every: 7\n"))
	for chat, want := range map[string][]string{"c1": {"learn.retro_every=7", "rule.chk-035.level=warning"}, "c2": nil, "": nil} {
		if got, _, err := ChatSettings(x, schema, chat); err != nil || !slices.Equal(got, want) {
			t.Errorf("chat %q: %q %v; want %q", chat, got, err, want)
		}
	}
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("[broken\n"))
	if _, _, err := ChatSettings(x, schema, "c1"); err == nil {
		t.Error("a chat file that does not read gives no error: the push would name no setting")
	}
}

// se state and the note after a clear name each open step with its files, what is done, and what is next.
func TestStateAndHandoverNameWhatIsOpen(t *testing.T) {
	model := []Step{{ID: "1.1", Name: "Goals"}, {ID: "1.2", Name: "Stories"}, {ID: "2.1", Name: "Context"}}
	s := Status{Model: model, Done: []string{"1.1", "1.2"}, Green: []string{"1.1"}, OutOfDate: []string{"1.2"}, Open: []string{"1.2"},
		Changed: map[string][]string{"1.2": {"ch1/a.md", "ch1/b.md"}}, Next: &model[2], Local: "not pushed: 2 commits"}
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

// The core reads project.name at the top of se.yaml, a module's key below its module (MOD1.13): each is written where
// it is read, so a set takes effect.
func TestEachKeyIsWrittenWhereItIsRead(t *testing.T) {
	s := NewSchema(map[string]any{"project.name": "", "tests.quiet": 5, "guard.git.force-push": "block"})
	b := []byte("# mine\n")
	for _, kv := range [][2]string{{"project.name", "rig"}, {"tests.quiet", "9"}, {"guard.git.force-push", "warn"}} {
		var err error
		if b, err = s.setProject(b, kv[0], s.node(kv[0], kv[1], "because")); err != nil {
			t.Fatal(err)
		}
	}
	got, probs := st.ParseProject(b)
	if len(probs) > 0 || got["project.name"].Module != "" || got["tests.quiet"].Module != "checks" || got["guard.git.force-push"].Module == "" {
		t.Fatalf("%+v %v in\n%s", got, probs, b)
	}
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", b)
	in := Read(x, s, "")
	for k, want := range map[string]any{"project.name": "rig", "tests.quiet": 9, "guard.git.force-push": "warn"} {
		if v, err := in.Get(k); err != nil || v.Value != want {
			t.Errorf("%s: %+v %v; want %v", k, v, err, want)
		}
	}
	_ = tree.Seed("se.yaml", []byte("project.name: rig\ntests.quiet: 9\n")) // a module's key at the top does not apply
	if v, _ := Read(x, s, "").Get("tests.quiet"); v.Value != 5 {
		t.Errorf("tests.quiet at the top applies: %+v", v)
	}
	if v, _ := Read(x, s, "").Get("project.name"); v.Value != "rig" {
		t.Errorf("project.name at the top does not apply: %+v", v)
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
// /se:cfg set, or /se-config of an older SE, and the hook of SE answered it.
//
// serves: F11.b
func TestATypedSettingOutlastsTheMachine(t *testing.T) {
	schema := NewSchema(schema, map[string]any{"guard.files.outside": "block"})
	const fits = "learn.retro_every = 9 (session, person)"
	for name, c := range map[string]struct {
		log  []string
		want map[string]Value
	}{
		"/se:cfg set": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9")}, map[string]Value{"learn.retro_every": {9, "chat"}}},
		"with a reason of several words": {[]string{blocked("UserPromptExpansion", "rule.chk-035.level = warning", `/se:cfg set --why "not in this chat" rule.chk-035.level warning`)},
			map[string]Value{"rule.chk-035.level": {"warning", "chat"}}},
		"the last one holds": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9"),
			blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 4")}, map[string]Value{"learn.retro_every": {4, "chat"}}},
		"for this session, in a short word":   {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --session")}, map[string]Value{"learn.retro_every": {9, "chat"}}},
		"for this session, before the key":    {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set --session learn.retro_every 9")}, map[string]Value{"learn.retro_every": {9, "chat"}}},
		"with quotes and a reason in the way": {[]string{blocked("UserPromptExpansion", fits, `/se:cfg  set 'learn.retro_every' "9" --why "a b" --scope session`)}, map[string]Value{"learn.retro_every": {9, "chat"}}},
		"with a word that SE corrected":       {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --Scope Session")}, map[string]Value{"learn.retro_every": {9, "chat"}}},
		"a guard that is on again": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set guard.files.outside off --why x"),
			blocked("UserPromptExpansion", fits, "/se:cfg set guard.files.outside block --session")}, map[string]Value{"guard.files.outside": {"block", "chat"}}},
		"a pattern":  {[]string{blocked("UserPromptExpansion", "two settings", "/se:cfg set learn.retro_* 6 --batch")}, map[string]Value{"learn.retro_every": {6, "chat"}}},
		"/se-config": {[]string{blocked("UserPromptSubmit", fits, "/se-config set learn.retro_every 9")}, map[string]Value{"learn.retro_every": {9, "chat"}}},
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
			blocked("UserPromptSubmit", "x", "look at this:\n\nOriginal prompt: /se:cfg set learn.retro_every 9"),
		}, map[string]Value{"learn.retro_every": {20, "default"}}},
	} {
		x, _, _ := project(t, "work")
		x.Harness.(*harness.Fake).Chats["c1"] = c.log
		if a := Start(x, schema, startEvent("resume")); len(a.Warnings) > 0 {
			t.Errorf("%s: %+v", name, a)
		}
		in := Read(x, schema, "c1")
		for k, want := range c.want {
			if v, err := in.Get(k); err != nil || v != want {
				t.Errorf("%s: %s is %+v %v; want %+v", name, k, v, err, want)
			}
		}
	}
}
