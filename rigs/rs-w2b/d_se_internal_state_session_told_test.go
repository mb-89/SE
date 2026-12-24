diff --git a/se/internal/state/told_test.go b/se/internal/state/session/told_test.go
similarity index 62%
rename from se/internal/state/told_test.go
rename to se/internal/state/session/told_test.go
index f4d902c0f..188c1d6ea 100644
--- a/se/internal/state/told_test.go
+++ b/se/internal/state/session/told_test.go

-package state
+package session
 
 import (
 	"fmt"

 
 	"se/internal/io/harness"
 	"se/internal/settings"
+	"se/internal/state"
 	"se/internal/testkit/hubkit"
+	wstate "se/internal/work/state"
 )
 
 // What SE tells a person or an agent that lost its context. se test --mutate found that no test saw these parts: the
 // code could leave each one out.
 
-// A push to dev names the chat settings that differ from their defaults, sorted: the commit says under which rules it
-// was checked (F11). The project's settings and those at their default are no chat settings.
-func TestChatSettingsInForce(t *testing.T) {
-	x, tree, _ := project(t, "work")
-	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-035.level: warning\nlearn.retro_every: 7\n"))
-	for chat, want := range map[string][]string{"c1": {"learn.retro_every=7", "rule.chk-035.level=warning"}, "c2": nil, "": nil} {
-		if got, err := ChatSettings(x, schema, chat); err != nil || !slices.Equal(got, want) {
-			t.Errorf("chat %q: %q %v; want %q", chat, got, err, want)
-		}
-	}
-	_ = tree.Seed(".se/sessions/c1.yaml", []byte("[broken\n"))
-	if _, err := ChatSettings(x, schema, "c1"); err == nil {
-		t.Error("a chat file that does not read gives no error: the push would name no setting")
-	}
-}
-
 // se state and the note after a clear name each open step with its files, what is done, and what is next.
 func TestStateAndHandoverNameWhatIsOpen(t *testing.T) {
-	model := []Step{{ID: "1.1", Name: "Goals"}, {ID: "1.2", Name: "Stories"}, {ID: "2.1", Name: "Context"}}
-	s := Status{Model: model, Done: []string{"1.1", "1.2"}, Green: []string{"1.1"}, OutOfDate: []string{"1.2"}, Open: []string{"1.2"},
-		Changed: map[string][]string{"1.2": {"ch1/a.md", "ch1/b.md"}}, Next: &model[2], Local: "not pushed: 2 commits"}
+	model := []state.Step{{Step: wstate.Step{ID: "1.1"}, Name: "Goals"}, {Step: wstate.Step{ID: "1.2"}, Name: "Stories"}, {Step: wstate.Step{ID: "2.1"}, Name: "Context"}}
+	s := Status{Model: model, States: wstate.States{Done: []string{"1.1", "1.2"}, Green: []string{"1.1"}, OutOfDate: []string{"1.2"}, Open: []string{"1.2"},
+		Changed: map[string][]string{"1.2": {"ch1/a.md", "ch1/b.md"}}}, Next: &model[2], Local: "not pushed: 2 commits"}
 	want := []string{"green: 1.1; out of date: 1.2; open: 1.2; next: 2.1 Context", "not pushed: 2 commits",
 		"1.2 changed after its last checkpoint: ch1/a.md, ch1/b.md"}
 	if got := s.Lines(); !slices.Equal(got, want) {

 	}
 }
 
