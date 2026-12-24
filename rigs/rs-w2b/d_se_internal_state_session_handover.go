diff --git a/se/internal/state/handover.go b/se/internal/state/session/handover.go
similarity index 87%
rename from se/internal/state/handover.go
rename to se/internal/state/session/handover.go
index cc9930522..af0873dac 100644
--- a/se/internal/state/handover.go
+++ b/se/internal/state/session/handover.go

-package state
+package session
 
 import (
+	"cmp"
 	"crypto/sha256"
 	"encoding/hex"
 	"errors"
-	"path"
 	"regexp"
 	"slices"
 	"strings"

 	"se/internal/errid"
 	sio "se/internal/io"
 	"se/internal/keep"
+	"se/internal/state"
 	wstate "se/internal/work/state"
 )
 

 // 20 Dec): its front matter names the commit it was written at (head:), so se next can tell whether a checkpoint
 // followed it. In a foreign project it does nothing (C13).
 func Handover(x sio.IO) cli.Answer {
-	if Mode(x) != "SE" {
+	if state.Mode(x) != "SE" {
 		return cli.Result("")
 	}
 	st, err := ReadStatus(x)
 	if err != nil {
-		return unreadable(err, "check "+ModelPath+", then se state")
+		return unreadable(err, "check "+state.ModelPath+", then se state")
 	}
 	head := ""
 	if c, err := x.VCS.Head("HEAD"); err == nil {

 	return cli.Result("handover written: " + handoverPath + " (local, not committed)").Report(st.Found...)
 }
 
-// IsHandoverFile says whether p is a handover file that must never be committed (HND1): docs/handover.md, or a
-// file named HANDOVER.md or handover.md (any case) in any folder. SE's local note in .se/ is none: Git ignores it.
-func IsHandoverFile(p string) bool {
-	p = path.Clean(strings.ReplaceAll(p, "\\", "/"))
-	if strings.HasPrefix(p, ".se/") {
-		return false
-	}
-	return strings.EqualFold(path.Base(p), "handover.md")
-}
-
 // before heads the text of the note that somebody wrote in the place of SE's own. It stays until a start has shown it (shown), or for as
 // long as somebody changes the note.
 const before = "The note before this one:"

 
 // handoverBody gives the open step, what was done and what is next (handoverParts).
 func handoverBody(st Status) string {
-	open := "none"
-	if len(st.Open) > 0 {
-		var parts []string
+	var open []string
 	for _, id := range st.Open {
-			parts = append(parts, id+" (changed: "+strings.Join(st.Changed[id], ", ")+")")
-		}
-		open = strings.Join(parts, "; ")
-	}
-	done := "none"
-	if len(st.Done) > 0 {
-		done = st.ranges(st.Done)
+		open = append(open, id+" (changed: "+strings.Join(st.Changed[id], ", ")+")")
 	}
 	next := "none, the work is done"
 	if st.Flow {

 	} else if st.Next != nil {
 		next = st.Next.Label()
 	}
-	return "Open step: " + open + ".\nDone: " + done + ".\nNext: " + next + "."
+	return "Open step: " + cmp.Or(strings.Join(open, "; "), "none") + ".\nDone: " + cmp.Or(st.ranges(st.Done), "none") + ".\nNext: " + next + "."
 }
 
 // LastHandover gives the text of the last handover note without its front matter (F6: a session start reads it),
