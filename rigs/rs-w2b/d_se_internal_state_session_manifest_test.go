diff --git a/se/internal/state/manifest_test.go b/se/internal/state/session/manifest_test.go
similarity index 79%
rename from se/internal/state/manifest_test.go
rename to se/internal/state/session/manifest_test.go
index b41431d69..0d10869dc 100644
--- a/se/internal/state/manifest_test.go
+++ b/se/internal/state/session/manifest_test.go

-package state
+package session
 
 import (
 	"strings"
 	"testing"
 
 	"se/internal/cli"
+	"se/internal/state"
+	wstate "se/internal/work/state"
 )
 
 // Story 8: each end of a step keeps the list of the documents: those of the steps in their order, then the others. A line

 // Story 8: a reader begins with README.md, and it leads to the documents. The README is the person's: SE asks, and writes nothing.
 func TestTheReadmeNamesTheDocuments(t *testing.T) {
 	x, tree, _ := project(t, "work")
-	build := Step{ID: "build", Owns: []string{"README.md"}}
+	build := state.Step{Step: wstate.Step{ID: "build", Owns: []string{"README.md"}}}
 	for _, c := range []struct {
 		readme, list string
 		refused      bool

 			t.Errorf("the README is %q now", b)
 		}
 	}
-	if a := lead(x, Step{ID: "need", Owns: []string{"docs/need.md"}}); a != nil {
+	if a := lead(x, state.Step{Step: wstate.Step{ID: "need", Owns: []string{"docs/need.md"}}}); a != nil {
 		t.Errorf("a step with no README: %+v", a)
 	}
 }

 		for p, s := range map[string]string{"docs/need.md": "x", "docs/more.md": "x", manifestPath: form(old)} {
 			_ = tree.Seed(p, []byte(s))
 		}
-		step := Step{ID: "need", Name: "Need and checks", Owns: []string{"docs/need.md"}}
-		if _, err := list(x, []Step{step}, step, nil); err != nil {
+		step := state.Step{Step: wstate.Step{ID: "need", Owns: []string{"docs/need.md"}}, Name: "Need and checks"}
+		if _, err := list(x, []state.Step{step}, step, nil); err != nil {
 			t.Fatal(err)
 		}
 		if b, _ := tree.Read(manifestPath); string(b) != form(want) {

 		x, tree, _ := project(t, "work")
 		_ = tree.Seed("docs/need.md", []byte("x"))
 		_ = tree.Seed(manifestPath, []byte(above+line))
-		step := Step{ID: "need", Name: "Need and checks", Owns: []string{"docs/need.md"}}
+		step := state.Step{Step: wstate.Step{ID: "need", Owns: []string{"docs/need.md"}}, Name: "Need and checks"}
 		for range 3 {
-			if _, err := list(x, []Step{step}, step, nil); err != nil {
+			if _, err := list(x, []state.Step{step}, step, nil); err != nil {
 				t.Fatal(err)
 			}
 		}

 		}
 	}
 }
+
+// A manifest that somebody emptied stays theirs: it gets the lines of the documents, and no head. One that is not there gets the head too.
+func TestAnEmptiedListGetsNoHead(t *testing.T) {
+	step := state.Step{Step: wstate.Step{ID: "need", Owns: []string{"docs/need.md"}}, Name: "Need and checks"}
+	for name, there := range map[string]bool{"emptied": true, "not there": false} {
+		x, tree, _ := project(t, "work")
+		_ = tree.Seed("docs/need.md", []byte("x"))
+		if there {
+			_ = tree.Seed(manifestPath, nil)
+		}
+		if _, err := list(x, []state.Step{step}, step, nil); err != nil {
+			t.Fatal(err)
+		}
+		if b, _ := tree.Read(manifestPath); strings.Contains(string(b), "title:") == there || !strings.Contains(string(b), "[[need|") {
+			t.Errorf("%s: %q", name, b)
+		}
+	}
+}
