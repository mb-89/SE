package items

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"se/internal/keep"
	"se/internal/testkit/wild"
)

// texts gives "<id>@<line>=<text>" of each requirement of the page.
func textsOf(md string) string {
	var out []string
	for _, r := range Requirements("docs/requirements.md", []byte(md)) {
		out = append(out, fmt.Sprintf("%s@%d=%s", r.ID, r.Line, r.Text))
	}
	return strings.Join(out, "; ")
}

// A requirement is a line, a table row or a section with an ID. A new wrap, a move to another line and a change of a
// status column leave its text as it is; an ID in a code block or in the middle of a paragraph is no requirement.
func TestRequirementsOfAPage(t *testing.T) {
	for md, want := range map[string]string{
		"- R1: a day costs at most 15 euros\n":                                                                           "R1@1=a day costs at most 15 euros",
		"# Fees\n\n* **R1:** a day costs\n  at most   15 euros\n\n* R2 - no fee\n":                                       "R1@3=a day costs at most 15 euros; R2@6=no fee",
		"R1. A day costs\nat most 15 euros.\n\nR1 is hard.\n":                                                            "R1@1=A day costs at most 15 euros.",
		"| ID | Requirement | Status |\n|---|---|---|\n| REQ-FEE-01 | At most 15 euros | open |\n":                       "REQ-FEE-01@3=At most 15 euros",
		"### F31.a Trace\n\nEach one\ntraces.\n\n### F31.b Gap\n\nx\n":                                                   "F31.a@1=Trace Each one traces.; F31.b@6=Gap x",
		"```\n- R1: an example\n```\ntext that names\nR2: in the middle\n":                                               "",
		"| Req | Text |\n|---|---|\n| R1 | a |\n\n## Removed\n\n- R2: gone\n\n| ID | Text |\n|---|---|\n| R3 | gone |\n": "R1@3=a",
		"- UTF-8 is the encoding\n":                                                                                      "",
		"---\nid: F12\nkind: requirement\n---\n\nSE shall do.\n":                                                         "F12@6=SE shall do.",
		"---\nkind: note\ncapability:\n  id: bless\n---\n\n- R1: Send\n  clears.\n":                                      "R1@7=Send clears.",
		"---\nid: D1\nkind: element\n---\n\nA design.\n":                                                                 "",
	} {
		if got := textsOf(md); got != want {
			t.Errorf("%q\n got  %s\n want %s", md, got, want)
		}
	}
}

// The one rule: the index knows each requirement that the reader gives, and the reader takes the head of a table and a
// record as the index does. A page that is no page of requirements defines none with a line.
func TestTheIndexKnowsTheRequirements(t *testing.T) {
	page := "- R1: a line\n\n| Req | Text |\n|---|---|\n| R2 | a row |\n\n## R3 A section\n"
	if got := Parse("docs/requirements.md", []byte(page)).Parts; !slices.Equal(got, []string{"R1", "R2", "R3"}) {
		t.Errorf("a page of requirements defines %v", got)
	}
	if got := Parse("docs/notes.md", []byte(page)).Parts; len(got) != 0 {
		t.Errorf("a page of notes defines %v", got)
	}
	other := "| ID | Text |\n|---|---|\n| F31 | trace |\n\n| F31 | T7 |\n|---|---|\n| F32 | T8 |\n"
	rs := Requirements("docs/notes.md", []byte(other))
	if len(rs) != 1 || rs[0].ID != "F31" || rs[0].Listed || rs[0].Text != "trace" {
		t.Errorf("rows of a page of notes: %+v", rs)
	}
}

// A requirement item has its text in the front matter (PS2.7). It is a requirement whatever its field kind says, its text is
// the statement with the facets, and each lettered facet is an ID of the page.
func TestARequirementItemIsRead(t *testing.T) {
	const page = "---\nid: F44\ntitle: Templates\ntemplate: requirement@708ee71f\nkind: functional\nstatement: SE shall check every item\n" +
		"facets:\n  - letter: a\n    name: Derive\n    text: a person derives a template\n  - letter: d\n    name: Check\n    text: %s\n    traces: [UC4]\ntraces: [UC2, UC10]\n---\n"
	b := []byte(fmt.Sprintf(page, "a wrong field is an error"))
	rs := Requirements("docs/F44.md", b)
	if len(rs) != 1 {
		t.Fatalf("%+v; want one requirement", rs)
	}
	if r := rs[0]; r.Kind != KindRequirement || !r.Listed || r.Text != "SE shall check every item a. Derive: a person derives a template d. Check: a wrong field is an error" ||
		!slices.Equal(r.On, []string{"UC2", "UC10", "UC4"}) {
		t.Errorf("%+v", r)
	}
	if got := Parse("docs/F44.md", b).Parts; !slices.Equal(got, []string{"F44.a", "F44.d"}) {
		t.Errorf("the page defines %v; want its two facets", got)
	}
	if other := Requirements("docs/F44.md", []byte(fmt.Sprintf(page, "a wrong field is a warning"))); other[0].Text == rs[0].Text {
		t.Error("a change of a facet does not change the text of the requirement")
	}
}

