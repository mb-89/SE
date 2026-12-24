package checks

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"se/internal/checks/store"
)

// remedyTurn is one turn of who follows SE: the words of the remedy that it goes by, and the files as it then writes them.
type remedyTurn struct {
	says  string
	files map[string]string
}

// A remedy ends: who does what SE proposes gets no next finding for it. Each case plants one of the most common findings and
// follows the remedies word by word. What stands at the end has no finding left.
// serves: F29.a
func TestEachRemedyEnds(t *testing.T) {
	const story, req = "---\nid: S1\nkind: story\n---\n\nA driver parks.\n", "---\nid: R1\nkind: requirement\ntraces: [S1]\n---\n\nThe first hour is free.\n"
	const full = "project: {name: fee}\ncomponents: {se: {config: {process: {process.size: full}}}}\n"
	need := func(check string) map[string]string {
		return map[string]string{"docs/need.md": "# Need\n\n- R1: the first hour is free\n  - Check: " + check + "\n", "fee.py": "# serves: R1\nx = 1\n"}
	}
	page := func(text string) map[string]string { return map[string]string{"docs/a.md": "# A\n\n" + text} }
	one := func(p, text string) map[string]string { return map[string]string{p: text} }
	for name, c := range map[string]struct {
		start map[string]string
		turns []remedyTurn
	}{
		"code and no item, in the full process": {map[string]string{"se.yaml": full, "fee.py": "x = 1\n"}, []remedyTurn{
			{"a page such as docs/stories/S1.md with the front matter id: S1 and kind: story", one("docs/stories/S1.md", story)},
			{"add the comment line serves: <id>", one("fee.py", "# serves: S1\nx = 1\n")}}},
		"code and no item": {one("fee.py", "x = 1\n"), []remedyTurn{
			{"a line - R1: <what it must do> in docs/need.md; then name it in the code with the comment line serves: R1", need("park for 1 hour and see 0 euros")}}},
		"a requirement with no example": {need("look whether it is free"), []remedyTurn{
			{"write in its check one input and the output you expect", need("park for 1 hour and see 0 euros")}}},
		"a table with no header": {page("| a | 1 |\n| b | 2 |\n"), []remedyTurn{
			{`add the header "| Key | Value |"`, page("| Key | Value |\n|---|---|\n| a | 1 |\n| b | 2 |\n")}}},
		"code that serves what nobody wrote": {one("fee.py", "# serves: S1\nx = 1\n"), []remedyTurn{
			{"or write the first one: a page such as docs/stories/S1.md", one("docs/stories/S1.md", story)}}},
		"a requirement alone": {one("docs/requirements/R1.md", strings.Replace(req, "traces: [S1]\n", "", 1)), []remedyTurn{
			{"an item with nothing above it is a story: write kind: story", one("docs/requirements/R1.md", strings.Replace(story, "S1", "R1", 1))}}},
		"a requirement of a story that is not there": {one("docs/requirements/R1.md", req), []remedyTurn{
			{"an item with nothing above it is a story", one("docs/stories/S1.md", story)}}},
		"a test of no requirement": {map[string]string{"docs/stories/S1.md": story, "docs/requirements/R1.md": req, "tests/test_a.py": "# serves: S1\ndef test_a():\n    pass\n"}, []remedyTurn{
			{"write above each test the comment line serves: <id>, with the ID of its requirement", one("tests/test_a.py", "# serves: R1\ndef test_a():\n    pass\n")}}},
		"a requirement that nothing serves": {map[string]string{"docs/stories/S1.md": story, "docs/requirements/R1.md": req,
			"docs/requirements/R2.md": strings.Replace(req, "R1", "R2", 1), "fee.py": "# serves: R1\nx = 1\n"}, []remedyTurn{
			{"add serves: <id> to what serves it", one("fee.py", "# serves: R1, R2\nx = 1\n")}}},
		"a broken link": {page("See [the fees](fees.md).\n"), []remedyTurn{{"fix the link, or add docs/fees.md", one("docs/fees.md", "# Fees\n")}}},
		"a long sentence": {page(strings.Repeat("The driver parks and ", 8) + "pays.\n"), []remedyTurn{
			{"split this sentence into shorter ones", page(strings.Repeat("The driver parks and pays. ", 8) + "\n")}}},
		"a rare word":     {page("We utilize it.\n"), []remedyTurn{{`replace "utilize" with "use"`, page("We use it.\n")}}},
		"an ID two times": {map[string]string{"docs/stories/S1.md": story, "docs/stories/S2.md": story}, []remedyTurn{{"a new ID", one("docs/stories/S2.md", strings.Replace(story, "S1", "S2", 1))}}},
	} {
		t.Run(name, func(t *testing.T) {
			now := maps.Clone(c.start)
			open := func() []store.Finding {
				r := ruleWorld(t, now)
				a := Check(r, []string{"--all"})
				fs, err := store.Open(r)
				if err != nil {
					t.Fatalf("%v %+v", err, a)
				}
				return slices.DeleteFunc(fs.Findings, func(f store.Finding) bool {
					return f.Severity == "info" || f.Rule == store.ToolRule || f.Path == store.TreePath
				})
			}
			for _, turn := range c.turns {
				if fs := open(); !slices.ContainsFunc(fs, func(f store.Finding) bool { return strings.Contains(f.Remedy, turn.says) }) {
					t.Fatalf("no remedy says %q: %+v", turn.says, fs)
				}
				maps.Copy(now, turn.files)
			}
			if fs := open(); len(fs) > 0 {
				t.Errorf("who followed the remedies has %+v", fs)
			}
		})
	}
}
