package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"se/internal/testkit/golden"
)

// sampleProject is a se.yaml that sets one key of each type, in the place of its module (ST1.8).
const sampleProject = `components:
  se:
    config:
      checks:
        tests:
          quiet: 7
          background: "on"
        finding:
          prose:
            sentence: error
        guard:
          no-example:
            value: warn
            why: the old requirements have no examples yet
      work:
        plan:
          repos: [mb-89/SE, mb-89/other]
          deadline: "2027-01-31"
      learn:
        private:
          list: ~/.se/other.local
project:
  name: Sample
`

const sameValuesGolden = "testdata/same-values.json"

// snapshot resolves the built-in manifests with the sample se.yaml and one session setting.
func snapshot(t *testing.T) []byte {
	t.Helper()
	given, probs := ParseProject([]byte(sampleProject))
	ss, more := Resolve(builtinParams(t), given, []Override{{Key: "release.branch", Value: "next", By: "person"}})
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
	var rows []row
	for _, s := range ss {
		rows = append(rows, row{s.Key, s.Value, s.Source, s.By, s.Why})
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
