diff --git a/se/internal/state/faults_test.go b/se/internal/state/session/faults_test.go
similarity index 94%
rename from se/internal/state/faults_test.go
rename to se/internal/state/session/faults_test.go
index 7285c0300..b3f98c377 100644
--- a/se/internal/state/faults_test.go
+++ b/se/internal/state/session/faults_test.go

-package state
+package session
 
 import (
 	"errors"

 	sio "se/internal/io"
 	"se/internal/io/files"
 	"se/internal/io/vcs"
+	"se/internal/state"
 	"se/internal/testkit/faults"
 )
 

 	}{
 		"a step": {
 			given:   output,
-			command: func(x sio.IO) cli.Answer { return CommitStep(x, "s3") },
+			command: func(x sio.IO) cli.Answer { return CommitStep(x, "s3", Ending{}) },
 			check:   func(_ sio.IO, g *vcs.Fake) error { return headAdds(g, "step s3", "ch3/f.md") },
 			done:    "committed already"},
 		"step done": {

 		}
 		was, _ := g.Head("main")
 		_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
-		a := CommitStep(d.Wrap(x), "kickoff")
+		a := CommitStep(d.Wrap(x), "kickoff", Ending{})
 		if now, _ := g.Head("main"); a.Kind == cli.Done || now.ID != was.ID {
 			t.Errorf("%s fails, and the step is on the default branch: %+v", d.Last, a)
 		}

 		if _, err := g.CommitAll("work", false); err != nil {
 			t.Fatal(err)
 		}
-		_ = tree.Seed(UnderWayPath, []byte("branch: work\n"))
+		_ = tree.Seed(state.UnderWayPath, []byte("branch: work\n"))
 		st, err := ReadStatus(d.Wrap(x))
-		if _, _, broken := ReadUnderWay(d.Wrap(x).Files); err == nil && (st.Local == "" || broken != nil && !strings.Contains(st.Local, faults.Err.Error())) {
+		if _, _, broken := state.ReadUnderWay(d.Wrap(x).Files); err == nil && (st.Local == "" || broken != nil && !strings.Contains(st.Local, faults.Err.Error())) {
 			t.Errorf("%s fails, and the state says %q of the push", d.Last, st.Local)
 		}
-		tree.Delete(UnderWayPath)
+		tree.Delete(state.UnderWayPath)
 		if st, err := ReadStatus(d.Wrap(x)); err == nil && st.Local == "" && !strings.HasSuffix(d.Last, "Branch") {
 			t.Errorf("%s fails, and the state says nothing of the push", d.Last)
 		}
