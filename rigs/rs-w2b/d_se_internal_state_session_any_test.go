diff --git a/se/internal/state/any_test.go b/se/internal/state/session/any_test.go
similarity index 93%
rename from se/internal/state/any_test.go
rename to se/internal/state/session/any_test.go
index 8237bfd2a..32412856b 100644
--- a/se/internal/state/any_test.go
+++ b/se/internal/state/session/any_test.go

-package state
+package session
 
 import (
 	"strings"
 	"testing"
 
+	"se/internal/state"
 	"se/internal/testkit/wild"
 	wstate "se/internal/work/state"
 )

 	for _, p := range []string{"docs/need.md", "docs/other.md"} {
 		_ = tree.Seed(p, []byte("x"))
 	}
-	step := Step{ID: "need", Name: "Need and checks", Owns: []string{"docs/need.md"}}
+	step := state.Step{Step: wstate.Step{ID: "need", Owns: []string{"docs/need.md"}}, Name: "Need and checks"}
 	own := []string{"- [[need|My @]]\n", "- [[need]] @\n", "- [[@#a]] words\n", "- ```\n  - [[gone|x]]\n  ```\n", "```\n- [[need|Need and checks]]\n```\n", "  - [[other|@]]\n"}
 	for i := range 1500 {
 		m.Begin()

 		_ = tree.Seed(manifestPath, []byte(text))
 		var runs []string
 		for range 2 {
-			if _, err := list(x, []Step{step}, step, nil); err != nil {
+			if _, err := list(x, []state.Step{step}, step, nil); err != nil {
 				t.Fatal(err)
 			}
 			b, _ := tree.Read(manifestPath)
