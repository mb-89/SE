package items

import (
	"slices"
	"strings"
	"testing"
)

// F53.a: the mark stands in the front matter of an item, with the reason of the person.
func TestTheMarkIsRead(t *testing.T) {
	for _, c := range []struct {
		name, head, reason string
		in                 bool
	}{
		{"no mark", "id: F12\n", "", false},
		{"a mark", "id: F12\nstate: backlogged\nreason: not for the first customer\n", "not for the first customer", true},
		{"a reason in quotes", "id: F12\nstate: backlogged\nreason: 'no: \"money\" # yet'\n", `no: "money" # yet`, true},
		{"no reason", "id: F12\nstate: backlogged\n", "", true},
		{"another state", "id: F12\nstate: open\nreason: later\n", "", false},
		{"a page with no ID is no item", "state: backlogged\n", "", false},
	} {
		for _, eol := range []string{"\n", "\r\n"} {
			b := strings.ReplaceAll("---\n"+c.head+"---\n\nThe lamp dims.\nstate: of the lamp\n", "\n", eol)
			if reason, in := Backlog([]byte(b)); reason != c.reason || in != c.in {
				t.Errorf("%s: %q %v; want %q %v", c.name, reason, in, c.reason, c.in)
			}
		}
	}
}

// A list on a page where the process of the project keeps its requirements is cut too, whatever the name of the page.
func TestTheReviewKnowsThePlacesOfTheRequirements(t *testing.T) {
	const page = "The list.\n\n- F1: It counts.\n- F2: It dims.\n"
	for _, needs := range []string{"wishes/", "wishes/r.md"} {
		if got, keep := Without("wishes/r.md", []byte(page), []string{"F2"}, needs); !keep || string(got) != "The list.\n\n- F1: It counts.\n" {
			t.Errorf("%s: %v\n%s", needs, keep, got)
		}
	}
}

// F53.b: the reviewer of a gate reads a file without what is in the backlog.
func TestTheReviewLeavesTheBranchOut(t *testing.T) {
	const page = `# Requirements

| ID | Text |
|---|---|
| R1 | The lamp shines. |
| R2 | The lamp dims. |

## R3 The fan

It turns.

### R4 The speed

It has three steps.

## R5 The case

It is red.

- R6: a line that goes on
  below it
- R7: the next one
`
	for _, c := range []struct {
		name, path, text string
		clipped          []string
		want             string
		keep             bool
	}{
		{"nothing", "docs/requirements.md", page, nil, page, true},
		{"a row", "docs/requirements.md", page, []string{"R2"}, strings.Replace(page, "| R2 | The lamp dims. |\n", "", 1), true},
		{"a section with all in it", "docs/requirements.md", page, []string{"R3", "R4"},
			strings.Replace(page, page[strings.Index(page, "## R3"):strings.Index(page, "## R5")], "", 1), true},
		{"a section inside goes on", "docs/requirements.md", page, []string{"R3"},
			strings.Replace(page, "## R3 The fan\n\nIt turns.\n\n", "", 1), true},
		{"a line that goes on", "docs/requirements.md", page, []string{"R6"},
			strings.Replace(page, "- R6: a line that goes on\n  below it\n", "", 1), true},
		{"an item", "docs/reqs/F12.md", "---\nid: F12\nkind: requirement\n---\n\nThe lamp dims.\n", []string{"F12"}, "", false},
		{"code", "lamp.py", "# serves: F12\n", []string{"F12", "lamp.py"}, "", false},
		{"other code", "fan.py", "# serves: R3\n", []string{"F12", "lamp.py"}, "# serves: R3\n", true},
	} {
		got, keep := Without(c.path, []byte(c.text), c.clipped)
		if string(got) != c.want || keep != c.keep {
			t.Errorf("%s: %v\n%s\nwant %v\n%s", c.name, keep, got, c.keep, c.want)
		}
	}
}

// F53.d: a page gives what it holds of the backlog: the item that it is, else its facets and the lines of a list that wait. What stands
// inside an item of the backlog is out with it, and is not named twice.
// serves: F53.d
func TestAPageNamesWhatWaits(t *testing.T) {
	const facets = "facets:\n  - letter: a\n    name: Who\n    text: the person.\n  - letter: b\n    name: Rung\n    text: a rung.\n    state: backlogged\n"
	for name, c := range map[string]struct {
		path, text string
		want       []Waiting
	}{
		"an item":        {"reqs/F12.md", "---\nid: F12\ntitle: Cold start\nstate: backlogged\nreason: no customer asks\n---\n\n- F13: It hums.\n", []Waiting{{"F12", "Cold start", "no customer asks"}}},
		"a facet":        {"reqs/F64.md", "---\nid: F64\ntemplate: requirement\nstatement: It asks.\n" + facets + "---\n", []Waiting{{"F64.b", "Rung", ""}}},
		"its item waits": {"reqs/F64.md", "---\nid: F64\ntemplate: requirement\nstate: backlogged\nstatement: It asks.\n" + facets + "---\n", []Waiting{{"F64", "", ""}}},
		"a row":          {"docs/requirements.md", "| ID | Requirement |\n|---|---|\n| F1 | It pumps. |\n| F2 | Backlogged: not defined yet. |\n", []Waiting{{"F2", "", "not defined yet."}}},
		"nothing":        {"docs/requirements.md", "- F1: It pumps the backlogged water.\n", nil},
		"test data":      {"a/testdata/F12.md", "---\nid: F12\nstate: backlogged\n---\n", nil},
	} {
		if got := Waits(c.path, []byte(c.text)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %+v; want %+v", name, got, c.want)
		}
	}
}
