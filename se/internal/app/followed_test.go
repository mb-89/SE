package app

import (
	"strings"
	"testing"

	"se/internal/testkit/itemindex"
)

// F61.i: the preparation of a gate ends only when each step of the chapter gave its output. SE names every missing one at once.
func TestAMissingOutputBlocksTheGate(t *testing.T) {
	x, write := gates(t, map[string]string{})
	write("process/steps.cue", strings.Replace(threeGates, `owns: ["ch3/notes/"]}`, `owns: ["ch3/notes/"], holds: [{in: "ch3/notes/", sections: [{name: "Why", says: "the reason"}], skip: true}]}`, 1))
	write("ch3/gate-prep/p.md", "The chapter is handed over.\n")
	refuses(t, x, "", "3.5", "these steps of the chapter are not done: ", "3.1 has no output in ch3/notes/", "3.2 has no output in ch3/reqs/")
	write("ch3/reqs/r.md", "- F1: It counts the photos.\n")
	refuses(t, x, "", "3.5", "3.2 changed and was not ended")
	ends(t, x, "", "3.2", "committed")
	write("ch3/notes/n.md", "Skipped: one person works on it, so nobody needs a rule.\n")
	ends(t, x, "", "3.1", "committed")
	ends(t, x, "", "3.5", "committed")
}

// F61.h: what no requirement needs any more goes at the gate, or the preparation says why it stays. What another chapter holds
// is not the question of this gate.
func TestWhatNothingNeedsIsAskedAtTheGate(t *testing.T) {
	x, write := gates(t, map[string]string{})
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
	itemindex.Serve(t, busOf(t, x), x.Files, x.VCS)
	refuses(t, x, "", "5.7", "no requirement needs these any more: D4 (ch5/dec/D4.md) names F7, which is gone", "remove them on their yes", "write in the section Pruning why each one stays")
	write("ch5/gate-prep/p.md", "- D4: it stays, the next release needs the exit.\n")
	ends(t, x, "", "5.7", "committed")
}
