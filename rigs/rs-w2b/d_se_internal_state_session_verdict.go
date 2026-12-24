diff --git a/se/internal/state/verdict.go b/se/internal/state/session/verdict.go
similarity index 79%
rename from se/internal/state/verdict.go
rename to se/internal/state/session/verdict.go
index 52aa71f1c..8cd542bd9 100644
--- a/se/internal/state/verdict.go
+++ b/se/internal/state/session/verdict.go

-package state
+package session
 
 import (
 	"fmt"

 	"se/internal/cli"
 	"se/internal/errid"
 	sio "se/internal/io"
-	"se/internal/vc"
+	"se/internal/state"
+	"se/internal/vc/trail"
 )
 
 // BlessStep records the bless of the person on the step id in a project without issues: a commit with the lines that the merge

 	}
 	ts, err := trailers(x, model, step)
 	if err != nil {
-		return cli.Fail(errid.StateRead, "cannot read the files of step "+id+" ("+err.Error()+")", "run se "+id+" again")
+		return cannotRead("the files of step "+id, err, "se "+id)
 	}
-	lines := sio.Trailers{{Key: vc.TrailerIssue, Value: NoIssue}, {Key: vc.TrailerBlessed, Value: name + " " + x.Clock.Now().UTC().Format(time.RFC3339)}}
-	for _, k := range []string{vc.TrailerStep, vc.TrailerInputs, vc.TrailerOutput} {
+	lines := sio.Trailers{{Key: trail.TrailerIssue, Value: NoIssue}, {Key: trail.TrailerBlessed, Value: name + " " + x.Clock.Now().UTC().Format(time.RFC3339)}}
+	for _, k := range []string{trail.TrailerStep, trail.TrailerInputs, trail.TrailerOutput} {
 		lines = append(lines, sio.Trailer{Key: k, Value: ts.Get(k)})
 	}
-	if err := KeepYes(x, lines); err != nil {
+	if err := state.KeepYes(x, lines); err != nil {
 		return cli.Fail(errid.StateWrite, "cannot keep the yes in the settings of Git ("+err.Error()+")", "run se "+id+" again")
 	}
 	c, err := x.VCS.CommitEmpty(id+" is blessed", lines)
