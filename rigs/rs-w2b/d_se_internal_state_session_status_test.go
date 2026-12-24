diff --git a/se/internal/state/status_test.go b/se/internal/state/session/status_test.go
similarity index 86%
rename from se/internal/state/status_test.go
rename to se/internal/state/session/status_test.go
index 49194b222..baa6221d0 100644
--- a/se/internal/state/status_test.go
+++ b/se/internal/state/session/status_test.go

-package state
+package session
 
 import (
 	"slices"

 	"testing"
 
 	"se/internal/cli"
+	"se/internal/install"
 	sio "se/internal/io"
+	"se/internal/state"
 	wstate "se/internal/work/state"
 )
 
 // C03 use 1: runs of steps next to each other in one chapter are shown as ranges.
 func TestStatusLines(t *testing.T) {
-	st := Status{Done: strings.Fields("4.1 4.2 4.3 4.4 5.1 5.2 6.1 6.2"), Green: strings.Fields("4.1 4.2 4.3 4.4 5.1 5.2 6.1"),
-		OutOfDate: []string{"6.2"}, Unknown: []string{"6.3"}}
+	st := Status{States: wstate.States{Done: strings.Fields("4.1 4.2 4.3 4.4 5.1 5.2 6.1 6.2"), Green: strings.Fields("4.1 4.2 4.3 4.4 5.1 5.2 6.1"),
+		OutOfDate: []string{"6.2"}, Unknown: []string{"6.3"}}}
 	for _, id := range strings.Fields("4.1 4.2 4.3 4.4 5.1 5.2 6.1 notes 6.2 6.3") {
-		st.Model = append(st.Model, Step{ID: id, Name: "S" + id})
+		st.Model = append(st.Model, state.Step{Step: wstate.Step{ID: id}, Name: "S" + id})
 	}
 	st.Next = &st.Model[8]
 	if got := st.Lines()[0]; got != "green: 4.1-4.4, 5.1-5.2, 6.1; out of date: 6.2; unknown: 6.3; next: 6.2 S6.2" {
 		t.Fatalf("got %q", got)
 	}
-	st = Status{Model: st.Model, Green: []string{"4.1"}, Done: []string{"4.1"}}
+	st = Status{Model: st.Model, States: wstate.States{Green: []string{"4.1"}, Done: []string{"4.1"}}}
 	if got := st.Lines()[0]; got != "green: 4.1; next: none, the work is done" {
 		t.Fatalf("got %q", got)
 	}

 	check("", "a b c", "", "a")
 	for _, id := range []string{"a", "b", "c"} {
 		_ = tree.Seed(id+".md", []byte("# "+id+"\n"))
-		if a := CommitStep(x, id); a.Kind != cli.Done {
+		if a := CommitStep(x, id, Ending{}); a.Kind != cli.Done {
 			t.Fatalf("%s: %+v", id, a)
 		}
 	}

 // knows of the steps stays. The answer of a checkpoint, the state after a compaction and the handover say the same.
 func TestTheFlowHasTheNextStep(t *testing.T) {
 	x, tree, g := project(t, "work")
-	_ = tree.Seed(FlowTool, []byte("the tool"))
+	_ = tree.Seed(state.FlowTool, []byte("the tool"))
 	if _, err := g.CommitAll("the flow", false); err != nil {
 		t.Fatal(err)
 	}

 	if lines[0] != wstate.FlowNext || lines[1] != wstate.FlowRole || !strings.HasPrefix(lines[2], "no steps done; to do: ") {
 		t.Errorf("the state: %q", lines)
 	}
-	start := Start(x, Schema{}, sio.Event{Kind: "session-start", Dialect: "claude", Chat: "c1", Raw: []byte(`{"source":"compact"}`)})
+	start := Start(x, state.Schema{}, sio.Event{Kind: "session-start", Dialect: "claude", Chat: "c1", Raw: []byte(`{"source":"compact"}`)}, install.Verify, install.TestedOn())
 	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
-	step := CommitStep(x, "kickoff")
+	step := CommitStep(x, "kickoff", Ending{})
 	Handover(x)
 	note, _ := tree.Read(handoverPath)
 	for what, text := range map[string]string{"the state": strings.Join(lines, "\n"), "the start after a compaction": start.Result,
