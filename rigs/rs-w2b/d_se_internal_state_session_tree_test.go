diff --git a/se/internal/state/tree_test.go b/se/internal/state/session/tree_test.go
similarity index 86%
rename from se/internal/state/tree_test.go
rename to se/internal/state/session/tree_test.go
index db29ec9bc..46c6abc16 100644
--- a/se/internal/state/tree_test.go
+++ b/se/internal/state/session/tree_test.go

-package state
+package session
 
 import (
 	"io/fs"

 	"testing"
 
 	"se/internal/keep"
+	"se/internal/state"
 	wstate "se/internal/work/state"
 )
 

 	for _, p := range []string{"docs/need.md", "docs/other.md"} {
 		_ = tree.Seed(p, []byte("x"))
 	}
-	step := Step{ID: "need", Name: "Need and checks", Owns: []string{"docs/need.md"}}
+	step := state.Step{Step: wstate.Step{ID: "need", Owns: []string{"docs/need.md"}}, Name: "Need and checks"}
 	n := 0
-	err := fs.WalkDir(os.DirFS("../../.."), ".", func(p string, d fs.DirEntry, err error) error {
+	err := fs.WalkDir(os.DirFS("../../../.."), ".", func(p string, d fs.DirEntry, err error) error {
 		if err != nil {
 			return err
 		}

 		if d.IsDir() || !strings.HasSuffix(p, ".md") {
 			return nil
 		}
-		b, err := os.ReadFile("../../../" + p)
+		b, err := os.ReadFile("../../../../" + p)
 		if err != nil {
 			return err
 		}

 			_ = tree.Seed(manifestPath, []byte(text))
 			var runs []string
 			for range 3 {
-				if _, err := list(x, []Step{step}, step, nil); err != nil {
+				if _, err := list(x, []state.Step{step}, step, nil); err != nil {
 					t.Fatal(err)
 				}
 				b, _ := tree.Read(manifestPath)
