package process

import (
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/work/state"
)

// The packages of work go through 6.4, 6.7 and 7.1 to 7.3. SE reads each text as an honest agent and as a careless one write it: only a line with the
// first label of the step is a package. The words are those of the installed process.
//
// serves: F61.i, F57.a
func TestWhatIsAPackageOfWork(t *testing.T) {
	holds := map[string][]msg.Hold{}
	for _, u := range installedUses(t) {
		holds[u.ID] = u.Holds
	}
	const (
		w1 = "- W1: The reader. Stream: core. Reviewer: an agent. Waits for: nothing.\n"
		w2 = "- W2: The page. Stream: core. Reviewer: the person. Waits for: W1.\n"
		w3 = "- W3: The list. Stream: core. Reviewer: the person. Waits for: W1, W2.\n"
	)
	card := func(id string) string {
		return "- " + id + ": Does: reads one line of the file. Output: the lines of a file. Element: E1. Files: src/a.py. Serves: F1. Contracts: CT1. Tests: T1. Reviewer: an agent. Kind: a package. Trivial: no. Card: the file format, and the three examples in it.\n"
	}
	const rest = "\nDeadline: the first of March\n\n## Order\n\nThe reader comes first, for all others need it.\n- W3: comes last, for it needs both\n- W2 is in the middle\n\n" +
		"## Green points\n\nThe reader works with a real file.\n\n## Each green point\n\nThe test of the page stands at W2, its last package.\n\n## Hand-offs\n\nThe contract CT1 goes from core to page.\n\n" +
		"## Trivial packages\n\nW1: it only reads, and meets nobody.\n\n## Projection\n\nThree packages before the first of March.\n\n"
	design := func(id string) string {
		return "- " + id + ": It reads. Change: a reader for each line. Tests: an empty file gives no line. Plan: the reader, then its errors. Open points: none. Handed on: none. Checks: the build and the lint are green.\n"
	}
	build := func(id string) string {
		return "- " + id + ": It reads. Code: src/a.py, and its tests are green. Result: ten lines in, ten lines out. Deviations: none. Checks handed on:\n  - W3: shows an empty file\n  Learnings: the last line has no end.\n"
	}
	const green = "\n## Green points\n\nThe reader works with a real file.\n"
	for name, c := range map[string]struct {
		step  string
		files map[string]string
		want  string // a part of what is missing; "" for nothing
	}{
		"a plan with its headings first": {"6.7", map[string]string{"ch6/work-packages/a.md": card("W1") + card("W2") + card("W3"), "ch6/work-plan/a.md": rest + "## Packages\n\n" + w1 + w2 + w3}, ""},
		"a package that the plan only names": {"6.7", map[string]string{"ch6/work-packages/a.md": card("W1") + card("W2") + card("W3"), "ch6/work-plan/a.md": rest + "## Packages\n\n" + w1 + w2},
			`has no item W3 of ch6/work-packages/: write a line that begins with W3 and has "Stream: ..." and the rest; the line there that begins with W3 has no "Stream: ..."`},
		"a package that waits for one that is not there": {"6.7", map[string]string{"ch6/work-packages/a.md": card("W1") + card("W3"), "ch6/work-plan/a.md": rest + w1 + "- W2: The page. Stream: core. Reviewer: the person. Waits for: W3.\n"}, "has no item W3 of ch6/work-packages/"},
		"a reason before the labels":                     {"6.7", map[string]string{"ch6/work-packages/a.md": card("W1") + card("W2"), "ch6/work-plan/a.md": rest + w1 + "- W2: Backlogged: nobody asks for it now. Stream: core. Waits for: W1.\n"}, ""},
		"labels are no reason":                           {"6.7", map[string]string{"ch6/work-packages/a.md": card("W1") + card("W2"), "ch6/work-plan/a.md": rest + w1 + "- W2: Backlogged: Stream: core. Reviewer: an agent. Waits for: W1.\n"}, "puts W2 into the backlog with no reason"},
		"labels are no reason for chapter 7":             {"7.1", map[string]string{"ch6/work-plan/a.md": w1 + "- W2: Backlogged: Stream: core. Reviewer: an agent. Waits for: W1.\n", "ch7/design-input/a.md": design("W1")}, "puts W2 into the backlog with no reason"},
		"every package is in the backlog":                {"7.1", map[string]string{"ch6/work-plan/a.md": "- W1: Backlogged: nobody asks for it now. Stream: core.\n", "ch7/design-input/a.md": "Every package of the plan is in the backlog.\n"}, ""},
		"a card that another card names":                 {"6.4", map[string]string{"ch6/work-packages/a.md": "## Enabler packages and spikes\n\nW2 is an enabler, and all others use it.\n\n## Assumptions\n\nnone\n\n## Packages\n\n" + card("W1") + card("W2")}, ""},
		"a list of checks inside a package":              {"7.2", map[string]string{"ch6/work-plan/a.md": w1 + w2 + w3, "ch7/design-input/a.md": design("W1"), "ch7/build/a.md": build("W1") + "\nTest command: `make test`\n"}, ""},
		"a check for a package is no build":              {"7.2", map[string]string{"ch6/work-plan/a.md": w1 + w2 + w3, "ch7/design-input/a.md": design("W1") + design("W3"), "ch7/build/a.md": build("W1") + "\nTest command: `make test`\n"}, "has no item W3"},
		"a merge with no commit":                         {"7.3", map[string]string{"ch6/work-plan/a.md": w1, "ch7/build/a.md": build("W1"), "ch7/output-and-merge/a.md": "- W1: It waits. Checks: the build and the lint were green. Merge: not merged yet, it waits. Handed forward: none. Goes into: none.\n" + green}, `"Merge:" names no commit`},
		"a merge": {"7.3", map[string]string{"ch6/work-plan/a.md": w1, "ch7/build/a.md": build("W1"),
			"ch7/output-and-merge/a.md": green + "- W1 brings it.\n\n## Packages\n\n### W1 The reader\n\nChecks: the build and the lint were green.\nMerge: abc1234, with ten tests on the merged result.\nHanded forward: none\nGoes into: none\n"}, ""},
	} {
		f := files.NewFake(files.Rules{})
		for p, text := range c.files {
			_ = f.Seed(p, []byte(text))
		}
		got, err := state.Missing(holds[c.step][:1], f)
		all := strings.Join(got, "\n")
		if err != nil || c.want == "" && all != "" || !strings.Contains(all, c.want) {
			t.Errorf("%s: %q; want %q (%v)", name, all, c.want, err)
		}
	}
}
