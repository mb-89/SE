package items

import (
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

// F53.a, F53.b: each reader calls the same items postponed: the mark that the guard and the push see, and the one that the trace leaves out. A part
// of an item marks nothing.
func TestEachReaderKnowsTheSameMarks(t *testing.T) {
	for _, c := range []struct{ name, page, want string }{
		{"a line", "- F1: It counts.\n- F2: Backlogged: too dear\n", "F2: too dear"},
		{"a row", "| ID | Text | Serves |\n|---|---|---|\n| F1 | It counts. | UC1 |\n| F2 | Backlogged: not for the first customer. | UC1 |\n", "F2: not for the first customer."},
		{"a heading", "## F2 Backlogged: later\n\nIt dims.\n", "F2: later"},
		{"a part", "| ID | Text |\n|---|---|\n| F2 | Autonomy. a. One. d. Backlogged: lower rungs. |\n", ""},
		{"a word of it", "- F2: The backlogged: it lists them.\n- F1: See backlogged items.\n", ""},
		{"the whole page", "---\nid: F2\nkind: requirement\nstate: backlogged\nreason: too dear\n---\n\nIt dims.\n", "F2: too dear"},
	} {
		var marks, later []string
		for id, why := range Marks([]byte(c.page)) {
			marks = append(marks, id+": "+why)
		}
		for _, d := range Definitions("docs/requirements.md", []byte(c.page)) {
			if d.Later {
				later = append(later, d.ID)
			}
		}
		id, _, _ := strings.Cut(c.want, ":")
		if strings.Join(marks, "; ") != c.want || strings.Join(later, " ") != id {
			t.Errorf("%s: marked %q, left out %q; want %q", c.name, marks, later, c.want)
		}
	}
}
