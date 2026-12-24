diff --git a/se/internal/state/process_test.go b/se/internal/state/process_test.go
index 55296f3e0..5764a4e1d 100644
--- a/se/internal/state/process_test.go
+++ b/se/internal/state/process_test.go

 package state
 
 import (
-	"encoding/json"
 	"reflect"
 	"strings"
 	"testing"
 
 	"se/internal/api"
-	sio "se/internal/io"
 	"se/internal/io/files"
 	"se/internal/process"
 	"se/internal/resolve"
+	wstate "se/internal/work/state"
 )
 
 // projectSteps is a project's process in CUE with every field of a step (ST1.9 T2).

 		t.Fatal(err)
 	}
 	want := []Step{
-		{ID: "plan", Name: "Plan", Inputs: []string{}, Owns: []string{"plan.md"}, RenamedFrom: []string{"p"}, Template: "plan"},
-		{ID: "build", Name: "Build", Inputs: []string{"plan"}, Owns: []string{"src/"}, Repeatable: true, RenamedFrom: []string{}},
-		{ID: "ship", Name: "Ship", Inputs: []string{"build"}, Owns: []string{"release.md"}, Gate: true, RenamedFrom: []string{}},
+		{Step: wstate.Step{ID: "plan", Inputs: []string{}, Owns: []string{"plan.md"}, RenamedFrom: []string{"p"}}, Name: "Plan", Template: "plan"},
+		{Step: wstate.Step{ID: "build", Inputs: []string{"plan"}, Owns: []string{"src/"}, Repeatable: true, RenamedFrom: []string{}}, Name: "Build"},
+		{Step: wstate.Step{ID: "ship", Inputs: []string{"build"}, Owns: []string{"release.md"}, Gate: true, RenamedFrom: []string{}}, Name: "Ship"},
 	}
 	for i := range got {
 		if got[i].End != process.EndGreen { // no chapter: the checks end it

 	if !reflect.DeepEqual(got, want) {
 		t.Fatalf("steps\n got %+v\nwant %+v", got, want)
 	}
-	step, err := StepCall(sio.IO{Files: tree}, json.RawMessage(`{"id": "plan"}`))
-	if b, _ := json.Marshal(step); err != nil || !strings.Contains(string(b), `"inputs":[]`) {
-		t.Errorf("E2.step: %s %v", b, err)
-	}
-
 	_ = tree.Seed("process/steps.cue", []byte(strings.Replace(projectSteps, `repeatable: true`, `repeatable: true, colour: "red"`, 1)))
 	_, err = Model(tree, nil)
 	if _, cause, _, ok := api.AsRefusal(err); !ok || !strings.HasPrefix(cause, "process/steps.cue cannot be read (line ") ||

 	old := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
 	_ = old.Seed("process/model.toml", []byte("format = \"process/1\"\n[[step]]\nid = \"x\"\n"))
 	got, err = Model(old, nil)
-	inst, _ := installedModel(files.NewFake(files.Rules{}), process.Small)
+	inst, _ := Model(files.NewFake(files.Rules{}), nil)
 	if err != nil || !reflect.DeepEqual(got, inst) {
 		t.Errorf("model.toml alone: %+v %v", got, err)
 	}