-// The core reads project.name at the top of se.yaml, a module's key below its module (MOD1.13): a key of a module at the
-// top does not apply.
-func TestEachKeyIsReadAtItsPlace(t *testing.T) {
-	s := NewSchema(map[string]any{"project.name": "", "tests.quiet": 5, "rule.prc-016.level": "block"})
-	x, tree, _ := project(t, "work")
-	_ = tree.Seed("se.yaml", []byte("project.name: rig\ncomponents: {se: {config: {sentinel: {tests.quiet: 9}, process: {rule.prc-016.level: {value: warning, why: because}}}}}\n"))
-	in := Read(x, s, "")
-	for k, want := range map[string]any{"project.name": "rig", "tests.quiet": 9, "rule.prc-016.level": "warning"} {
-		if v, err := in.Get(k); err != nil || v.Value != want {
-			t.Errorf("%s: %+v %v; want %v", k, v, err, want)
-		}
-	}
-	_ = tree.Seed("se.yaml", []byte("project.name: rig\ntests.quiet: 9\n")) // a module's key at the top does not apply
-	if v, _ := Read(x, s, "").Get("tests.quiet"); v.Value != 5 {
-		t.Errorf("tests.quiet at the top applies: %+v", v)
-	}
-	if v, _ := Read(x, s, "").Get("project.name"); v.Value != "rig" {
-		t.Errorf("project.name at the top does not apply: %+v", v)
-	}
-}
-
 // blocked is the entry that Claude Code 2.1.357 writes for a line that a hook of SE answered: no message of the user, but a
 // notice of the system with the answer and the line. event is the hook.
 func blocked(event, answer, line string) string {

 //
 // serves: F11.b
 func TestATypedSettingOutlastsTheMachine(t *testing.T) {
-	schema := NewSchema(schema, map[string]any{"rule.chk-122.level": "block"})
+	schema := state.NewSchema(schema, map[string]any{"rule.chk-122.level": "block"})
 	const fits = "learn.retro_every = 9 (session, person)"
 	h := hubkit.New(t, settings.ModuleName)
 	for name, c := range map[string]struct {
 		log  []string
-		want map[string]Value
+		want map[string]state.Value
 	}{
-		"/se:cfg set": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9")}, map[string]Value{"learn.retro_every": {9, "chat"}}},
+		"/se:cfg set": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9")}, map[string]state.Value{"learn.retro_every": {Value: 9, Scope: "chat"}}},
 		"with a reason of several words": {[]string{blocked("UserPromptExpansion", "rule.chk-035.level = warning", `/se:cfg set --why "not in this chat" rule.chk-035.level warning`)},
-			map[string]Value{"rule.chk-035.level": {"warning", "chat"}}},
+			map[string]state.Value{"rule.chk-035.level": {Value: "warning", Scope: "chat"}}},
 		"the last one holds": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9"),
-			blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 4")}, map[string]Value{"learn.retro_every": {4, "chat"}}},
-		"for this session, in a short word":   {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --session")}, map[string]Value{"learn.retro_every": {9, "chat"}}},
-		"for this session, before the key":    {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set --session learn.retro_every 9")}, map[string]Value{"learn.retro_every": {9, "chat"}}},
-		"with quotes and a reason in the way": {[]string{blocked("UserPromptExpansion", fits, `/se:cfg  set 'learn.retro_every' "9" --why "a b" --scope session`)}, map[string]Value{"learn.retro_every": {9, "chat"}}},
-		"with a word that SE corrected":       {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --Scope Session")}, map[string]Value{"learn.retro_every": {9, "chat"}}},
+			blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 4")}, map[string]state.Value{"learn.retro_every": {Value: 4, Scope: "chat"}}},
+		"for this session, in a short word":   {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --session")}, map[string]state.Value{"learn.retro_every": {Value: 9, Scope: "chat"}}},
+		"for this session, before the key":    {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set --session learn.retro_every 9")}, map[string]state.Value{"learn.retro_every": {Value: 9, Scope: "chat"}}},
+		"with quotes and a reason in the way": {[]string{blocked("UserPromptExpansion", fits, `/se:cfg  set 'learn.retro_every' "9" --why "a b" --scope session`)}, map[string]state.Value{"learn.retro_every": {Value: 9, Scope: "chat"}}},
+		"with a word that SE corrected":       {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --Scope Session")}, map[string]state.Value{"learn.retro_every": {Value: 9, Scope: "chat"}}},
 		"a rule that is on again": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set rule.chk-122.level off --why x"),
-			blocked("UserPromptExpansion", fits, "/se:cfg set rule.chk-122.level block --session --why y")}, map[string]Value{"rule.chk-122.level": {"block", "chat"}}},
-		"a pattern": {[]string{blocked("UserPromptExpansion", "two settings", "/se:cfg set learn.retro_* 6 --batch")}, map[string]Value{"learn.retro_every": {6, "chat"}}},
+			blocked("UserPromptExpansion", fits, "/se:cfg set rule.chk-122.level block --session --why y")}, map[string]state.Value{"rule.chk-122.level": {Value: "block", Scope: "chat"}}},
+		"a pattern": {[]string{blocked("UserPromptExpansion", "two settings", "/se:cfg set learn.retro_* 6 --batch")}, map[string]state.Value{"learn.retro_every": {Value: 6, Scope: "chat"}}},
 		"taken back": {[]string{blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9"), blocked("UserPromptExpansion", fits, "/se:cfg set rule.chk-035.level warning"),
-			blocked("UserPromptExpansion", "back", "/se:cfg reset learn.retro_every")}, map[string]Value{"learn.retro_every": {20, "default"}, "rule.chk-035.level": {"warning", "chat"}}},
+			blocked("UserPromptExpansion", "back", "/se:cfg reset learn.retro_every")}, map[string]state.Value{"learn.retro_every": {Value: 20, Scope: "default"}, "rule.chk-035.level": {Value: "warning", Scope: "chat"}}},
 		"the command of before": {[]string{blocked("UserPromptSubmit", fits, "/se-config set learn.retro_every 9"),
-			`{"type":"user","message":{"role":"user","content":"/se-config set learn.retro_every 9"}}`}, map[string]Value{"learn.retro_every": {20, "default"}}},
+			`{"type":"user","message":{"role":"user","content":"/se-config set learn.retro_every 9"}}`}, map[string]state.Value{"learn.retro_every": {Value: 20, Scope: "default"}}},
 		"no change": {[]string{
 			blocked("UserPromptExpansion", "se: refused: set-012: no", "/se:cfg set learn.retro_every 9"),
 			blocked("UserPromptExpansion", fits, "/se:cfg set learn.retro_every 9 --project --why r"),

 			`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","content":"UserPromptExpansion operation blocked by hook:\nx\n\nOriginal prompt: /se:cfg set learn.retro_every 9"}]}}`,
 			blocked("UserPromptExpansion", "k = v (project: r\n\nOriginal prompt: /se:cfg set learn.retro_every 9 --why \"z)", "/se:cfg get k"),
 			blocked("UserPromptSubmit", "x", "look at this:\n\nOriginal prompt: /se:cfg set learn.retro_every 9"),
-		}, map[string]Value{"learn.retro_every": {20, "default"}}},
+		}, map[string]state.Value{"learn.retro_every": {Value: 20, Scope: "default"}}},
 	} {
 		x, _, _ := project(t, "work")
 		x.Harness.(*harness.Fake).Chats["c1"] = c.log

 		if lost, err := Restored(x, "c1", settings.Replay); lost != "" || err != nil {
 			t.Errorf("%s: %q %v", name, lost, err)
 		}
-		in := Read(x, schema, "c1")
+		in := state.Read(x, schema, "c1")
 		for k, want := range c.want {
 			if v, err := in.Get(k); err != nil || v != want {
 				t.Errorf("%s: %s is %+v %v; want %+v", name, k, v, err, want)
