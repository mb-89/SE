package checks

import (
	"bytes"
	"encoding/json"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// The test cases that a project keeps as data: a YAML list below a test folder, whose entries have an ID and name what they
// serve. A test of the project runs them, each as a sub-test with the ID of the case, so se test knows the result of each.

// caseExt is the ending of a file of cases.
const caseExt = ".yaml"

// testFolder is a folder of tests in a path.
var testFolder = regexp.MustCompile(`(?i)(?:^|/)(?:tests?|specs?|__tests__)/`)

// holdsCases says whether the file p can hold cases.
func holdsCases(p string) bool { return path.Ext(p) == caseExt && testFolder.MatchString(p) }

// casesIn gives the cases of the file p that name what they serve, as tests; none for YAML of another form. A case that is
// not written yet is no test: another status than ready, a todo, or a run that calls "pending".
func casesIn(p string, b []byte) []Node {
	var cases []yaml.Node
	if !bytes.Contains(b, []byte("serves")) || yaml.Unmarshal(b, &cases) != nil {
		return nil
	}
	var out []Node
	for i := range cases {
		var c struct {
			ID, Status, Todo string
			Serves           []string
			Run              struct{ Call string }
		}
		var all any
		if cases[i].Decode(&c) != nil || cases[i].Decode(&all) != nil || c.ID == "" || c.Status != "ready" || c.Todo != "" || c.Run.Call == "pending" {
			continue
		}
		text, err := json.Marshal(all) // its form and its comments are no change of the case
		if err != nil {
			continue
		}
		n := Node{ID: p + "::" + c.ID, Kind: kindTest, Path: p, Line: cases[i].Line, Hash: hashOf(string(text)), Name: c.ID}
		for _, id := range c.Serves {
			n.rests(id, "serves")
		}
		if len(n.On) > 0 {
			out = append(out, n)
		}
	}
	return out
}

// CaseOf gives the ID of the case that the test id names ("<file>.yaml::<case>"); "" for a test of code.
func CaseOf(id string) string {
	if file, name, _ := strings.Cut(id, "::"); path.Ext(file) == caseExt {
		return name
	}
	return ""
}
