package process

import (
	"regexp"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/testkit/outputs"
	"se/internal/work/state"
)

// An honest answer that is an ID, a name or one word is an answer at the end of a step. Where the canvas asks for content or for a reason, IDs alone say too little.
// The words are those of the installed process.
//
// serves: F61.i
func TestWhereAnIDIsAnAnswer(t *testing.T) {
	holds, good := map[string][]msg.Hold{}, map[string]string{}
	for _, u := range installedUses(t) {
		holds[u.ID] = u.Holds
		for n, h := range u.Holds {
			outputs.Write(h, "out"+strings.Repeat("-more", n)+".md", func(p, text string) { good[p] = text })
		}
	}
	for _, c := range []struct {
		step, name, answer string
		ends               bool
	}{
		{"4.1", "Function DSM", "- FN1: FN2\n- FN2: FN3", true},
		{"4.1", "Contract tests", "test_minutes", true},
		{"4.1", "In", "M1", false},
		{"4.1", "Clusters", "FN1, FN2", false},
		{"4.4", "New RAID assumptions", "- A2", true},
		{"4.4", "Excluded pairs", "- O1, O4", false},
		{"4.4", "How it works", "O1", false},
		{"5.1", "The optimal line", "O3, O1, O2", false},
		{"5.1", "Losing options", "O4, O5", false},
		{"5.2", "Assumptions", "- A2: confirmed", true},
		{"5.2", "Learned", "A2", false},
		{"5.3", "The declared winner", "CD2", true},
		{"5.3", "Combinations found", "O1, O4", false},
		{"5.5", "Crossing flows", "M1, M2", true},
		{"5.5", "Allocation", "- E1: FN1\n- E2: FN2", true},
		{"5.5", "Interfaces", "- E1, E2: M2", true},
		{"5.5", "Does", "E2", false},
		{"5.6", "Budgets", "- Q1: E2, 1 second", true},
		{"5.6", "The walk", "- Q1: E2", false},
		{"6.1", "Where it runs", "shell", true},
		{"6.1", "Places", "- timer: shell", true},
		{"6.1", "Outside interfaces", "`timer <minutes>`", true},
		{"6.1", "Rows", "`timer 5`", false},
		{"6.4", "Enabler packages and spikes", "- W1", true},
		{"6.4", "Assumptions", "- A2: W1", true},
		{"6.4", "Elements without a package", "- E3", false},
		{"6.5", "Per package", "- W1: F3, CT1", true},
		{"6.5", "Across packages", "F1, F2: W3, W4", true},
		{"6.5", "In a story", "F1: Story 1", true},
		{"6.7", "Green points", "- IT1: W4", true},
		{"6.7", "Hand-offs", "CT1, CT2", true},
		{"6.7", "Projection", "W4", false},
		{"7.3", "Green points", "IT1", true},
	} {
		t.Run(c.step+" "+c.name, func(t *testing.T) {
			// alone below its heading, for what stood there goes below another one; or the first sentence after its label
			below := regexp.MustCompile(`(?m)^(#+ ` + regexp.QuoteMeta(c.name) + `\n)`)
			after := regexp.MustCompile(regexp.QuoteMeta(c.name) + `: [^.\n]*`)
			f, found := files.NewFake(files.Rules{}), false
			for p, text := range good {
				for _, h := range holds[c.step] {
					if !strings.HasPrefix(p, h.In) {
						continue
					}
					now := below.ReplaceAllString(text, "${1}\n"+strings.ReplaceAll(c.answer, "$", "$$")+"\n\n## More\n")
					if now == text {
						now = after.ReplaceAllString(text, c.name+": "+c.answer)
					}
					found, text = found || now != text, now
					break
				}
				if err := f.Seed(p, []byte(text)); err != nil {
					t.Fatal(err)
				}
			}
			if !found {
				t.Fatalf("no output of %s has %q", c.step, c.name)
			}
			lacks, err := state.Missing(holds[c.step], f)
			if err != nil {
				t.Fatal(err)
			}
			said := strings.Join(lacks, "\n")
			if says := strings.Contains(said, `"`+c.name); says == c.ends {
				t.Errorf("%q below %q is an answer: %v, want %v:\n%s", c.answer, c.name, !says, c.ends, said)
			}
		})
	}
}
