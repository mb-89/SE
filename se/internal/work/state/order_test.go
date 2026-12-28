package state

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
)

// ordered is the output of a step with a heading that names the items and the items themselves, as 5.5 asks for them.
func ordered() msg.Hold {
	return msg.Hold{In: "ch5/e/", Sections: []msg.Named{{Name: "Allocation", Says: "which function stands in which element"}},
		Items: &msg.HoldItems{Prefix: "E", Says: "the elements", Saved: true, Labels: []msg.Named{{Name: "Does", Says: "what it does", Example: true}, {Name: "Make", Says: "make or buy", Short: true}}}}
}

// serves: F61.i
// SE prints the headings of an output first and its items last. Who writes in that order names an item before it is defined, and the item stands
// where its labels are: as a list, as a table, and in a file that comes first.
func TestAnItemStandsWhereItsLabelsAre(t *testing.T) {
	const alloc, e1, e2 = "## Allocation\n\nEach function has one place here:\n\n- E1: FN1, FN2\n- E2: FN3\n", "- E1: The clock. Does: it counts 60 seconds down. Make: make\n",
		"- E2: The bell. Does: it rings 3 times at the end. Make: buy\n"
	const short = "- E2: The bell. Does: it rings 3 times at the end.\n"
	const lacks = `E2 of ch5/e/ has no "Make: ...": make or buy`
	for name, c := range map[string]struct {
		files map[string]string
		want  []string
		at    string // the file and the line that the saved form names for E2
	}{
		"the printed order":      {files: map[string]string{"a.md": alloc + "\n## Elements\n\n" + e1 + e2}},
		"a table of the mention": {files: map[string]string{"a.md": "## Allocation\n\n| Element | Functions |\n| --- | --- |\n| E1 | FN1 and FN2 |\n| E2 | FN3 |\n\n## Elements\n\n" + e1 + e2}},
		"a file before":          {files: map[string]string{"allocation.md": alloc, "elements.md": e1 + e2}},
		"the items first":        {files: map[string]string{"a.md": e1 + e2 + "\n" + alloc}},
		"one lacks a label":      {map[string]string{"allocation.md": alloc, "elements.md": e1 + short}, []string{lacks}, "ch5/e/elements.md:2"},
		"no label anywhere":      {map[string]string{"a.md": alloc}, []string{`E1 of ch5/e/ has no "Does: ...": what it does`, `E1 of ch5/e/ has no "Make: ...": make or buy`, `E2 of ch5/e/ has no "Does: ...": what it does`, `E2 of ch5/e/ has no "Make: ...": make or buy`}, "ch5/e/a.md:6"},
		"all in a table":         {files: map[string]string{"a.md": alloc + "\n## Elements\n\n| ID | Name | Does | Make |\n| --- | --- | --- | --- |\n| E1 | The clock | it counts 60 seconds down | make |\n| E2 | The bell | it rings 3 times at the end | buy |\n"}},
		"a table lacks a cell":   {map[string]string{"a.md": alloc + "\n## Elements\n\n| ID | Name | Does | Make |\n| --- | --- | --- | --- |\n| E1 | The clock | it counts 60 seconds down | make |\n| E2 | The bell | it rings 3 times at the end | |\n", "z.md": "# More\n\nWords.\n"}, []string{`E2 of ch5/e/: "Make:" says too little; write make or buy`}, "ch5/e/a.md:13"},
	} {
		f, holds := files.NewFake(files.Rules{}), []msg.Hold{ordered()}
		text := ""
		for p, b := range c.files {
			_ = f.Seed("ch5/e/"+p, []byte(b))
			text = b
		}
		if got, err := Missing(holds, f); err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%s: %v\n%s\nwant\n%s", name, err, strings.Join(got, "\n"), strings.Join(c.want, "\n"))
		}
		saved, err := SavedFaults(holds, holds[0], f) // the check of a saved file says the same
		var says []string
		for p, ls := range saved {
			for _, l := range ls {
				says = append(says, l.Says)
				if at := p + ":" + strconv.Itoa(l.Line); l.ID == "E2" && at != c.at {
					t.Errorf("%s: E2 stands in %s, want %s", name, at, c.at)
				}
			}
		}
		if err != nil || !slices.Equal(says, c.want) {
			t.Errorf("%s, saved: %v %q; want %q", name, err, says, c.want)
		}
		if got := NoExample(holds[0], text); len(c.files) == 1 && c.want == nil && got != nil {
			t.Errorf("%s: no example in %v", name, got)
		}
	}
}

// serves: F61.i
// A result stands where its word is, also when a list above names what was looked at.
func TestAResultStandsWhereItsWordIs(t *testing.T) {
	h := msg.Hold{In: "ch7/r/", Items: &msg.HoldItems{Prefix: "F", Says: "the results", Results: true, Labels: []msg.Named{{Name: "Seen", Says: "what was seen"}}}}
	f := files.NewFake(files.Rules{})
	_ = f.Seed("ch7/r/a.md", []byte("Looked at:\n\n- F1\n- F2\n\n## Results\n\n- F1: Result: pass. Seen: it counted to zero.\n- F2: Result: open. Seen: only the person hears the bell.\n"))
	if got, err := Missing([]msg.Hold{h}, f); err != nil || len(got) > 0 {
		t.Errorf("%v %q", err, got)
	}
	if got := Open([]msg.Hold{h}, f); !slices.Equal(got, []string{"F2 of ch7/r/"}) {
		t.Errorf("open: %q", got)
	}
}
