package checks

import (
	"encoding/json"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
)

const (
	smallNeed = "# Need\n\n## Not in it\n\nNo drawing.\n\n- R1: a day costs at most 15 euros\n  Check: run it for 24 h and see 15.\n- R2: the first hour is free\n  Check: run it for 1 h and see 0.\n"
	smallTest = "# serves: R1\ndef test_max():\n    assert fee(24) == 15\n"
)

func smallProject(size string) map[string]string {
	return map[string]string{"se.yaml": "project:\n  name: fees\ncomponents: {se: {config: {process: {process.size: " + size + "}}}}\n", "docs/need.md": smallNeed, "tests/test_fee.py": smallTest,
		"docs/acceptance.md": "# Acceptance\n\n- R1: Result: pass. Seen: 15.\n"}
}

// F8.b, story 3: the requirements of a project are where its process keeps them. The small process has them in the need, and
// se check --trace gives each its verdict from there; a changed one names its test.
func TestTheNeedHoldsTheRequirements(t *testing.T) {
	x := ruleWorld(t, smallProject("small"))
	x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) {
		return map[string]string{"tests/test_fee.py::test_max": "pass"}, nil
	}
	x.Calls["E7.seen"] = func(sio.IO, json.RawMessage) (any, error) { return []Seen(nil), nil }
	looked(t, x)
	got := Check(x, []string{"--trace"}).Result
	for _, w := range []string{"NOT fine: 1 of 2 requirements (1 no test)", "R1 fine", "R2 no test (docs/need.md:9)"} {
		if !strings.Contains(got, w) {
			t.Errorf("se check --trace gives\n%s\nwant %q", got, w)
		}
	}
	want(t, x, "at the start", "R1 fine, R2 no test")
	if err := x.Files.(*files.Fake).Seed("docs/need.md", []byte(strings.Replace(smallNeed, "at most 15", "at most 20", 1))); err != nil {
		t.Fatal(err)
	}
	want(t, x, "after a change of the need", "R1 suspect, R2 no test")
}

// The full process keeps them in another place. The answer for a project with none names the place of its process.
func TestNoRequirementNamesThePlaceOfTheProcess(t *testing.T) {
	for size, place := range map[string]string{"small": "docs/need.md", "full": "ch3/functional-requirements/"} {
		x := ruleWorld(t, map[string]string{"se.yaml": "project:\n  name: fees\ncomponents: {se: {config: {process: {process.size: " + size + "}}}}\n", "docs/notes.md": "- R1: a mark\n"})
		if got := Check(x, []string{"--trace"}).Result; !strings.HasPrefix(got, "no requirement found: ") || !strings.Contains(got, place) {
			t.Errorf("%s: %q; want the place %s", size, got, place)
		}
	}
}

// The owner of the findings reads the need the same way, and anew when the project takes another process.
func TestOwnerReadsTheRequirementsOfTheNeed(t *testing.T) {
	w := newOwned(t, smallProject("small"))
	if g := newRun(w.x).graph(); g.kindOf("R1") != "requirement" {
		t.Errorf("the small process: R1 is %q; want a requirement", g.kindOf("R1"))
	}
	w.edit("se.yaml", "project:\n  name: fees\ncomponents: {se: {config: {process: {process.size: full}}}}\n")
	if g := newRun(w.x).graph(); g.kindOf("R1") != "" {
		t.Errorf("the full process: R1 of docs/need.md is %q; want nothing", g.kindOf("R1"))
	}
}

func (g *graph) kindOf(id string) string {
	if i, ok := g.at[id]; ok {
		return g.nodes[i].Kind
	}
	return ""
}
