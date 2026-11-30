package template

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The pugh block template's check (templates/pugh.md, `deck:pugh_problems`): a `pugh` fence whose
// matrix names its criteria and at least two options; obs checks everything else at the build.
func TestPughProblemsAsksCriteriaAndTwoOptionsOfTheFence(t *testing.T) {
	pugh := "\n```pugh\ncriteria:\n  - {key: cost, label: Cost, weight: 1, better: higher, kind: judged}\n" +
		"datum: {prefer: [b]}\ncandidates:\n" +
		"  - {key: a, label: A, what: One way., marks: {cost: 1}, wins: Cheap., losses: New.}\n" +
		"  - {key: b, label: B, what: The other., marks: {cost: 0}, wins: Known., losses: Dear.}\n```\n"
	cases := map[string]struct {
		text     string
		problems []string
	}{
		"fence":    {pugh, nil},
		"no-fence": {"No fence here.\n", []string{"no `pugh` fence: write the options as obs's ```pugh fence"}},
		"no-criteria": {strings.Replace(pugh, "criteria:\n  - {key: cost, label: Cost, weight: 1, better: higher, kind: judged}\n", "", 1),
			[]string{"the `pugh` fence has no `criteria:`; write its criteria, as the decision skill's fence says"}},
		"one-option": {strings.Split(pugh, "  - {key: b")[0] + "```\n", []string{"the `pugh` fence's `candidates` lists 1; write at least 2"}},
		"flow-lists": {"```pugh\ncriteria: [{key: c, weight: 1}]\ncandidates: [{key: a, marks: {c: 1}}, {key: b}]\n```\n", nil},
		"empty-flow": {"```pugh\ncriteria:\n- {key: c}\ncandidates: []\n```\n", []string{"the `pugh` fence's `candidates` lists 0; write at least 2"}},
	}
	examples := filepath.Join("..", "..", "src", "skills", "decision", "references")
	for _, name := range []string{"decision-deck.md", "deck-state.md"} { // the decision skill's worked example
		text, err := os.ReadFile(filepath.Join(examples, name))
		if err != nil {
			t.Fatal(err)
		}
		cases["worked-example "+name] = struct {
			text     string
			problems []string
		}{string(text), nil}
	}
	for name, c := range cases {
		got := pughProblems(c.text)
		if len(got) == 0 && len(c.problems) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.problems) {
			t.Errorf("%s: pughProblems answers %q, want %q", name, got, c.problems)
		}
	}
}
