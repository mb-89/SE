diff --git a/se/internal/state/setting_test.go b/se/internal/state/setting_test.go
new file mode 100644
index 000000000..ba3bf9736
--- /dev/null
+++ b/se/internal/state/setting_test.go

+package state
+
+import (
+	"slices"
+	"strings"
+	"testing"
+
+	"se/internal/resolve"
+)
+
+// schema is the key schema of the tests.
+var schema = Schema{"rule.chk-031.level": "error", "rule.chk-035.level": "error", "learn.retro_every": 20}
+
+// T3 (ST1.5): the layers read se.yaml, nested and dotted keys; the chat file .se/sessions/<chat>.yaml beats it.
+func TestLayersReadSeYaml(t *testing.T) {
+	x, tree := project(t)
+	_ = tree.Seed("se.yaml", []byte("rule:\n  chk-035:\n    level: warning\ncomponents: {se: {config: {learn: {learn.retro_every: 10}}}}\n"))
+	in := Read(x, schema, "")
+	if v, err := in.Get("rule.chk-035.level"); err != nil || v != (Value{"warning", "project"}) {
+		t.Fatalf("nested: %+v %v", v, err)
+	}
+	if v, err := in.Get("learn.retro_every"); err != nil || v != (Value{10, "project"}) {
+		t.Fatalf("dotted: %+v %v", v, err)
+	}
+	_ = tree.Seed(".se/sessions/c1.yaml", []byte("learn.retro_every: 5\n"))
+	if v, err := Read(x, schema, "c1").Get("learn.retro_every"); err != nil || v != (Value{5, "chat"}) {
+		t.Fatalf("chat: %+v %v", v, err)
+	}
+}
+
+// T3 (MOD1.13) on the reader of this package: a module's key at the top of se.yaml does not apply.
+func TestOldPlaceNotRead(t *testing.T) {
+	x, tree := project(t)
+	_ = tree.Seed("se.yaml", []byte("release.branch: old\n"))
+	s := NewSchema(schema, Schema{"release.branch": "release"})
+	if v, _ := Read(x, s, "").Get("release.branch"); v.Value != "release" {
+		t.Errorf("read %v; want the default release", v.Value)
+	}
+}
+
+// A rule away from its default needs a reason, in the chat and in the project: the owner of settings/effective applies none without
+// it (settings.take), so this reader applies none either. The two give one value.
+func TestALevelNeedsItsReason(t *testing.T) {
+	x, tree := project(t)
+	schema := NewSchema(schema, map[string]any{"rule.chk-122.level": "block"})
+	_ = tree.Seed("se.yaml", []byte("components: {se: {config: {process: {rule.chk-122.level: {value: warning, why: r}}}}}\n"))
+	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-122.level: \"off\"\n"))
+	if v, err := Read(x, schema, "c1").Get("rule.chk-122.level"); v.Value != "warning" || err == nil {
+		t.Errorf("a value with no reason: %+v %v; want the project's, and an error", v, err)
+	}
+}
+
+// Finding 5 of the wave 5 review, on YAML since ST1.5: se.yaml is read by ST1.1's reader: quoted keys, the long form and nested maps
+// count. A file that is no YAML map has no keys, and the error names the cause.
+func TestSettingsAreYAML(t *testing.T) {
+	x, tree := project(t)
+	_ = tree.Seed("se.yaml", []byte("'rule':\n  chk-031.level: info\n  chk-035:\n    level: {value: warning, why: old book}\n"))
+	for key, want := range map[string]string{"rule.chk-031.level": "info", "rule.chk-035.level": "warning"} {
+		if v, err := Read(x, schema, "").Get(key); err != nil || v != (Value{want, "project"}) {
+			t.Errorf("%s: %+v %v, want %s", key, v, err, want)
+		}
+	}
+	if got := OffDefault(x, schema); !slices.Equal(got, []string{"rule.chk-031.level = info (default error)", "rule.chk-035.level = warning (by the person: old book)"}) {
+		t.Errorf("a release names %q", got)
+	}
+	_ = tree.Seed("se.yaml", []byte("learn.retro_every: [\n"))
+	if _, err := Read(x, schema, "").Get("learn.retro_every"); err == nil || !strings.Contains(err.Error(), "se.yaml is no settings YAML") {
+		t.Errorf("a broken file: %v", err)
+	}
+}
+
+// A push to dev names the chat settings that differ from their defaults, sorted: the commit says under which rules it
+// was checked (F11). The project's settings and those at their default are no chat settings.
+func TestChatSettingsInForce(t *testing.T) {
+	x, tree := project(t)
+	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-035.level: warning\nlearn.retro_every: 7\n"))
+	for chat, want := range map[string][]string{"c1": {"learn.retro_every=7", "rule.chk-035.level=warning"}, "c2": nil, "": nil} {
+		if got, err := ChatSettings(x, schema, chat); err != nil || !slices.Equal(got, want) {
+			t.Errorf("chat %q: %q %v; want %q", chat, got, err, want)
+		}
+	}
+	_ = tree.Seed(".se/sessions/c1.yaml", []byte("[broken\n"))
+	if _, err := ChatSettings(x, schema, "c1"); err == nil {
+		t.Error("a chat file that does not read gives no error: the push would name no setting")
+	}
+}
+
+// The core reads project.name at the top of se.yaml, a module's key below its module (MOD1.13): a key of a module at the
+// top does not apply.
+func TestEachKeyIsReadAtItsPlace(t *testing.T) {
+	s := NewSchema(map[string]any{"project.name": "", "tests.quiet": 5, "rule.prc-016.level": "block"})
+	x, tree := project(t)
+	_ = tree.Seed("se.yaml", []byte("project.name: rig\ncomponents: {se: {config: {sentinel: {tests.quiet: 9}, process: {rule.prc-016.level: {value: warning, why: because}}}}}\n"))
+	in := Read(x, s, "")
+	for k, want := range map[string]any{"project.name": "rig", "tests.quiet": 9, "rule.prc-016.level": "warning"} {
+		if v, err := in.Get(k); err != nil || v.Value != want {
+			t.Errorf("%s: %+v %v; want %v", k, v, err, want)
+		}
+	}
+	_ = tree.Seed("se.yaml", []byte("project.name: rig\ntests.quiet: 9\n")) // a module's key at the top does not apply
+	if v, _ := Read(x, s, "").Get("tests.quiet"); v.Value != 5 {
+		t.Errorf("tests.quiet at the top applies: %+v", v)
+	}
+	if v, _ := Read(x, s, "").Get("project.name"); v.Value != "rig" {
+		t.Errorf("project.name at the top does not apply: %+v", v)
+	}
+}
+
+// A key that one module declares for itself and another as one of the core is a module's key, whichever manifest comes last.
+func TestAKeyIsAModulesWhereOneManifestSaysSo(t *testing.T) {
+	own := &resolve.Manifest{Parameters: []resolve.Parameter{{Key: "k"}}}
+	core := &resolve.Manifest{Parameters: []resolve.Parameter{{Key: "k", Core: true}, {Key: "c", Core: true}}}
+	for _, ms := range [][]*resolve.Manifest{{own, core}, {core, own}} {
+		if keys := moduleKeys(ms); !keys["k"] || keys["c"] {
+			t.Errorf("%v", keys)
+		}
+	}
+}
+
+// Text gives the text in force: the chat's, and that of the layer below where a value does not count.
+func TestTextIsTheTextInForce(t *testing.T) {
+	x, tree := project(t)
+	_ = tree.Seed("se.yaml", []byte("rule.chk-031.level: info\n"))
+	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-031.level: warning\n"))
+	_ = tree.Seed(".se/sessions/c2.yaml", []byte("rule.chk-031.level: none\n"))
+	for chat, want := range map[string]string{"": "info", "c1": "warning", "c2": "info"} {
+		if got := Text(x, schema, chat, "rule.chk-031.level"); got != want {
+			t.Errorf("chat %q: %q, want %q", chat, got, want)
+		}
+	}
+	if got := Text(x, schema, "", "learn.retro_every"); got != "" {
+		t.Errorf("a number is no text: %q", got)
+	}
+}
