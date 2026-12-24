diff --git a/se/internal/state/format.go b/se/internal/state/session/session.go
similarity index 29%
rename from se/internal/state/format.go
rename to se/internal/state/session/session.go
index f484a8cf8..87a877ae5 100644
--- a/se/internal/state/format.go
+++ b/se/internal/state/session/session.go

-package state
+// Package session is what a session does with the steps of the process: it starts, reads the state, ends a step, hands over, and
+// makes a new project. The parts of E2 that others only read stand in se/internal/state.
+package session
 
 import (
 	"se/internal/api"
 	"se/internal/cli"
 	"se/internal/errid"
+	"se/internal/state"
 )
 
-// Newer is a stored file in a newer major format than this SE reads (C41).
-type Newer = api.Newer
-
-// CheckFormat checks the format a reader met against the one it reads (api.CheckFormat).
-func CheckFormat(got, want string) error { return api.CheckFormat(got, want) }
+// owner is the module that the files of a session belong to: the one of the change requests.
+const owner = "work"
 
 // unreadable answers a stored file that cannot be read: a newer major or content SE cannot read is a refusal (C41
 // use 2, C43 use 2), anything else SE's failure with the remedy.

 	}
 	return cli.Fail(errid.StateRead, err.Error(), remedy)
 }
+
+// cannotRead is SE's own failure to read something of a step; run is the command that tries once more.
+func cannotRead(what string, err error, run string) cli.Answer {
+	return cli.Fail(errid.StateRead, "cannot read "+what+" ("+err.Error()+")", "run "+run+" again")
+}
+
+// notDone refuses the end of the step: what stops it, and what to do before se <step>.
+func notDone(id errid.ID, s state.Step, cause, remedy string) *cli.Answer {
+	a := cli.Refuse(id, "step "+s.ID+" is not done; nothing committed: "+cause, remedy+", then se "+s.ID)
+	return &a
+}
+
+// ids gives the ids of the steps.
+func ids(model []state.Step) []string {
+	out := make([]string, len(model))
+	for i, s := range model {
+		out[i] = s.ID
+	}
+	return out
+}
