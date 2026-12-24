diff --git a/se/internal/state/config_test.go b/se/internal/state/session/config_test.go
similarity index 69%
rename from se/internal/state/config_test.go
rename to se/internal/state/session/config_test.go
index d78bd7d36..f0e2bb1c3 100644
--- a/se/internal/state/config_test.go
+++ b/se/internal/state/session/config_test.go

-package state
+package session
 
 import (
 	"errors"
 	"se/internal/testkit/fivesteps"
-	"slices"
 	"strings"
 	"testing"
 	"time"
 
 	"se/internal/cli"
+	"se/internal/install"
 	sio "se/internal/io"
 	"se/internal/io/clock"
 	"se/internal/io/files"

 	"se/internal/io/releases"
 	"se/internal/io/vcs"
 	"se/internal/resolve"
+	"se/internal/state"
 )
 
 // schema is the key schema of the tests.
-var schema = Schema{"rule.chk-031.level": "error", "rule.chk-035.level": "error", "learn.retro_every": 20}
+var schema = state.Schema{"rule.chk-031.level": "error", "rule.chk-035.level": "error", "learn.retro_every": 20}
 
 // project is an SE project whose se.yaml at HEAD sets rule.chk-031.level, on the branch.
 func project(t *testing.T, branch string) (sio.IO, *files.Fake, *vcs.Fake) {

 	_ = tree.Seed("se.yaml", []byte("project: {se: "+releases.This()+"}\n"))
 	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
 	for _, src := range []string{"startup", "resume"} {
-		a := Start(x, schema, startEvent(src))
+		a := Start(x, schema, startEvent(src), install.Verify, install.TestedOn())
 		if a.Kind != cli.Done || a.Result != "" || len(a.Warnings) > 0 {
 			t.Errorf("%s: got %+v; want done with no text", src, a)
 		}

 	}
 	_ = tree.Seed(stepsFile, []byte("no process"))
 	for _, src := range []string{"startup", "resume", "compact"} { // each start says that the process cannot be read
-		if a := Start(x, schema, startEvent(src)); a.Kind != cli.Done || len(a.Warnings) != 1 {
+		if a := Start(x, schema, startEvent(src), install.Verify, install.TestedOn()); a.Kind != cli.Done || len(a.Warnings) != 1 {
 			t.Errorf("%s with a broken process: got %+v; want one warning", src, a)
 		}
 	}

 		x, tree, g := project(t, "main")
 		_ = tree.Seed("se.yaml", []byte("{}\n"))
 		_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
-		if a := Start(x, schema, startEvent(src)); strings.Contains(a.Result, "default branch") {
+		if a := Start(x, schema, startEvent(src), install.Verify, install.TestedOn()); strings.Contains(a.Result, "default branch") {
 			t.Errorf("%s with no remote: %q", src, a.Result)
 		}
 		if err := g.AddRemote("origin", "/o"); err != nil {
 			t.Fatal(err)
 		}
 		const want = "main is the default branch; only se push writes it: before the first commit, switch to a work branch (git checkout -b <name>)"
-		if a := Start(x, schema, startEvent(src)); !strings.Contains(a.Result, want) {
+		if a := Start(x, schema, startEvent(src), install.Verify, install.TestedOn()); !strings.Contains(a.Result, want) {
 			t.Errorf("%s on main: %q; want %q", src, a.Result, want)
 		}
 		if err := g.CheckoutNew("work"); err != nil {
 			t.Fatal(err)
 		}
-		if a := Start(x, schema, startEvent(src)); strings.Contains(a.Result, "default branch") {
+		if a := Start(x, schema, startEvent(src), install.Verify, install.TestedOn()); strings.Contains(a.Result, "default branch") {
 			t.Errorf("%s on a work branch: %q", src, a.Result)
 		}
 	}

 	_ = tree.Seed("se.yaml", []byte("project: {se: "+releases.This()+"}\n"))
 	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
 	for _, src := range []string{"compact", "clear"} {
-		a := Start(x, schema, startEvent(src))
+		a := Start(x, schema, startEvent(src), install.Verify, install.TestedOn())
 		if a.Kind != cli.Done || a.Result != "no steps done; to do: kickoff, 6.1-6.3; next: kickoff" {
 			t.Errorf("%s: got %+v; want the state line only", src, a)
 		}

 // repository. A chat that goes on has the rules, and an empty repository has none.
 func TestStartInAForeignProject(t *testing.T) {
 	own, _, _ := project(t, "work")
-	if a := Start(own, schema, startEvent("startup")); strings.Contains(a.Result, "house rules") || strings.Contains(a.Result, "source vault") {
+	if a := Start(own, schema, startEvent("startup"), install.Verify, install.TestedOn()); strings.Contains(a.Result, "house rules") || strings.Contains(a.Result, "source vault") {
 		t.Fatalf("an SE project gets the rules of a foreign one: %+v", a)
 	}
 	x, tree, _ := project(t, "work")

 	const mode = "mode: foreign project: SE follows the house rules and writes nothing of its own here"
 	want := mode + "\nse new makes it an SE project, when the person wants that"
 	for _, src := range []string{"startup", "clear", "compact"} {
-		if a := Start(x, schema, startEvent(src)); a.Kind != cli.Done || len(a.Warnings) > 0 ||
+		if a := Start(x, schema, startEvent(src), install.Verify, install.TestedOn()); a.Kind != cli.Done || len(a.Warnings) > 0 ||
 			!strings.HasPrefix(a.Result, want+"\nThis project is foreign. Its house rules come first, over SE's guidance.\nRead and follow AGENTS.md.\n") {
 			t.Fatalf("%s: got %+v, want %q and the house rules", src, a, want)
 		}
 	}
-	if a := Start(x, schema, startEvent("resume")); a.Result != want {
+	if a := Start(x, schema, startEvent("resume"), install.Verify, install.TestedOn()); a.Result != want {
 		t.Fatalf("a chat that goes on: got %+v, want %q", a, want)
 	}
 	empty, bare, _ := project(t, "work")
 	bare.Delete("se.yaml")
 	bare.Delete(fivesteps.Path)
 	want = mode + "\nnext: se new (makes it an SE project)" // no rules are there that a step leads away from
-	if a := Start(empty, schema, startEvent("startup")); a.Result != want {
+	if a := Start(empty, schema, startEvent("startup"), install.Verify, install.TestedOn()); a.Result != want {
 		t.Fatalf("an empty repository: got %+v, want %q", a, want)
 	}
 	x.VCS = unread{x.VCS}
-	if a := Start(x, schema, startEvent("startup")); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "git broke") ||
+	if a := Start(x, schema, startEvent("startup"), install.Verify, install.TestedOn()); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "git broke") ||
 		!strings.Contains(a.Result, "AGENTS.md") {
 		t.Fatalf("a history that does not read: got %+v, want the other rules and a warning", a)
 	}

 	}
 	x.VCS = vcs.NewFake(tree)
 	want = "mode: no project here yet: not a Git repository. What the person wants to build is a new project: SE's process counts, and it begins with your questions\nnext: se new <name> (starts an SE project here when the folder is empty, else in a new folder)"
-	if a := Start(x, schema, startEvent("startup")); a.Result != want {
+	if a := Start(x, schema, startEvent("startup"), install.Verify, install.TestedOn()); a.Result != want {
 		t.Fatalf("no repository: %+v", a)
 	}
 	// A folder above the checkouts, as a session with several repositories starts.

 		_ = tree.Seed("plain/README.md", nil)
 		_ = tree.Seed(".hidden/.flow/flow.html", nil)
 		_ = tree.Seed(c.add+"/.flow/flow.html", nil)
-		a := Start(x, schema, startEvent("startup"))
+		a := Start(x, schema, startEvent("startup"), install.Verify, install.TestedOn())
 		if !strings.Contains(a.Result, "checkouts in this folder: "+c.names+"\n") || !strings.Contains(a.Result, "run node "+c.run+"/.flow/flow.html how dispatcher in the shell") ||
 			strings.Contains(a.Result, "se new") {
 			t.Fatalf("above %s: %q", c.names, a.Result)

 	if err := tree.Seed("/h/.se/apm.lock", []byte(`{"format": "apm-lock/1", "se": "1.2.3", "components": {}, "files": {"bin/se": "00"}}`)); err != nil {
 		t.Fatal(err)
 	}
-	a := Start(x, schema, startEvent("startup"))
+	a := Start(x, schema, startEvent("startup"), install.Verify, install.TestedOn())
 	want := "critical: installed SE differs from its lockfile (bin/se); remedy: RUNME setup repair"
 	if a.Kind != cli.Done || a.Result != want {
 		t.Fatalf("got %q; want %q", a.Result, want)

 func TestStartLogsTheHarnessVersion(t *testing.T) {
 	x, tree, _ := project(t, "work")
 	x.Env = map[string]string{"CLAUDE_CODE_VERSION": "9.9.9"}
-	Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"})
+	Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"}, install.Verify, install.TestedOn())
 	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "harness=claude\tharness_version=unknown") {
 		t.Fatalf("no transcript: op log %q", b)
 	}
 	x.Harness.(*harness.Fake).Chats["c1"] = []string{`{"type":"user","version":"2.1.3"}`}
-	Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"})
+	Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"}, install.Verify, install.TestedOn())
 	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "harness=claude\tharness_version=2.1.3") {
 		t.Fatalf("op log %q", b)
 	}

 func TestStartLeavesOutTheProjectsName(t *testing.T) {
 	x, tree, _ := project(t, "work")
 	_ = tree.Seed("se.yaml", []byte("project:\n  name: SE\n  se: "+releases.This()+"\n"))
-	s := NewSchema(schema, map[string]any{"project.name": "", "project.se": ""})
-	if a := Start(x, s, startEvent("startup")); a.Result != "" {
+	s := state.NewSchema(schema, map[string]any{"project.name": "", "project.se": ""})
+	if a := Start(x, s, startEvent("startup"), install.Verify, install.TestedOn()); a.Result != "" {
 		t.Errorf("got %q; want no text", a.Result)
 	}
 }
-
-// T3 (MOD1.13) on the reader of this package: a module's key at the top of se.yaml does not apply.
-func TestOldPlaceNotRead(t *testing.T) {
-	x, tree, _ := project(t, "work")
-	_ = tree.Seed("se.yaml", []byte("release.branch: old\n"))
-	s := NewSchema(schema, Schema{"release.branch": "release"})
-	if v, _ := Read(x, s, "").Get("release.branch"); v.Value != "release" {
-		t.Errorf("read %v; want the default release", v.Value)
-	}
-}
-
-// A rule away from its default needs a reason, in the chat and in the project: the owner of settings/effective applies none without
-// it (settings.take), so this reader applies none either. The two give one value.
-func TestALevelNeedsItsReason(t *testing.T) {
-	x, tree, _ := project(t, "work")
-	schema := NewSchema(schema, map[string]any{"rule.chk-122.level": "block"})
-	_ = tree.Seed("se.yaml", []byte("components: {se: {config: {process: {rule.chk-122.level: {value: warning, why: r}}}}}\n"))
-	_ = tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-122.level: \"off\"\n"))
-	if v, err := Read(x, schema, "c1").Get("rule.chk-122.level"); v.Value != "warning" || err == nil {
-		t.Errorf("a value with no reason: %+v %v; want the project's, and an error", v, err)
-	}
-}
-
-// Finding 5 of the wave 5 review, on YAML since ST1.5: se.yaml is read by ST1.1's reader: quoted keys, the long form and nested maps
-// count. A file that is no YAML map has no keys, and the error names the cause.
-func TestSettingsAreYAML(t *testing.T) {
-	x, tree, _ := project(t, "work")
-	_ = tree.Seed("se.yaml", []byte("'rule':\n  chk-031.level: info\n  chk-035:\n    level: {value: warning, why: old book}\n"))
-	for key, want := range map[string]string{"rule.chk-031.level": "info", "rule.chk-035.level": "warning"} {
-		if v, err := Read(x, schema, "").Get(key); err != nil || v != (Value{want, "project"}) {
-			t.Errorf("%s: %+v %v, want %s", key, v, err, want)
-		}
-	}
-	if got := OffDefault(x, schema); !slices.Equal(got, []string{"rule.chk-031.level = info (default error)", "rule.chk-035.level = warning (by the person: old book)"}) {
-		t.Errorf("a release names %q", got)
-	}
-	_ = tree.Seed("se.yaml", []byte("learn.retro_every: [\n"))
-	if _, err := Read(x, schema, "").Get("learn.retro_every"); err == nil || !strings.Contains(err.Error(), "se.yaml is no settings YAML") {
-		t.Errorf("a broken file: %v", err)
-	}
-}
