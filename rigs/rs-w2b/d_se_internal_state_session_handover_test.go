diff --git a/se/internal/state/handover_test.go b/se/internal/state/session/handover_test.go
similarity index 87%
rename from se/internal/state/handover_test.go
rename to se/internal/state/session/handover_test.go
index 2140e5993..a4b1aa6aa 100644
--- a/se/internal/state/handover_test.go
+++ b/se/internal/state/session/handover_test.go

-package state
+package session
 
 import (
 	"slices"

 	"testing"
 
 	"se/internal/cli"
+	"se/internal/install"
 	sio "se/internal/io"
 	"se/internal/io/files"
 	"se/internal/keep"

 	}
 }
 
-// HND1: a handover file is docs/handover.md, HANDOVER.md or handover.md in any folder, in any case; SE's local note
-// in .se/ is none, as it is never committed.
-func TestIsHandoverFile(t *testing.T) {
-	for p, want := range map[string]bool{"docs/handover.md": true, "HANDOVER.md": true, "handover.md": true,
-		"a/b/Handover.md": true, ".se/handover.md": false, "docs/handover.txt": false, "handovers.md": false} {
-		if got := IsHandoverFile(p); got != want {
-			t.Errorf("%s: %v, want %v", p, got, want)
-		}
-	}
-}
-
 // F6: after a compaction, when the agent lost its context, the session start passes the last handover on, without
 // its front matter; a note in another format is a warning, and the start goes on. A new start gives no handover:
 // se next names it (AB5.7).
 func TestStartPassesTheHandoverOn(t *testing.T) {
 	x, tree, _ := project(t, "work")
 	_ = tree.Seed(handoverPath, []byte("---\nformat: handover/1\n---\n\nOpen step: none.\nNext: 6.1.\n"))
-	if a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude"}); strings.Contains(a.Result, "handover") {
+	if a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude"}, install.Verify, install.TestedOn()); strings.Contains(a.Result, "handover") {
 		t.Fatalf("a new start: %+v", a)
 	}
 	compact := sio.Event{Chat: "c1", Dialect: "claude", Raw: []byte(`{"source": "compact"}`)}
-	a := Start(x, schema, compact)
+	a := Start(x, schema, compact, install.Verify, install.TestedOn())
 	if a.Kind != cli.Done || !strings.Contains(a.Result, "last handover (.se/handover.md):\nOpen step: none.\nNext: 6.1.") {
 		t.Fatalf("%+v", a)
 	}
 	_ = tree.Seed(handoverPath, []byte("Next: 6.1.\n"))
