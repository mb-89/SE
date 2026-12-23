package checks

import (
	"bytes"
	"encoding/json"
	"path"
	"regexp"
	"strings"
)

// The test cases that a project keeps as data: a JSON list below a test folder, whose entries have an ID and name what they
// serve. A test of the project runs them, each as a sub-test with the ID of the case, so se test knows the result of each.

// caseExt is the ending of a file of cases.
const caseExt = ".json"

// testFolder is a folder of tests in a path.
var testFolder = regexp.MustCompile(`(?i)(?:^|/)(?:tests?|specs?|__tests__)/`)

// holdsCases says whether the file p can hold cases.
func holdsCases(p string) bool { return path.Ext(p) == caseExt && testFolder.MatchString(p) }

// casesIn gives the cases of the file p that name what they serve, as tests; none for JSON of another form. A case that is
// not written yet is no test: another status than ready, a todo, or a run that calls "pending".
func casesIn(p string, b []byte) []Node {
	if !bytes.Contains(b, []byte(`"serves"`)) {
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(b))
	if at, err := d.Token(); err != nil || at != json.Delim('[') {
		return nil
	}
	var out []Node
	line, read := 1, 0
	for d.More() {
		from := int(d.InputOffset())
		from += len(b[from:]) - len(bytes.TrimLeft(b[from:], ", \t\r\n"))
		line, read = line+bytes.Count(b[read:from], []byte("\n")), from
		var raw json.RawMessage
		if d.Decode(&raw) != nil {
			return nil
		}
		var c struct {
			ID, Status, Todo string
			Serves           []string
			Run              struct{ Call string }
		}
		if json.Unmarshal(raw, &c) != nil || c.ID == "" || c.Status != "ready" || c.Todo != "" || c.Run.Call == "pending" {
			continue
		}
		var text bytes.Buffer
		_ = json.Compact(&text, raw) // its form is no change of the case
		n := Node{ID: p + "::" + c.ID, Kind: kindTest, Path: p, Line: line, Hash: hashOf(text.String()), Name: c.ID}
		for _, id := range c.Serves {
			n.rests(id, "serves")
		}
		if len(n.On) > 0 {
			out = append(out, n)
		}
	}
	return out
}

// CaseOf gives the ID of the case that the test id names ("<file>.json::<case>"); "" for a test of code.
func CaseOf(id string) string {
	if file, name, _ := strings.Cut(id, "::"); path.Ext(file) == caseExt {
		return name
	}
	return ""
}