// An entry of the RAID register in a file of its own is what its type says, and rests on what it comes from (BD1.2).
func TestARaidEntryIsRead(t *testing.T) {
	ds := Definitions("raid/R9.md", []byte("---\nid: R9\ntemplate: se-std/item/raid\ntype: risk\nstate: open\nfrom: Story 7, UC9; 5.6 walk\n---\n\nIt breaks\n"))
	if len(ds) != 1 || ds[0].Kind != "risk" || ds[0].Listed || ds[0].Text != "It breaks" || !slices.Contains(ds[0].On, "UC9") || !slices.Contains(ds[0].On, "Story 7") {
		t.Errorf("%+v", ds)
	}
}

// A matrix on a page of requirements takes none of them away: a requirement with no test would vanish from the trace.
// serves: F31.b
func TestAMatrixLeavesTheRequirements(t *testing.T) {
	page := []byte("# Requirements\n\n- F1: It pumps.\n\n```pugh\ncriteria: []\n```\n\n- F2: It stops.\n")
	for p, needs := range map[string][]string{"docs/requirements.md": nil, "docs/needs/pump.md": {"docs/needs/"}} {
		var got []string
		for _, d := range Definitions(p, page, needs...) {
			if d.Listed && d.Kind == KindRequirement {
				got = append(got, d.ID)
			}
		}
		if strings.Join(got, " ") != "F1 F2" {
			t.Errorf("%s: the requirements %q; want F1 and F2", p, got)
		}
	}
}

// Each page of this repository gives the same items, fields and headings with the line ends of Windows and with a mark of the byte order.
func TestEveryPageReadsTheSameOnWindows(t *testing.T) {
	n := 0
	err := fs.WalkDir(os.DirFS("../../.."), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && slices.Contains([]string{".git", ".se", "node_modules"}, d.Name()) {
			return fs.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		b, err := os.ReadFile("../../../" + p)
		if err != nil {
			return err
		}
		n++
		said := func(text string) string {
			e := Parse(p, []byte(text))
			j, _ := json.Marshal([]any{e.Fields, e.Body, uncoded(e.Body), Definitions(p, []byte(text))})
			return string(j)
		}
		page := keep.LF(string(b))
		want := said(page)
		if said(strings.ReplaceAll(page, "\n", "\r\n")) != want || said(keep.BOM+page) != want {
			t.Errorf("%s reads as another page", p)
		}
		return nil
	})
	if err != nil || n < 100 {
		t.Fatalf("%d pages, %v", n, err)
	}
}

// The title of a page that has the ID of the page is no second item, which would take the text from the first.
func TestATitleWithTheIDOfItsPageIsThePage(t *testing.T) {
	b := []byte("---\nkind: use-case\nid: UC1\ntraces: [Story 1]\n---\n\n# UC1 Start\n\nMain path: it starts.\n\n## R7 A part\n\nIt is a part.\n")
	ds := Definitions("use-cases/UC01.md", b)
	if len(ds) != 2 || ds[0].ID != "UC1" || !ds[0].Own || ds[0].Title != "Start" || !strings.Contains(ds[0].Text, "it starts") || strings.Contains(ds[0].Text, "a part") {
		t.Fatalf("%+v; want the use case with its text, and its part", ds)
	}
	if ds[1].ID != "R7" || ds[1].Under != "UC1" {
		t.Errorf("%+v; want R7 under UC1", ds[1])
	}
}

// An item can end with its front matter: it has no text below, and nothing breaks.
func TestAnItemWithNoTextBelow(t *testing.T) {
	for _, end := range []string{"---", "---\n", "---\n\n"} {
		ds := Definitions("docs/F1.md", []byte("---\nid: F1\nkind: functional\nstatement: It pumps.\n"+end))
		if len(ds) != 1 || ds[0].ID != "F1" || !ds[0].Own {
			t.Errorf("%q: %+v", end, ds)
		}
	}
}

// The text of an item is read once: a page of a megabyte takes no gigabytes, for the watcher of the items reads it at each change.
func TestALongItemIsReadOnce(t *testing.T) {
	text := []byte("---\nid: F31\n---\n" + strings.Repeat("a line of a text that is long (serves UC1)\n", 20000))
	var got []Requirement
	mb := wild.Takes(func() { got = Definitions("docs/F31.md", text) })
	if mb > 200 || len(got) != 1 || len(got[0].Text) < 20000*29 || len(got[0].On) != 20000 || strings.Contains(got[0].Text, "UC1") {
		t.Errorf("%d MB for %d things; want 200 MB at most, and one with its whole text", mb, len(got))
	}
}
