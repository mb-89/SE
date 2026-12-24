diff --git a/se/internal/state/decidedkeep_test.go b/se/internal/state/session/decidedkeep_test.go
similarity index 93%
rename from se/internal/state/decidedkeep_test.go
rename to se/internal/state/session/decidedkeep_test.go
index e81ca6666..b21989927 100644
--- a/se/internal/state/decidedkeep_test.go
+++ b/se/internal/state/session/decidedkeep_test.go

-package state
+package session
 
 import (
 	"strings"
 	"testing"
 
 	"se/internal/process"
+	"se/internal/state"
+	wstate "se/internal/work/state"
 )
 
 // The page of the decisions is one that a person can write in: a new row comes behind the last one, and all else stays byte for
 // byte, also when the commit fails and the row goes again. What another hand wrote in between is not written over.
 func TestADecisionKeepsTheTextOfAPerson(t *testing.T) {
-	s := Step{ID: "s1", End: process.EndYes}
+	s := state.Step{Step: wstate.Step{ID: "s1"}, End: process.EndYes}
 	row := func(what string) string { return "| " + what + " | yes | session: |" }
 	for name, old := range map[string]string{
 		"a text below":   decidedHead + row("one") + "\n\n\nMy words.\n\n\n",
