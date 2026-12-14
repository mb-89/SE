package state

import (
	"reflect"
	"testing"
)

// oldInstalled is the old embedded model.toml, removed by PS1.1 (DEC-U52). The CUE process must give the same steps.
const oldInstalled = `format = "process/1"
[[step]]
id = "kickoff"
name = "Kickoff"
inputs = []
owns = ["ch6/goals.md"]
[[step]]
id = "6.1"
name = "Interfaces"
inputs = ["kickoff"]
owns = ["ch6/contracts.json"]
[[step]]
id = "6.2"
name = "Designs"
inputs = ["6.1"]
owns = ["ch6/designs/"]
[[step]]
id = "6.3"
name = "Design summary"
inputs = ["6.2"]
owns = ["ch6/chapter6.md"]
[[step]]
id = "notes"
name = "Notes"
inputs = []
owns = ["notes/"]
repeatable = true
`

func TestInstalledModelPortedFromTOML(t *testing.T) {
	want, err := parseModel("old", []byte(oldInstalled))
	if err != nil {
		t.Fatal(err)
	}
	got, err := installedModel()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("installed model\n got %+v\nwant %+v", got, want)
	}
}
