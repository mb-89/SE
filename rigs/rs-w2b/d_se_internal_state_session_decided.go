diff --git a/se/internal/state/decided.go b/se/internal/state/session/decided.go
similarity index 88%
rename from se/internal/state/decided.go
rename to se/internal/state/session/decided.go
index 664407365..4e2667369 100644
--- a/se/internal/state/decided.go
+++ b/se/internal/state/session/decided.go

-package state
+package session
 
 import (
 	"bytes"

 	sio "se/internal/io"
 	"se/internal/keep"
 	"se/internal/process"
-	"se/internal/vc"
+	"se/internal/state"
+	"se/internal/vc/trail"
 )
 
 // This file keeps the yes of the person that ends a step (F8.d). An agent brings the words, and SE writes who wrote them down and

 )
 
 // decidedPath is the file of the decisions of the step s, beside the notes of its gate: SE writes no file of an output.
-func decidedPath(s Step) string { return GateNotes + "decided-" + s.ID + ".md" }
+func decidedPath(s state.Step) string { return GateNotes + "decided-" + s.ID + ".md" }
 
 // Decided gives what the person decided with the step s, oldest first.
-func Decided(x sio.IO, s Step) ([]Decision, error) {
+func Decided(x sio.IO, s state.Step) ([]Decision, error) {
 	b, err := x.Files.Read(decidedPath(s))
 	if errors.Is(err, sio.ErrNotFound) {
 		return nil, nil

 
 // decidedThis says whether the person decided on the output of the step as it is committed now: it is what it was when the step ended
 // with their yes.
-func decidedThis(x sio.IO, s Step) (bool, error) {
+func decidedThis(x sio.IO, s state.Step) (bool, error) {
 	if ds, err := Decided(x, s); err != nil || len(ds) == 0 {
 		return false, err
 	}
-	ends, err := sio.WithTrailer(x.VCS, "HEAD", vc.TrailerStep, 0)
+	ends, err := sio.WithTrailer(x.VCS, "HEAD", trail.TrailerStep, 0)
 	if err != nil {
 		return false, err
 	}
-	i := slices.IndexFunc(ends, func(c sio.Commit) bool { return c.Trailers.Get(vc.TrailerStep) == s.ID })
+	i := slices.IndexFunc(ends, func(c sio.Commit) bool { return c.Trailers.Get(trail.TrailerStep) == s.ID })
 	if i < 0 {
 		return false, nil
 	}
 	since, err := x.VCS.Changed(ends[i].ID + "..HEAD")
-	return err == nil && !slices.ContainsFunc(since, s.owned), err
+	return err == nil && !slices.ContainsFunc(since, s.Owned), err
 }
 
 // yes checks the end of the step against who ends it: a step with the person needs their yes, and any other takes none.
-func yes(s Step, with Ending) *cli.Answer {
+func yes(s state.Step, with Ending) *cli.Answer {
 	switch {
 	case s.End != process.EndYes && len(with.Said) > 0:
 		a := cli.Refuse(errid.CliUsage, "step "+s.ID+" does not end with a yes in the chat; nothing committed", "se "+s.ID)

 }
 
 // YesForm is the command that ends a step with the yes of the person.
-func YesForm(s Step) string { return "se " + s.ID + ` --decided "<what>" --yes "<their words>"` }
+func YesForm(s state.Step) string { return "se " + s.ID + ` --decided "<what>" --yes "<their words>"` }
 
 // WithYou says how a step that the person ends is done, for the agent; "" for any other step.
-func WithYou(s Step) string {
+func WithYou(s state.Step) string {
 	if s.End != process.EndYes {
 		return ""
 	}

 
 // decide adds the decisions to the file of the step and gives its path; "" for a step that the person does not end. undo puts the
 // file back when the commit fails.
-func decide(x sio.IO, s Step, with Ending) (p string, undo func() error, err error) {
+func decide(x sio.IO, s state.Step, with Ending) (p string, undo func() error, err error) {
 	undo = func() error { return nil }
 	if s.End != process.EndYes {
 		return "", undo, nil
