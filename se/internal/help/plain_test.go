package help

import (
	"testing"

	sio "se/internal/io/port"
)

// The plain questions of new users lead to one entry that answers them, and to no list of rules.
func TestPlainQuestionsHaveAnAnswer(t *testing.T) {
	ms, err := EntriesOf(sio.Value{})
	if err != nil {
		t.Fatal(err)
	}
	es := append(append(ms, DocumentEntries()...), TemplateEntries(set(t))...)
	for q, topic := range map[string]string{
		"how does SE work":                        "SE works",
		"how do I add a requirement?":             "add requirement",
		"how do I drop a requirement":             "drop requirement",
		"how do I reset a setting":                "reset setting",
		"how do I switch off a rule":              "switch rule",
		"how do I change the level of a finding?": "finding level",
		"rules":                    "rules",
		"how do I add a component": "add component",
		"how do I add the flow tool to a project": "add flow tool",
		"undo":                       "undo",
		"how do I leave SE":          "leave SE",
		"checkpoint":                 "checkpoint",
		"what does green mean":       "green",
		"how do I continue my work":  "continue work",
		"worker":                     "worker",
		"where is the call listener": "call listener",
		"house rules":                "house rules",
		"how do I remove SE?":        "remove SE",
		"how do I change a setting for this chat?": "change setting",
		"review copy": "review copy",
		"how do I export my design for a review as a copy": "review copy",
	} {
		if a := Answer(es, q); a.Link != "se help "+topic {
			t.Errorf("%s: %q %q %v; want the entry %s", q, a.Link, a.Text, a.Lines, topic)
		}
	}
}
