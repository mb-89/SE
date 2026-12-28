package app

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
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

// After a change the preparation names only the step that rests on it directly, with the command that ends it as it is. The steps behind that one are
// green again then.
func TestThePreparationNamesOnlyWhatChanged(t *testing.T) {
	x, write := gates(t, nil, true)
	write("process/steps.cue", strings.Replace(twoGates, `	"5.2": #Step & {inputs: ["5.1"]`, `	"5.1b": #Step & {inputs: ["5.1"], owns: ["ch5/b/"]}
	"5.1c": #Step & {inputs: ["5.1b"], owns: ["ch5/c/"]}
	"5.2": #Step & {inputs: ["5.1", "5.1b", "5.1c"]`, 1))
	for _, s := range [][2]string{{"5.1", "a"}, {"5.1b", "b"}, {"5.1c", "c"}} {
		write("ch5/"+s[1]+"/x.md", "the text of "+s[1])
		ends(t, x, "", s[0], "committed")
	}
	write("ch5/a/x.md", "another text")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "The chapter is handed over.\n")
	refuses(t, x, "", "5.2", `what these steps of the chapter rest on changed: 5.1b; remedy: read each again; where all still hold: se step done 5.1b --reason "<why>"; else`)
	if code, _, errs := run(x, "", "step", "done", "5.1b", "--reason", "it holds"); code != 0 {
		t.Fatal(errs)
	}
	ends(t, x, "", "5.2", "committed")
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
