package items

import (
	"strings"
	"testing"
)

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
