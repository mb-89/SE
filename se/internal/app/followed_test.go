package app

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/state"
)

// F61.i: the preparation of a gate ends only when each step of the chapter gave its output. SE names every missing one at once.
func TestAMissingOutputBlocksTheGate(t *testing.T) {
	x, write := gates(t, nil, true)
	write("process/steps.cue", strings.Replace(threeGates, `owns: ["ch3/notes/"]}`, `owns: ["ch3/notes/"], holds: [{in: "ch3/notes/", sections: [{name: "Why", says: "the reason"}], skip: ["one person works on it"]}]}`, 1))
	write("ch3/gate-prep/p.md", "The chapter is handed over.\n")
	refuses(t, x, "", "3.5", "these steps of the chapter are not done: ", "3.1 has no output in ch3/notes/", "3.2 has no output in ch3/reqs/")
	write("ch3/reqs/r.md", "- F1: It counts the photos.\n")
	refuses(t, x, "", "3.5", "3.2 changed and was not ended")
	ends(t, x, "", "3.2", "committed")
	write("ch3/notes/n.md", "Skipped: one person works on it. Here: nobody else needs a rule.\n")
	ends(t, x, "", "3.1", "committed")
	ends(t, x, "", "3.5", "committed")
}

// F61.h: what no requirement needs any more goes at the gate, or the preparation says why it stays. What another chapter holds
// is not the question of this gate.
func TestWhatNothingNeedsIsAskedAtTheGate(t *testing.T) {
	x, write := gates(t, nil, true)
	write("process/steps.cue", threeGates)
	write("ch3/notes/n.md", "How we work on it.\n")
	ends(t, x, "", "3.1", "committed")
	write("ch3/reqs/r.md", "- F1: It counts the photos.\n")
	ends(t, x, "", "3.2", "committed")
	write("ch5/dec/D4.md", "---\nid: D4\nkind: element\nserves: [F7]\n---\n\nIt opens the exit.\n")
	write("ch5/dec/d.md", "- D1: One hub for all.\n")
	ends(t, x, "", "5.4", "committed")
	write("ch5/fit/f.md", "It starts in 2 seconds.\n")
	ends(t, x, "", "5.6", "committed")
	write("ch3/gate-prep/p.md", "The chapter is handed over.\n")
	ends(t, x, "", "3.5", "committed")
	write("ch5/gate-prep/p.md", "The chapter is handed over with D4.\n")
	traced(t, x, map[string][]string{"F1": {"D1"}}, "D4", "F1")
	ends(t, x, "", "5.7", "committed") // a look at a changed text is open: the rework can give D4 its link back
	write("ch5/gate-prep/p.md", "The chapter is handed over with D4 again.\n")
	traced(t, x, nil, "D4", "F1")
	refuses(t, x, "", "5.7", "no requirement needs these any more: D4 (ch5/dec/D4.md)", "remove them on their yes", "write in the gate preparation why each one stays")
	write("ch5/gate-prep/p.md", "- D4: it stays, the next release needs the exit.\n")
	ends(t, x, "", "5.7", "committed")
}

// serves: F61.h, F37.e
// A chapter that passed before its preparation had to say what stays hands over once more. Its bless stands, for the chapter did not change.
func TestANewPreparationAloneKeepsTheBless(t *testing.T) {
	x, write := threePassed(t)
	write("process/steps.cue", strings.Replace(threeGates, `inputs: ["3.1", "3.2"], owns: ["ch3/gate-prep/"]}`, `inputs: ["3.1", "3.2"], owns: ["ch3/gate-prep/"], holds: [{in: "ch3/gate-prep/", sections: [{name: "Pruning", says: "what we lose without each item"}]}]}`, 1))
	if _, out, _ := run(x, "", "state"); !strings.Contains(out, `3.5 has an output that is not enough: ch3/gate-prep/ has no heading "Pruning"`) {
		t.Errorf("se state: %q", out)
	}
	write("ch3/gate-prep/p.md", "The chapter is handed over.\n\n## Pruning\n\nF1 stays, for nobody counts the photos without it.\n")
	ends(t, x, "", "3.5", "gate-3: no new review, the text of the chapter is the one of the last review")
	if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-3"] != "passed" || st.Blessed["gate-3"].By != "kim" {
		t.Errorf("the gate is %q, %+v, %v", st.Gate["gate-3"], st.Blessed["gate-3"], err)
	}
}

// traced writes the trace of the project on the hub of x, as the owner of the findings does.
func traced(t *testing.T, x sio.IO, suspects map[string][]string, orphans ...string) {
	t.Helper()
	p, err := busOf(t, x).Port("checks")
	if err != nil {
		t.Fatal(err)
	}
	if suspects == nil {
		suspects = map[string][]string{}
	}
	if err := p.Write("trace/current", &msg.Trace{Type: "trace", V: msg.Version("trace"), Links: map[string][]string{}, Orphans: orphans,
		Suspects: suspects, Clipped: []string{}}); err != nil {
		t.Fatal(err)
	}
}
