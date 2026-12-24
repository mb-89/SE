package retro

import (
	"strings"
	"testing"
)

// F22.g, F32.b: a sentence with two homes is found in texts, comments and messages, whatever its line breaks, its case and its marks are.
// serves: F22.g
func TestTheSameSentenceInTwoFiles(t *testing.T) {
	const fact = "The pump never runs above 80 percent of its full speed."
	for name, c := range map[string]struct {
		files map[string][]byte
		want  string
	}{
		"two texts":                 {map[string][]byte{"a.md": []byte("# A\n\n" + fact + "\n"), "b.md": []byte("- Yes. The **pump** never runs\n  above 80 percent of its full speed.\n")}, "a.md:3 b.md:1"},
		"a cell and a comment":      {map[string][]byte{"a.md": []byte("| Fact |\n|---|\n| " + fact + " |\n"), "p.go": []byte("package p\n\n// Run runs. The pump never runs above\n// 80 percent of its full speed.\nfunc Run() {}\n")}, "a.md:3 p.go:3"},
		"two messages":              {map[string][]byte{"p.go": []byte("package p\n\nvar a = \"" + fact + "\"\n"), "q.go": []byte("package q\n\nvar b = \"" + fact + "\"\n")}, "p.go:3 q.go:3"},
		"one file says it twice":    {map[string][]byte{"a.md": []byte(fact + "\n\n" + fact + "\n")}, ""},
		"a short form":              {map[string][]byte{"a.md": []byte("None was found.\n"), "b.md": []byte("None was found.\n")}, ""},
		"code, front matter, tests": {map[string][]byte{"a.md": []byte("---\npass: " + fact + "\n---\n```\n" + fact + "\n```\n"), "b.md": []byte(fact + "\n"), "p_test.go": []byte("package p\n\n// " + fact + "\n")}, ""},
		"a message in parts":        {map[string][]byte{"p.go": []byte("package p\n\nvar a = n + \" says that the pump never runs \" +\n\t\"above 80 percent\"\n"), "q.go": []byte("package q\n\nvar b = m + \" says that the pump never runs above 80 percent\"\n")}, "p.go:3 q.go:3"},
		"code on one line":          {map[string][]byte{"a.md": []byte("```x```\n\n" + fact + "\n"), "b.md": []byte(fact + "\n")}, "a.md:3 b.md:1"},
		"code by its indent":        {map[string][]byte{"a.md": []byte("# A\n\n    " + fact + "\n"), "b.md": []byte(fact + "\n")}, ""},
		"a path":                    {map[string][]byte{"p.go": []byte("package p\n\nvar a = \"a.com/b-c/d-e/v2/f/g/h\"\n"), "q.go": []byte("package q\n\nvar b = \"a.com/b-c/d-e/v2/f/g/h\"\n")}, ""},
		"a folder of test data":     {map[string][]byte{"testdata/a.md": []byte(fact), "b.md": []byte(fact)}, ""},
	} {
		var got []string
		for _, x := range Texts(c.files, nil).Twice {
			got = append(got, x.Places...)
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("%s: %q; want %q", name, g, c.want)
		}
	}
	if p := Texts(map[string][]byte{"a.md": []byte(fact), "docs/b.md": []byte(fact)}, []string{"docs/**"}); len(p.Twice) > 0 {
		t.Errorf("an ignored path is read: %+v", p)
	}
}

// F22.g: a text that counts the list or the table below it is found, and first the one whose count is wrong today.
// serves: F22.g
func TestACountOfWhatStandsBelow(t *testing.T) {
	table := "| a |\n|---|\n| 1 |\n| 2 |\n| 3 |\n"
	for name, c := range map[string]struct {
		text       string
		says, have int
	}{
		"a table that grew":        {"This table has 2 entries.\n\n" + table, 2, 3},
		"a list, in a word":        {"There are three ways:\n- a\n  - more of a\n- b\n- c\n", 3, 3},
		"a noun with a word to it": {"SE has four prose rules:\n\n1. a\n2. b\n\n3. c\n", 4, 3},
		"no count":                 {"The ways:\n- a\n- b\n", 0, 0},
		"a count of another thing": {"It costs 2 euros. The ways:\n- a\n- b\n", 0, 0},
		"two tables":               {"There are two rows:\n\n| a |\n|---|\n| 1 |\n| 2 |\n\n| b |\n|---|\n| 3 |\n", 2, 2},
		"two lists":                {"There are two ways:\n- a\n- b\n\n1. c\n2. d\n", 2, 2},
		"nothing below":            {"There are three ways.\n\n## Next\n\n- a\n", 0, 0},
		"a number of an ID":        {"PS5.3 Notes before a gate:\n- a\n- b\n", 0, 0},
		"a sentence of its own":    {"Three sessions ask all the time.\n\n- a\n- b\n", 0, 0},
		"a paragraph in between":   {"There are three ways.\n\nSee here:\n\n- a\n", 0, 0},
	} {
		got := Texts(map[string][]byte{"a.md": []byte("# A\n\n" + c.text)}, nil).Told
		switch {
		case c.says == 0 && len(got) > 0:
			t.Errorf("%s: %+v; want none", name, got)
		case c.says > 0 && (len(got) != 1 || got[0].Says != c.says || got[0].Has != c.have || got[0].Place != "a.md:3"):
			t.Errorf("%s: %+v; want %d and %d", name, got, c.says, c.have)
		}
	}
	got := Texts(map[string][]byte{"a.md": []byte("Three ways:\n- a\n- b\n- c\n"), "b.md": []byte("Two rows:\n\n" + table)}, nil).Told
	if len(got) != 2 || got[0].Place != "b.md:1" {
		t.Errorf("the wrong count does not come first: %+v", got)
	}
}

// F22.g: a file that nobody could read is named, so that its silence is no "nothing found".
// serves: F22.g
func TestAFileThatIsNotReadIsNamed(t *testing.T) {
	p := Texts(map[string][]byte{"a.md": make([]byte, 1<<20+1), "b.go": []byte("no Go"), "c.md": []byte("Fine.\n")}, nil)
	if strings.Join(p.Unread, " ") != "a.md b.go" {
		t.Errorf("%q", p.Unread)
	}
	if page := Vault(Report{Number: 3, Overhaul: &Overhaul{Prose: p}})["facts-in-two-places.md"]; !strings.Contains(page, "do not parse: a.md, b.go") {
		t.Errorf("the chapter names no unread file:\n%s", page)
	}
}

// F22.g: the overhaul has a chapter with both, and a retro has none.
// serves: F22.g
func TestTheOverhaulNamesTheFactsInTwoPlaces(t *testing.T) {
	r := Report{Number: 3, Overhaul: &Overhaul{Why: "it was asked for", Prose: Prose{Twice: []Twice{{"The pump | stops.", []string{"a.md:1", "b.md:2"}}}, Told: []Told{{"a.md:3", "This table has 4 entries.", 4, 5}}}}}
	page := Vault(r)["facts-in-two-places.md"]
	for _, want := range []string{"1 sentence stands in more than one file, and 1 count may differ from what stands below", "| The pump \\| stops. | `a.md:1`, `b.md:2` |", "| `a.md:3` | This table has 4 entries. | 4 | 5 |"} {
		if !strings.Contains(page, want) {
			t.Errorf("the chapter lacks %q:\n%s", want, page)
		}
	}
	r.Overhaul = nil
	if _, there := Vault(r)["facts-in-two-places.md"]; there {
		t.Error("a retro has the chapter of the overhaul")
	}
}
