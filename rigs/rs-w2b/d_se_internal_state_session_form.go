diff --git a/se/internal/state/form.go b/se/internal/state/session/form.go
similarity index 68%
rename from se/internal/state/form.go
rename to se/internal/state/session/form.go
index 21f590b2a..fd5d72bec 100644
--- a/se/internal/state/form.go
+++ b/se/internal/state/session/form.go

-package state
+package session
 
 import (
 	"encoding/json"

 	sio "se/internal/io"
 	"se/internal/msg"
 	"se/internal/sedoc"
+	"se/internal/state"
+	"se/internal/work/output"
 	wstate "se/internal/work/state"
 )
 

 // the gate of the documents whether the form is complete. A step that has a file already goes on with it, form or not.
 
 // ToForm says whether the step s makes its file from a form now: it has a form, and nothing is written in its folder.
-func ToForm(f sio.Files, s Step) bool {
+func ToForm(f sio.Files, s state.Step) bool {
 	if s.Form == "" || len(s.Holds) == 0 {
 		return false
 	}
-	docs, other, err := wstate.Documents(f, s.Holds[0].In)
+	docs, other, err := output.Documents(f, s.Holds[0].In)
 	return err == nil && len(docs) == 0 && !other
 }
 
 // MakeForm makes the file of the step s from its form, as a draft. It gives the path and what the form asks, a line each.
-func MakeForm(x sio.IO, s Step) (file string, asks []string, err error) {
+func MakeForm(x sio.IO, s state.Step) (file string, asks []string, err error) {
 	tp, err := sedoc.Standard(s.Form)
 	if err != nil {
 		return "", nil, err

 }
 
 // Traces gives what the output of the step must have beside its form: the items that it names, and its tests.
-func Traces(s Step) []string {
+func Traces(s state.Step) []string {
 	var left []msg.Hold
 	for i, h := range s.Holds {
 		if i == 0 {

 	return HoldLines(s)
 }
 
-// closeForms asks the gate for each form of the step whether it is complete, and closes a draft that is. It gives what the
-// gate refuses, a sentence each.
-func closeForms(x sio.IO, s Step) (refused []string, err error) {
+// formFaults asks the gate for each form of the step whether it is complete, and closes a draft that is. It refuses the end of the step
+// with all that the gate refuses, a sentence each; nil for nothing.
+func formFaults(x sio.IO, s state.Step) *cli.Answer {
 	if s.Form == "" || len(s.Holds) == 0 {
-		return nil, nil
-	}
-	docs, other, err := wstate.Documents(x.Files, s.Holds[0].In)
-	if err != nil {
-		return nil, err
+		return nil
 	}
+	docs, other, err := output.Documents(x.Files, s.Holds[0].In)
+	var refused []string
 	for _, d := range docs {
-		ours := d.Template == sedoc.Module+"/"+s.Form
-		if !ours && strings.HasPrefix(d.Template, wstate.FormPrefix) {
+		var no *msg.Refusal
+		switch form := strings.HasPrefix(d.Template, wstate.FormPrefix); {
+		case err != nil:
+		case d.Template != sedoc.Module+"/"+s.Form && form:
 			refused = append(refused, d.Path+" is a "+d.Template+", and the step takes "+sedoc.Module+"/"+s.Form)
+		case d.Template != sedoc.Module+"/"+s.Form, other && !form: // a matrix beside a text, from before the forms
+		default:
+			if err = closeForm(x, d.Path); errors.As(err, &no) {
+				refused, err = append(refused, no.Cause), nil
 			}
-		if !ours || other && !strings.HasPrefix(d.Template, wstate.FormPrefix) { // a matrix beside a text, from before the forms
-			continue
 		}
-		err := closeForm(x, d.Path)
-		var no *msg.Refusal
-		if errors.As(err, &no) {
-			refused = append(refused, no.Cause)
-		} else if err != nil {
-			return nil, err
 	}
+	switch {
+	case err != nil:
+		a := cannotRead("the form of step "+s.ID, err, "se "+s.ID)
+		return &a
+	case len(refused) > 0:
+		return notDone(errid.StateStepIncomplete, s, strings.Join(refused, "; "), "answer these questions of the form with se doc patch")
 	}
-	return refused, nil
+	return nil
 }
 
 // closeForm makes the document at p complete, when its gate allows it. The gate reads a form that a person edited by hand.

 		"patch": []map[string]any{{"op": "test", "path": sedoc.HashPath, "value": d.Hash}}})
 	return err
 }
-
-// formFaults refuses the end of a step whose form is not complete, or nil.
-func formFaults(x sio.IO, step Step) *cli.Answer {
-	refused, err := closeForms(x, step)
-	var a cli.Answer
-	switch {
-	case err != nil:
-		a = cli.Fail(errid.StateRead, "cannot read the form of step "+step.ID+" ("+err.Error()+")", "run se "+step.ID+" again")
-	case len(refused) > 0:
-		a = cli.Refuse(errid.StateStepIncomplete, "step "+step.ID+" is not done; nothing committed: "+strings.Join(refused, "; "),
-			"answer these questions of the form with se doc patch, then se "+step.ID)
-	default:
-		return nil
-	}
-	return &a
-}
