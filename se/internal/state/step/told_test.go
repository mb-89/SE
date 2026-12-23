package step

import (
	"slices"
	"strings"
	"testing"

	"se/internal/state"
	wstate "se/internal/work/state"
)

// What SE tells a person or an agent that lost its context. se test --mutate found that no test saw these parts: the
// code could leave each one out.

// A push to dev names the chat settings that differ from their defaults, sorted: the commit says under which rules it
// was checked (F11). The project's settings and those at their default are no chat settings.
func TestChatSettingsInForce(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-035.level: warning\nlearn.retro_every: 7\n"))
	for chat, want := range map[string][]string{"c1": {"learn.retro_every=7", "rule.chk-035.level=warning"}, "c2": nil, "": nil} {
		if got, err := state.ChatSettings(x, schema, chat); err != nil || !slices.Equal(got, want) {
			t.Errorf("chat %q: %q %v; want %q", chat, got, err, want)
		}
	}
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("[broken\n"))
	if _, err := state.ChatSettings(x, schema, "c1"); err == nil {
		t.Error("a chat file that does not read gives no error: the push would name no setting")
	}
}

// se state names each open step with its files, what is done, and what is next.
func TestStateNamesWhatIsOpen(t *testing.T) {
	model := []state.Step{{ID: "1.1", Name: "Goals"}, {ID: "1.2", Name: "Stories"}, {ID: "2.1", Name: "Context"}}
	s := state.Status{Model: model, States: wstate.States{Done: []string{"1.1", "1.2"}, Green: []string{"1.1"}, OutOfDate: []string{"1.2"}, Open: []string{"1.2"},
		Changed: map[string][]string{"1.2": {"ch1/a.md", "ch1/b.md"}}}, Next: &model[2], Local: "not pushed: 2 commits"}
	want := []string{"green: 1.1; out of date: 1.2; open: 1.2; next: 2.1 Context", "not pushed: 2 commits",
		"1.2 changed after its last checkpoint: ch1/a.md, ch1/b.md"}
	if got := s.Lines(); !slices.Equal(got, want) {
		t.Errorf("se state:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The core reads project.name at the top of se.yaml, a module's key below its module (MOD1.13).
func TestEachKeyIsReadAtItsPlace(t *testing.T) {
	s := state.NewSchema(map[string]any{"project.name": "", "tests.quiet": 5, "guard.git.force-push": "block"})
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("project.name: rig\ncomponents: {se: {config: {checks: {tests.quiet: 9}, process: {guard.git.force-push: {value: warn, why: r}}}}}\n"))
	in := state.Read(x, s, "")
	for k, want := range map[string]any{"project.name": "rig", "tests.quiet": 9, "guard.git.force-push": "warn"} {
		if v, err := in.Get(k); err != nil || v.Value != want {
			t.Errorf("%s: %+v %v; want %v", k, v, err, want)
		}
	}
	_ = tree.Seed("se.yaml", []byte("project.name: rig\ntests.quiet: 9\n")) // a module's key at the top does not apply
	if v, _ := state.Read(x, s, "").Get("tests.quiet"); v.Value != 5 {
		t.Errorf("tests.quiet at the top applies: %+v", v)
	}
	if v, _ := state.Read(x, s, "").Get("project.name"); v.Value != "rig" {
		t.Errorf("project.name at the top does not apply: %+v", v)
	}
}
