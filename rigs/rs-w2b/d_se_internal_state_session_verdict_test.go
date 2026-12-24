diff --git a/se/internal/state/verdict_test.go b/se/internal/state/session/verdict_test.go
similarity index 96%
rename from se/internal/state/verdict_test.go
rename to se/internal/state/session/verdict_test.go
index 3750423d9..c0c547305 100644
--- a/se/internal/state/verdict_test.go
+++ b/se/internal/state/session/verdict_test.go

-package state
+package session
 
 import (
 	"slices"

 	"se/internal/io/vcs"
 	"se/internal/testkit/fivesteps"
 	"se/internal/testkit/outputs"
-	"se/internal/vc"
+	"se/internal/vc/trail"
 	wstate "se/internal/work/state"
 )
 

 	if err := tree.Seed(p, []byte(text)); err != nil {
 		t.Fatal(err)
 	}
-	a := CommitStep(x, step)
+	a := CommitStep(x, step, Ending{})
 	if a.Kind != cli.Done {
 		t.Fatalf("se %s: %+v", step, a)
 	}

 	if step == "" {
 		bless = bless[:2]
 	}
-	own, _, err := g.Trailed("main.."+branch, vc.TrailerStep)
+	own, _, err := g.Trailed("main.."+branch, trail.TrailerStep)
 	must(err)
 	text := map[string][]byte{}
 	for _, p := range paths {

 	if err := g.Checkout("work"); err != nil {
 		t.Fatal(err)
 	}
-	again, _, err := g.Trailed("work", vc.TrailerStep)
+	again, _, err := g.Trailed("work", trail.TrailerStep)
 	if err != nil {
 		t.Fatal(err)
 	}
 	if err := g.Checkout("after-work"); err != nil {
 		t.Fatal(err)
 	}
-	if _, err := g.CommitEmpty("Merge work/other", outputs.Squashed(again, sio.Trailers{{Key: vc.TrailerIssue, Value: "o/r#8"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-23T21:08:00Z"}})); err != nil {
+	if _, err := g.CommitEmpty("Merge work/other", outputs.Squashed(again, sio.Trailers{{Key: trail.TrailerIssue, Value: "o/r#8"}, {Key: trail.TrailerBlessed, Value: "kim 2026-12-23T21:08:00Z"}})); err != nil {
 		t.Fatal(err)
 	}
 	stands(t, x, "the same checkpoints again", wstate.GatePassed, "2.1", "")