-	a = Start(x, schema, compact)
+	a = Start(x, schema, compact, install.Verify, install.TestedOn())
 	if a.Kind != cli.Done || strings.Contains(a.Result, "Next: 6.1") || !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool {
 		return strings.Contains(n.Cause, "cannot read the last handover") && strings.Contains(n.Cause, "no format line")
 	}) {

 		"I was in the middle of the pump test.": "no Open step, no Done, no Next",
 	} {
 		_ = tree.Seed(handoverPath, []byte("---\nformat: handover/1\n---\n\n"+body+"\n"))
-		a := Start(x, schema, startEvent("compact"))
+		a := Start(x, schema, startEvent("compact"), install.Verify, install.TestedOn())
 		var got []cli.Note
 		for _, n := range a.Warnings {
 			if strings.Contains(n.Cause, "the last handover") {

 		if a := Handover(x); a.Kind != cli.Done {
 			t.Fatalf("%+v", a)
 		}
-		if a := Start(x, schema, startEvent("compact")); !strings.Contains(a.Result, before+"\n\nI was in the middle of the pump test.") || !strings.Contains(a.Result, "Next: kickoff") || len(a.Warnings) != 0 {
+		if a := Start(x, schema, startEvent("compact"), install.Verify, install.TestedOn()); !strings.Contains(a.Result, before+"\n\nI was in the middle of the pump test.") || !strings.Contains(a.Result, "Next: kickoff") || len(a.Warnings) != 0 {
 			t.Errorf("after the first clear: %q %+v", a.Result, a.Warnings)
 		}
 		if a := Handover(x); a.Kind != cli.Done {

 		t.Fatal(err)
 	}
 	_ = tree.Seed(handoverPath, []byte(handoverText(st, "", "")))
-	a := Start(x, schema, startEvent("compact"))
+	a := Start(x, schema, startEvent("compact"), install.Verify, install.TestedOn())
 	if a.Kind != cli.Done || strings.Contains(a.Result, "last handover") || !strings.Contains(a.Result, "next: kickoff") {
 		t.Fatalf("%+v", a)
 	}
 }
 
-// C42 use 2: the gates are the steps with gate = true, in model order.
-func TestGates(t *testing.T) {
-	model := []Step{{ID: "G1", Gate: true}, {ID: "S1"}, {ID: "G2", Gate: true}}
-	if got := Gates(model); !slices.Equal(got, []string{"G1", "G2"}) {
-		t.Fatalf("%v", got)
-	}
-	if got := Gates(nil); got == nil || len(got) != 0 {
-		t.Fatalf("no gates: %#v", got)
-	}
-}
-
 // DEC-U82 (VC2.3): a step commits and never pushes, a gate step neither: the gate's bless pushes (vc.PushGate).
 // se state then says "not pushed". se step done of a gate pushes nothing either.
 func TestStepsNeverPush(t *testing.T) {

 	}
 	for _, s := range []struct{ id, path string }{{"S1", "s/a.md"}, {"G1", "g/a.md"}} {
 		_ = tree.Seed(s.path, []byte("a\n"))
-		if a := CommitStep(x, s.id); a.Kind != cli.Done || strings.Contains(a.Result, "pushed") || len(a.Warnings) != 0 || len(bare.Refs) != 0 {
+		if a := CommitStep(x, s.id, Ending{}); a.Kind != cli.Done || strings.Contains(a.Result, "pushed") || len(a.Warnings) != 0 || len(bare.Refs) != 0 {
 			t.Fatalf("%s: %+v %v", s.id, a, bare.Refs)
 		}
 	}

 	if strings.Count(string(b), mine) != 1 || strings.Count(string(b), before) != 1 {
 		t.Fatalf("after three notes with no start:\n%s", b)
 	}
-	if a := Start(x, schema, startEvent("startup")); strings.Contains(a.Result, mine) {
+	if a := Start(x, schema, startEvent("startup"), install.Verify, install.TestedOn()); strings.Contains(a.Result, mine) {
 		t.Fatalf("a new session shows it: %+v", a)
 	}
 	Handover(x)
-	if a := Start(x, schema, startEvent("clear")); !strings.Contains(a.Result, mine) {
+	if a := Start(x, schema, startEvent("clear"), install.Verify, install.TestedOn()); !strings.Contains(a.Result, mine) {
 		t.Errorf("the start after a clear: %q", a.Result)
 	}
 	Handover(x)

 	first, _ := tree.Read(handoverPath)
 	second := strings.Replace(string(first), "First.", "Second.", 1)
 	x.Files = &arriving{tree, second}
-	if a := Start(x, schema, startEvent("clear")); !strings.Contains(a.Result, "First.") {
+	if a := Start(x, schema, startEvent("clear"), install.Verify, install.TestedOn()); !strings.Contains(a.Result, "First.") {
 		t.Fatalf("%q", a.Result)
 	}
 	if b, _ := tree.Read(handoverPath); string(b) != second {

 	_ = tree.Seed(handoverPath, []byte("First.\n"))
 	for i := range 4 {
 		Handover(x)
-		Start(x, schema, startEvent("clear"))
+		Start(x, schema, startEvent("clear"), install.Verify, install.TestedOn())
 		b, _ := tree.Read(handoverPath)
 		_ = tree.Seed(handoverPath, append(b, "\nWord "+string(rune('0'+i))+".\n"...))
 	}
