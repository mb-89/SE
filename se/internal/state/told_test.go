package state

import (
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
		if b, err = s.setProject(b, kv[0], kv[1], "because"); err != nil {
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
