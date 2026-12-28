package checks

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// F37.d: SE says what the work deletes, and what each was for. What moved is not deleted, and what never had a link says so.
func TestTheWorkSaysWhatItDeletes(t *testing.T) {
	start := map[string]string{"docs/requirements.md": "- R4: the exit opens\n", "docs/design/D4.md": design("D4", "R4"), "exit.py": "# serves: D4\n", "notes.txt": "a note\n", "empty.txt": "",
		"docs/design.md": "# Design\n\n- D7: a pump (serves R4)\n- D8: a tank (serves R4)\n", "tests/test_a.py": "# serves: R4\ndef test_a():\n    pass\n\n\n# serves: R4\ndef test_b():\n    pass\n"}
	for name, c := range map[string]struct {
		now  map[string]string // "" for a file that goes
		want string
	}{
		"nothing":             {map[string]string{"notes.txt": "another note\n", "more.txt": "x\n"}, ""},
		"an item and a file":  {map[string]string{"docs/design/D4.md": "", "exit.py": ""}, "D4 (docs/design/D4.md), for R4|exit.py, for D4"},
		"a file with no link": {map[string]string{"notes.txt": ""}, "notes.txt, and no link said what for"},
		"a row, and one that moved to another page": {map[string]string{"docs/design.md": "# Design\n", "more/design.md": "# Design\n\n- D8: a tank (serves R4)\n"},
			"D7 a pump (docs/design.md:3), for R4"},
		"a file that moved":                   {map[string]string{"notes.txt": "", "docs/notes.txt": "a note\n"}, ""},
		"code with another name and a change": {map[string]string{"exit.py": "", "way_out.py": "# serves: D4\nx = 2\n"}, ""},
		"a requirement":                       {map[string]string{"docs/requirements.md": "Nothing.\n"}, "R4 the exit opens (docs/requirements.md:1), still named by D7, D8, D4, tests/test_a.py::test_a, tests/test_a.py::test_b"},
		"a row that tells of it":              {map[string]string{"docs/design/D4.md": "", "log.md": "| ID | What |\n|---|---|\n| D4 | removed |\n"}, "D4 (docs/design/D4.md), for R4"},
		"an empty file is no place":           {map[string]string{"empty.txt": "", "other.txt": " "}, "empty.txt, and no link said what for"},
		"one test of a file":                  {map[string]string{"tests/test_a.py": "# serves: R4\ndef test_a():\n    pass\n"}, "tests/test_a.py::test_b, for R4"},
	} {
		x := ruleWorld(t, start)
		x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) { return map[string]string{}, nil }
		tree, g := x.Files.(*files.Fake), x.VCS.(*vcs.Fake)
		if err := g.CheckoutNew("work"); err != nil {
			t.Fatal(err)
		}
		from, err := g.Tip("HEAD")
		if err != nil {
			t.Fatal(err)
		}
		var ps []string
		for p, text := range c.now {
			if ps = append(ps, p); text == "" {
				tree.Delete(p)
			} else if err := tree.Seed(p, []byte(text)); err != nil {
				t.Fatal(err)
			}
		}
		said := func(work string) string {
			rs, err := Removals(x, from, work)
			if err != nil {
				t.Fatal(name, err)
			}
			var out []string
			for _, r := range rs {
				out = append(out, r.line())
			}
			return strings.Join(out, "|")
		}
		if got := said(""); got != c.want {
			t.Errorf("%s, not committed\n got  %s\n want %s", name, got, c.want)
		}
		if _, err := g.Commit("the work", nil, ps); err != nil {
			t.Fatal(err)
		}
		if got := said("HEAD"); got != c.want {
			t.Errorf("%s\n got  %s\n want %s", name, got, c.want)
		}
		a := Check(x, []string{"--trace"})
		if lines := strings.ReplaceAll(c.want, "|", "\n  "); a.Kind != cli.Done || strings.Contains(a.Result, "this work deletes:\n  "+lines) != (c.want != "") {
			t.Errorf("%s: se check --trace\n%+v", name, a)
		}
	}
}
