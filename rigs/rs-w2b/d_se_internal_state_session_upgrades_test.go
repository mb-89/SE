diff --git a/se/internal/state/upgrades_test.go b/se/internal/state/session/upgrades_test.go
similarity index 91%
rename from se/internal/state/upgrades_test.go
rename to se/internal/state/session/upgrades_test.go
index b9b103b37..3c9e1d2e3 100644
--- a/se/internal/state/upgrades_test.go
+++ b/se/internal/state/session/upgrades_test.go

-package state
+package session
 
 import (
 	"strings"

 
 	"se/internal/io/releases"
 
+	"se/internal/install"
 	sio "se/internal/io"
 )
 

 	x.Releases = releases.NewFake([]string{releases.This(), "99.0.0"}, nil)
 	_ = tree.Seed(handoverPath, []byte("---\nformat: handover/1\n---\n\nNext: 6.1.\n"))
 	_ = tree.Seed("se.yaml", []byte("learn.retro_every: 1\nrule.chk-031.level: info\n"))
-	a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"})
+	a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"}, install.Verify, install.TestedOn())
 	for _, w := range []string{"upgrades", "retro due", "project settings changed", "handover"} {
 		if strings.Contains(a.Result, w) {
 			t.Errorf("the start names %s: %q", w, a.Result)
