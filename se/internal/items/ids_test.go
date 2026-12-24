package items

import (
	"slices"
	"testing"
)

// Only a definition makes an ID known: a removed item that a page still mentions is no item of the project.
func TestAMentionIsNoDefinition(t *testing.T) {
	for name, c := range map[string]struct {
		text string
		want []string
	}{
		"a register":                    {"| ID | Requirement |\n|---|---|\n| F31 | trace |\n| F32 | link |\n", []string{"F31", "F32"}},
		"a register in bold":            {"| **ID** | Requirement |\n|---|---|\n| F31 | trace |\n", []string{"F31"}},
		"a record":                      {"# Records\n\n### DEC-U81 Every error has an ID\n", []string{"DEC-U81"}},
		"the parts of a record":         {"## DEC-U81 Doors\n\n### Removed words\n\n### DEC-U82 Keys\n", []string{"DEC-U81", "DEC-U82"}},
		"a bug list":                    {"# Bugs\n\n| Item | Bug |\n|---|---|\n| F31 | the trace is lost |\n", nil},
		"a bug list with an ID column":  {"## Known bugs\n\n| ID | Text |\n|---|---|\n| F31 | the trace is lost |\n", nil},
		"a removal record":              {"| ID | Removed in | Why |\n|---|---|---|\n| F31 | CR-4 | not needed |\n", nil},
		"a list under a removal":        {"## Removed requirements\n\n| ID | Requirement |\n|---|---|\n| F31 | trace |\n", nil},
		"a heading under a removal":     {"## Removed requirements\n\n### DEC-U1 Doors\n\n## Records\n\n### DEC-U2 Keys\n", []string{"DEC-U2"}},
		"a heading that says removed":   {"### DEC-U1 Doors (removed)\n", nil},
		"a line with seven signs":       {"####### DEC-U1 Doors\n", nil},
		"a heading of six signs":        {"###### DEC-U1 Doors\n", []string{"DEC-U1"}},
		"a heading of one part":         {"### F31 crashes at start\n", nil},
		"the facets of a row":           {"| ID | Text |\n|---|---|\n| F31 | SE traces:<br>a. Design.<br>b. Tests, see `c. x`. |\n", []string{"F31", "F31.a", "F31.b"}},
		"the facets of a section":       {"### DEC-U1 Doors\n\na. One.\n\n## Other\n\nb. Two.\n", []string{"DEC-U1", "DEC-U1.a"}},
		"a quarter of a year":           {"## Q4 2025 results\n", nil},
		"a row with no table head":      {"| F31 | trace |\n", nil},
		"decisions counted from 1":      {"| # | Decision |\n|---|---|\n| D1 | doors |\n", nil},
		"a table in a code block":       {"```\n| ID | Text |\n|---|---|\n| F31 | trace |\n### F32 Link\n```\n", nil},
		"a table in a longer block":     {"````\n```\n| ID | Text |\n|---|---|\n| F31 | trace |\n```\n### DEC-U1 Link\n````\n", nil},
		"a register with Windows lines": {"| ID | Text |\r\n|---|---|\r\n| F31 | trace |\r\n### DEC-U1 Link\r\n", []string{"DEC-U1", "F31"}},
	} {
		if got := Parse("docs/a.md", []byte(c.text)).Parts; !slices.Equal(got, c.want) {
			t.Errorf("%s: %v; want %v", name, got, c.want)
		}
	}
}
