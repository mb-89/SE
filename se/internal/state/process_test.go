package state

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/resolve"
)

// projectSteps is a project's process in CUE with every field of a step (ST1.9 T2).
const projectSteps = `package model

uses: {
	plan: #Step & {name: "Plan", owns: ["plan.md"], template: "plan", renamed_from: ["p"]}
	build: #Step & {name: "Build", inputs: ["plan"], owns: ["src/"], repeatable: true}
	ship: #Step & {kind: "gate", name: "Ship", inputs: ["build"], owns: ["release.md"], holds: [{in: "release.md", verdict: true}]}
}
`

// T2 (ST1.9 D2): a project's process is the .cue files in process/, read by PS1.1's loader. It gives the steps
// the old TOML reader gave; a fault names its file and line; process/model.toml is no process file.
func TestProjectProcessCUE(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed("process/steps.cue", []byte(projectSteps))
	got, err := Model(tree, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []Step{
		{ID: "plan", Name: "Plan", Inputs: []string{}, Owns: []string{"plan.md"}, RenamedFrom: []string{"p"}, Template: "plan"},
		{ID: "build", Name: "Build", Inputs: []string{"plan"}, Owns: []string{"src/"}, Repeatable: true, RenamedFrom: []string{}},
		{ID: "ship", Name: "Ship", Inputs: []string{"build"}, Owns: []string{"release.md"}, Gate: true, RenamedFrom: []string{},
			Holds: []msg.Hold{{In: "release.md", Verdict: true}}},
	}
	for i := range got {
		// WQ1.1 W3: a step of a CUE process carries the hash of its definition.
		if got[i].DefHash == "" {
			t.Errorf("step %s has no definition hash", got[i].ID)
		}
		if got[i].End != "green" { // a process without chapters asks nothing of the person
			t.Errorf("step %s ends with %q", got[i].ID, got[i].End)
		}
		got[i].DefHash, got[i].End = "", ""
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("steps\n got %+v\nwant %+v", got, want)
	}
	step, err := StepCall(sio.IO{Files: tree}, json.RawMessage(`{"id": "plan"}`))
	if b, _ := json.Marshal(step); err != nil || !strings.Contains(string(b), `"inputs":[]`) {
		t.Errorf("E2.step: %s %v", b, err)
	}

	_ = tree.Seed("process/steps.cue", []byte(strings.Replace(projectSteps, `repeatable: true`, `repeatable: true, colour: "red"`, 1)))
	_, err = Model(tree, nil)
	if _, cause, _, ok := api.AsRefusal(err); !ok || !strings.HasPrefix(cause, "process/steps.cue cannot be read (line ") ||
		!strings.Contains(cause, "colour") {
		t.Errorf("unknown field: %#v", err)
	}
	// PS1.6: the remedy names the file as before the one reader.
	_ = tree.Seed("process/steps.cue", []byte("broken {"))
	_, err = Model(tree, nil)
	if _, _, remedy, ok := api.AsRefusal(err); !ok || remedy != "fix steps.cue; then run the command again" {
		t.Errorf("a syntax error: remedy %q", remedy)
	}

	old := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = old.Seed("process/model.toml", []byte("format = \"process/1\"\n[[step]]\nid = \"x\"\n"))
	got, err = Model(old, nil)
	inst, _ := installedModel(old, process.Small)
	if err != nil || !reflect.DeepEqual(got, inst) {
		t.Errorf("model.toml alone: %+v %v", got, err)
	}
}
