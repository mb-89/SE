package state

import (
	"reflect"
	"testing"
)

// stepsFile is the project's process file the tests write (ST1.9).
const stepsFile = "process/steps.cue"

// The installed CUE process gives the steps the old embedded model.toml gave (PS1.1, DEC-U52), written out here
// since ST1.9 removed the TOML reader.
func TestInstalledModelPortedFromTOML(t *testing.T) {
	want := []Step{
		{ID: "kickoff", Name: "Kickoff", Inputs: []string{}, Owns: []string{"ch6/goals.md"}, RenamedFrom: []string{}},
		{ID: "6.1", Name: "Interfaces", Inputs: []string{"kickoff"}, Owns: []string{"ch6/contracts.json"}, RenamedFrom: []string{}},
		{ID: "6.2", Name: "Designs", Inputs: []string{"6.1"}, Owns: []string{"ch6/designs/"}, RenamedFrom: []string{}},
		{ID: "6.3", Name: "Design summary", Inputs: []string{"6.2"}, Owns: []string{"ch6/chapter6.md"}, RenamedFrom: []string{}},
		{ID: "notes", Name: "Notes", Inputs: []string{}, Owns: []string{"notes/"}, Repeatable: true, RenamedFrom: []string{}},
	}
	got, err := installedModel()
	if err != nil {
		t.Fatal(err)
	}
	for i := range got { // the CUE process has a definition hash (WQ1.1); a model.toml has none
		if got[i].DefHash == "" {
			t.Errorf("step %s has no definition hash", got[i].ID)
		}
		got[i].DefHash = ""
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("installed model\n got %+v\nwant %+v", got, want)
	}
}
