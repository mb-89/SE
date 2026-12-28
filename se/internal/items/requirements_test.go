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
)

// se: reads ../../../*.md ../../../stories ../../../use-cases ../../../requirements ../../../board-export ../../../prelim ../../../docs ../../../ch?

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
	if got := parse("docs/requirements.md", []byte(page)).Parts; !slices.Equal(got, []string{"R1", "R2", "R3"}) {
		t.Errorf("a page of requirements defines %v", got)
	}
	if got := parse("docs/notes.md", []byte(page)).Parts; len(got) != 0 {
		t.Errorf("a page of notes defines %v", got)
	}
	for _, head := range []string{"---\nstate: draft\n---\n\n", "---\nid: X1\nkind: requirement\nstate: draft\n---\n\n"} { // a draft lists nothing
		if got := parse("docs/requirements.md", []byte(head+page)).Parts; len(got) != 0 {
			t.Errorf("a draft defines %v", got)
		}
	}
	// the title of a page names its own item again: that is one thing, with the text below it
	own := Definitions("use-cases/UC05.md", []byte("---\nid: UC5\nkind: use-case\ntraces: [Story 3.1]\n---\n\n# UC5 Change it\n\nMain path: type it.\n\n## R7 A part\n\nMore.\n"))
	if len(own) == 0 || own[0].ID != "UC5" || !own[0].Own || !strings.Contains(own[0].Text, "Main path: type it.") || slices.ContainsFunc(own[1:], func(r Requirement) bool { return r.ID == "UC5" }) {
		t.Errorf("a page with its ID in the title: %+v", own)
	}
	// the packages of the work are items of the design, by the page that lists them, whatever a later page says of them
	packages := Definitions("ch6/work-packages/packages.md", []byte("# Work packages\n\n- W1: Read the loans.\n  Element: E1.\n  Serves: F4.\n"))
	if len(packages) != 1 || packages[0].Kind != KindDesign || !packages[0].Listed || !slices.Contains(packages[0].On, "F4") {
		t.Errorf("a page of work packages: %+v", packages)
	}
	other := "| ID | Text |\n|---|---|\n| F31 | trace |\n\n| F31 | T7 |\n|---|---|\n| F32 | T8 |\n"
	rs := Requirements("docs/notes.md", []byte(other))
	if len(rs) != 1 || rs[0].ID != "F31" || rs[0].Listed || rs[0].Text != "trace" {
		t.Errorf("rows of a page of notes: %+v", rs)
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
			e := parse(p, []byte(text))
			j, _ := json.Marshal([]any{e.Fields, e.Body, headings(e.Body), uncoded(e.Body), Definitions(p, []byte(text))})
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

// A requirement in a file of its own: its text is what stands before the first heading, and its parts are the lines a, b, c of
// it. What nobody decided yet stands below, and is no text and no part of it (F31.a).
func TestARequirementOfItsOwn(t *testing.T) {
	const page = "---\nid: F31\ntemplate: se-std/item/requirement%s\nkind: requirement\ntype: functional\nfrom: [Lean output, UC4, A5]\n---\n\n" +
		"SE shall trace:\n\na. Design: each element.\n\nb. Tests: each test.\n\n## Verification\n\na, b. Inspection\n\n## Why\n\nIt shows. d. More\n\n" +
		"## Proposed, not decided\n\n- c. Orphans: SE names them, see F99.\n\n### F31.e More\n"
	for _, version := range []string{"", "@1.0.0"} {
		b := []byte(fmt.Sprintf(page, version))
		rs := Requirements("requirements/F31.md", b)
		if len(rs) != 1 || rs[0].Kind != KindRequirement || !rs[0].Listed || !rs[0].Own || rs[0].Text != "SE shall trace: a. Design: each element. b. Tests: each test." ||
			!slices.Equal(rs[0].On, []string{"Lean output", "UC4", "A5"}) {
			t.Errorf("%+v", rs)
		}
		if got := parse("requirements/F31.md", b).Parts; !slices.Equal(got, []string{"F31.a", "F31.b"}) {
			t.Errorf("the parts are %v", got)
		}
	}
	row := "# Requirements\n\n| ID | Requirement | Kind, phase | Verification, pass | Why | From | Adds |\n|---|---|---|---|---|---|---|\n" +
		"| F31 | SE shall trace:<br>a. Design: each element.<br>b. Tests: each test. | Functional, 5a | a, b. Inspection | It shows | Lean output, UC4, A5 | Two |\n"
	if rs := Requirements("work.md", []byte(row)); len(rs) != 1 || strings.ReplaceAll(rs[0].Text, "<br>", " ") != "SE shall trace: a. Design: each element. b. Tests: each test." {
		t.Errorf("a row says something else than the file: %+v", rs)
	}
	if rs := Requirements("requirements/F47.md", []byte("---\nid: F47\ntemplate: se-std/item/requirement\nkind: requirement\n---\n\nBacklogged: not yet. SE shall do.\n")); len(rs) != 1 || !rs[0].Later {
		t.Errorf("a requirement that waits: %+v", rs)
	}
}

// An entry of the RAID register in a file of its own is what its type says, and rests on what it comes from (F22.c, F44.c).
func TestARaidEntryOfItsOwn(t *testing.T) {
	ds := Definitions("raid/R9.md", []byte("---\nid: R9\ntemplate: se-std/item/raid\ntype: risk\nstate: open\nfrom: Story 7, UC9; 5.6 walk\ntripwire: UC8 breaks\n---\n\nIt breaks\n\n## Proposed, not decided\n\nIt burns\n"))
	if len(ds) != 1 || ds[0].Kind != "risk" || ds[0].Listed || ds[0].Text != "It breaks" || !slices.Contains(ds[0].On, "UC9") || !slices.Contains(ds[0].On, "Story 7") || slices.Contains(ds[0].On, "UC8") {
		t.Errorf("%+v", ds)
	}
}
