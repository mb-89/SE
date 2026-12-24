diff --git a/se/internal/state/seyaml_test.go b/se/internal/state/session/seyaml_test.go
similarity index 74%
rename from se/internal/state/seyaml_test.go
rename to se/internal/state/session/seyaml_test.go
index 246d177c0..b41db8745 100644
--- a/se/internal/state/seyaml_test.go
+++ b/se/internal/state/session/seyaml_test.go

-package state
+package session
 
 import (
 	"strings"

 	st "se/internal/settings"
 )
 
-// T2 (ST1.5, DEC-U13, DEC-U66): se.yaml marks an SE project; a folder with only se.toml is foreign.
-func TestSeYamlMarksTheProject(t *testing.T) {
-	x, tree, _ := project(t, "work")
-	if m := Mode(x); m != "SE" {
-		t.Fatalf("with se.yaml: %s", m)
-	}
-	_ = tree.Remove("se.yaml", st.ModuleName)
-	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
-	if m := Mode(x); m != "foreign" {
-		t.Fatalf("with only se.toml: %s", m)
-	}
-	_ = tree.Seed("se.yaml", []byte("runme:\n  run: node $here/x.js\n"))
-	if m := Mode(x); m != "foreign" {
-		t.Fatalf("with only the section of another tool: %s", m)
-	}
-}
-
-// T3 (ST1.5): the layers read se.yaml, nested and dotted keys; the chat file .se/sessions/<chat>.yaml beats it.
-func TestLayersReadSeYaml(t *testing.T) {
-	x, tree, _ := project(t, "work")
-	_ = tree.Seed("se.yaml", []byte("rule:\n  chk-035:\n    level: warning\ncomponents: {se: {config: {learn: {learn.retro_every: 10}}}}\n"))
-	in := Read(x, schema, "")
-	if v, err := in.Get("rule.chk-035.level"); err != nil || v != (Value{"warning", "project"}) {
-		t.Fatalf("nested: %+v %v", v, err)
-	}
-	if v, err := in.Get("learn.retro_every"); err != nil || v != (Value{10, "project"}) {
-		t.Fatalf("dotted: %+v %v", v, err)
-	}
-	_ = tree.Seed(".se/sessions/c1.yaml", []byte("learn.retro_every: 5\n"))
-	if v, err := Read(x, schema, "c1").Get("learn.retro_every"); err != nil || v != (Value{5, "chat"}) {
-		t.Fatalf("chat: %+v %v", v, err)
-	}
-}
-
 // T5 (ST1.5): se new makes se.yaml and no se.toml.
 func TestNewWritesSeYaml(t *testing.T) {
 	fs := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
