diff --git a/se/internal/state/ossuite_test.go b/se/internal/state/session/ossuite_test.go
similarity index 87%
rename from se/internal/state/ossuite_test.go
rename to se/internal/state/session/ossuite_test.go
index 4727b6eeb..c57af230f 100644
--- a/se/internal/state/ossuite_test.go
+++ b/se/internal/state/session/ossuite_test.go

-package state
+package session
 
 import (
 	"encoding/json"

 
 	"se/internal/api"
 	"se/internal/cli"
+	"se/internal/install"
 	sio "se/internal/io"
 	"se/internal/io/osdoor"
 )

 			asked = a.Tested_on
 			return api.Finding{Rule: "chk-044", Path: "os/windows", Severity: "info", Remedy: "none"}, nil
 		}}
-		a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"})
+		a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"}, install.Verify, install.TestedOn())
 		got := slices.ContainsFunc(a.Findings, func(f api.Finding) bool { return f.Rule == "chk-044" })
 		if got != c.runs || (c.runs && (len(asked) != 1 || asked[0] != "linux")) || a.Kind != cli.Done {
 			t.Errorf("%v: findings %+v, asked %v, kind %v", c.door, a.Findings, asked, a.Kind)

 		"E6.open_findings": func(sio.IO, json.RawMessage) (any, error) { return kept, nil },
 	}
 	ev := sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"}
-	Start(x, schema, ev)
+	Start(x, schema, ev, install.Verify, install.TestedOn())
 	kept = append(kept, api.Finding{Rule: "chk-044", Path: "os/linux", Severity: "info"})
-	Start(x, schema, ev)
+	Start(x, schema, ev, install.Verify, install.TestedOn())
 	if runs != 2 {
 		t.Fatalf("runs %d: a result of another OS counts", runs)
 	}
 	kept = append(kept, api.Finding{Rule: "chk-044", Path: "os/windows", Severity: "warning"})
-	if a := Start(x, schema, ev); runs != 2 || a.Kind != cli.Done {
+	if a := Start(x, schema, ev, install.Verify, install.TestedOn()); runs != 2 || a.Kind != cli.Done {
 		t.Fatalf("runs %d, %+v", runs, a)
 	}
 }
