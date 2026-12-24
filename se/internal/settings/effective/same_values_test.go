package effective

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/settings"
	"se/internal/testkit/golden"
)

// sampleProject is a se.yaml that sets one key of each type, in the place of its module (ST1.8).
const sampleProject = `components:
  se:
    config:
      sentinel:
        tests:
          quiet: 7
          background: "on"
      work:
        plan:
          deadline: "2027-01-31"
      learn:
        private:
          list: ~/.se/other.local
project:
  name: Sample
rule:
  chk-009:
    level: error
  chk-120:
    level:
      value: warning
      why: the old requirements have no examples yet
`

const sameValuesGolden = "testdata/same-values.golden.json"

// snapshot resolves the built-in manifests with the sample se.yaml and one session setting. It gives what is not at its default; each
// other value is held to the fixture of the defaults, which has them all.
func snapshot(t *testing.T) []byte {
	t.Helper()
	given, probs := settings.ParseProject([]byte(sampleProject))
	ss, more := Resolve(builtinParams(t), nil, given, map[string]settings.Entry{"learn.retro_every": {Value: 9, By: "person"}})
	if probs = append(probs, more...); len(probs) > 0 {
		t.Fatal(probs)
	}
	type row struct {
		Key    string
		Value  any
		Source string
		By     string
		Why    string
	}
	of := map[string]any{}
	for _, m := range kit.Load(t, defaultFixture) {
		d := m.(*msg.Settings)
		of[d.Key] = d.Value
	}
	var rows []row
	for _, s := range ss {
		if s.Source != "default" {
			rows = append(rows, row{s.Key, s.Value, s.Source, s.By, s.Why})
		} else if d, ok := of[s.Key]; !ok || fmt.Sprint(s.Value) != fmt.Sprint(d) {
			t.Errorf("%s is %v beside the settings of the project; its default is %v", s.Key, s.Value, d)
		}
	}
	b, err := json.MarshalIndent(rows, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	return append(b, '\n')
}

// T1 (card): every registered parameter resolves to the same value and source as before the schemas: with no
// se.yaml (the all-defaults fixture, TestContractWritesTheDefault), with a sample se.yaml and with a session setting.
func TestSameValuesAndSources(t *testing.T) {
	got := snapshot(t)
	if golden.Renew() {
		if err := os.WriteFile(filepath.FromSlash(sameValuesGolden), got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(filepath.FromSlash(sameValuesGolden))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("the values or sources changed; got\n%s\nwant\n%s", got, want)
	}
}
