diff --git a/se/internal/state/decided_test.go b/se/internal/state/session/decided_test.go
similarity index 94%
rename from se/internal/state/decided_test.go
rename to se/internal/state/session/decided_test.go
index 7d21bdd01..5c3215493 100644
--- a/se/internal/state/decided_test.go
+++ b/se/internal/state/session/decided_test.go

-package state
+package session
 
 import (
 	"strings"

 	"se/internal/io/files"
 	"se/internal/io/harness"
 	"se/internal/io/vcs"
+	"se/internal/state"
 	"se/internal/testkit/fivesteps"
 )
 

 			t.Fatalf("%+v; want refused with %q and no commit", a, cause)
 		}
 	}
-	a := CommitStep(x, "1.1")
+	a := CommitStep(x, "1.1", Ending{})
 	refused(a, "step 1.1 waits for the yes of the person")
 	if !strings.Contains(a.Note.Remedy, `se 1.1 --decided "<what>" --yes "<their words>"`) {
 		t.Errorf("the remedy: %q", a.Note.Remedy)

 	was, _ = g.Tip("HEAD")
 	_ = tree.Seed("ch5/a/a.md", []byte("the parts of the rig"))
 	refused(CommitStep(x, "5.3", Ending{Said: []Decision{{What: "the parts", Words: "yes"}}}), "does not end with a yes in the chat")
-	if a := CommitStep(x, "5.3"); a.Kind != cli.Done {
+	if a := CommitStep(x, "5.3", Ending{}); a.Kind != cli.Done {
 		t.Fatalf("%+v", a)
 	}
 	_ = tree.Seed("se.yaml", []byte("project: {}\ncomponents: {se: {config: {process: {process.with-person: 0}}}}\n"))
 	_ = tree.Seed("ch1/a/a.md", []byte("# Vision\n\nA rig that tests old brakes.\n"))
-	if a := CommitStep(x, "1.1"); a.Kind != cli.Done {
+	if a := CommitStep(x, "1.1", Ending{}); a.Kind != cli.Done {
 		t.Errorf("with the setting at 0: %+v", a)
 	}
 }

 	if a := CommitStep(x, "1.1", Ending{Said: said}); a.Kind != cli.Done {
 		t.Fatalf("%+v", a)
 	}
-	model, err := Model(x.Files, x.VCS)
+	model, err := state.Model(x.Files, x.VCS)
 	if err != nil {
 		t.Fatal(err)
 	}

 		t.Errorf("the step is not green: %v %v", st.OutOfDate, err)
 	}
 	_ = tree.Seed("ch1/a/a.md", []byte("# Vision\n\nA rig that tests all brakes.\n"))
-	if a := CommitStep(x, "1.1"); a.Kind != cli.Refusal {
+	if a := CommitStep(x, "1.1", Ending{}); a.Kind != cli.Refusal {
 		t.Errorf("a changed step ended with the old yes: %+v", a)
 	}
 	if a := CommitStep(x, "1.1", Ending{Own: true}); a.Kind != cli.Done {
