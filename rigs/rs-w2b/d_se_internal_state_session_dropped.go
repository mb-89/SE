diff --git a/se/internal/state/dropped.go b/se/internal/state/session/dropped.go
similarity index 80%
rename from se/internal/state/dropped.go
rename to se/internal/state/session/dropped.go
index 4d0dd7c0b..07577d55f 100644
--- a/se/internal/state/dropped.go
+++ b/se/internal/state/session/dropped.go

-package state
+package session
 
 import (
 	"errors"

 
 	sio "se/internal/io"
 	"se/internal/msg"
-	"se/internal/vc"
+	"se/internal/state"
+	"se/internal/vc/trail"
 	wstate "se/internal/work/state"
 )
 

 // dropped looks for each item that an earlier end of a step defined and that nothing defines now. sure has what belongs to it for
 // certain: its result, or a test with its name; the step waits for that. maybe has where its name still stands: it can be a word
 // of the project, such as a resistor R2, or the reason why it went, so it stops nothing.
-func dropped(x sio.IO, model []Step, step Step) (sure, maybe []string, err error) {
+func dropped(x sio.IO, model []state.Step, step state.Step) (sure, maybe []string, err error) {
 	if x.VCS == nil {
 		return nil, nil, nil
 	}

 }
 
 // goneItems gives the items that the output of h had at an earlier end of its step and lacks now.
-func goneItems(x sio.IO, step Step, h msg.Hold) ([]string, error) {
+func goneItems(x sio.IO, step state.Step, h msg.Hold) ([]string, error) {
 	now, err := wstate.Items(h, x.Files)
 	if err != nil {
 		return nil, err
 	}
-	has := func(id string) bool { return slices.ContainsFunc(now, func(i wstate.Item) bool { return i.ID == id }) }
-	marks, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
+	marks, _, err := x.VCS.Trailed("HEAD", trail.TrailerStep)
 	if errors.Is(err, sio.ErrNotFound) { // no commit yet
 		return nil, nil
 	}

 	}
 	var gone []string
 	for _, c := range marks {
-		if c.Trailers.Get(vc.TrailerStep) != step.ID {
+		if c.Trailers.Get(trail.TrailerStep) != step.ID {
 			continue
 		}
 		was, err := x.VCS.Show(c.ID, h.In)
-		if err != nil {
 		if errors.Is(err, sio.ErrNotFound) {
 			continue
 		}
+		if err != nil {
 			return nil, err
 		}
 		for _, i := range wstate.ItemTexts(h, string(was)) {
-			if !has(i.ID) && !slices.Contains(gone, i.ID) {
+			if !slices.Contains(gone, i.ID) && !slices.ContainsFunc(now, func(n wstate.Item) bool { return n.ID == i.ID }) {
 				gone = append(gone, i.ID)
 			}
 		}
