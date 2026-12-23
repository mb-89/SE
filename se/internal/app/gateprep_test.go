package app

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/log"
	"se/internal/msg"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
)

// localNotes answers notes/local on the hub of x from the notes open, by id, as the store of this machine does.
func localNotes(t *testing.T, x sio.IO, open map[string]string) {
	t.Helper()
	p, err := busOf(t, x).Port(log.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := p.Answer("notes/local", func(ask msg.Message) ([]msg.Message, error) {
		n := ask.(*msg.Note)
		switch n.Op {
		case "list":
			var out []msg.Message
			for _, id := range slices.Sorted(maps.Keys(open)) {
				out = append(out, &msg.Note{ID: id, Session: "s-1"})
			}
			return out, nil
		case "return":
			return []msg.Message{&msg.Note{ID: n.ID, Session: "s-1", Text: open[n.ID]}}, nil
		}
		delete(open, n.ID)
		return []msg.Message{&msg.Note{ID: n.ID, Session: "s-1"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
}

// twoGates is a process of two chapters, each a step with its gate preparation and its gate.
const twoGates = `package model
uses: {
	"5.1": #Step & {owns: ["ch5/a/"]}
	"5.2": #Step & {inputs: ["5.1"], owns: ["ch5/gate-prep/"]}
	"gate-5": #Step & {kind: "gate", inputs: ["5.2"], owns: ["ch5/gate/"], holds: [{in: "ch5/gate/", verdict: true}]}
	"6.1": #Step & {inputs: ["5.1"], owns: ["ch6/a/"]}
	"6.2": #Step & {inputs: ["6.1"], owns: ["ch6/gate-prep/"]}
	"gate-6": #Step & {kind: "gate", inputs: ["6.2"], owns: ["ch6/gate/"], holds: [{in: "ch6/gate/", verdict: true}]}
}
`

// gates gives a project of twoGates with the open notes, and the writer of its files.
func gates(t *testing.T, open map[string]string) (x sio.IO, write func(p, text string)) {
	t.Helper()
	x, tree := worldWith(t, true, false)
	x.Identity = x.VCS.(*vcs.Fake)
	localNotes(t, x, open)
	write = func(p, text string) {
		t.Helper()
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	write(fivesteps.Path, twoGates)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	return x, write
}

// ends runs `se <step>` and wants it done, with the answer out in the result.
func ends(t *testing.T, x sio.IO, stdin, step, out string) {
	t.Helper()
	code, got, errs := run(x, stdin, step)
	if code != 0 || !strings.Contains(got, out) {
		t.Fatalf("se %s: %d %q %q; want %q", step, code, got, errs, out)
	}
}

// refuses runs `se <step>`, wants a refusal with each text, and no new commit.
func refuses(t *testing.T, x sio.IO, stdin, step string, texts ...string) {
	t.Helper()
	was, _ := x.VCS.Head("HEAD")
	code, _, errs := run(x, stdin, step)
	now, _ := x.VCS.Head("HEAD")
	for _, w := range texts {
		if code != 2 || !strings.Contains(errs, w) || was.ID != now.ID {
			t.Fatalf("se %s: %d %q; want refused with %q and no commit", step, code, errs, w)
		}
	}
}

// F61.g: the preparation of a gate ends only when each open note has its answer. SE names them all at once and drafts their
// report; a blank answer is none. The report holds no text of a note, goes into the commit, and the notes are gone after it.
// An open question is handed over, and the gate passes only when the report of the reviewer names it.
func TestOpenNotesBlockTheGate(t *testing.T) {
	open := map[string]string{"n-1": "the pump is loud", "n-2": "who pays the licence?"}
	x, write := gates(t, open)
	const report = "docs/gates/notes-5.2.md"
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	x.Env["SE_CHAT"] = "c1"
	if code, out, errs := run(x, "", "5.2"); code != 2 || !strings.Contains(errs, "2 notes open before gate-5: n-1; n-2") || strings.Contains(out+errs, "pump") || !strings.Contains(errs, "terminal of their own") {
		t.Fatalf("an agent: %d %q %q; want the names of the notes and no text", code, out, errs)
	}
	delete(x.Env, "SE_CHAT")
	if err := x.Files.Remove(report, "process"); err != nil {
		t.Fatal(err)
	}
	refuses(t, x, "", "5.2", "2 notes open before gate-5", "n-1: the pump is loud", "n-2: who pays the licence?", "fill "+report)
	b, err := x.Files.Read(report)
	if err != nil || strings.Contains(string(b), "pump") || strings.Contains(string(b), "licence") {
		t.Fatalf("the draft: %q %v; want it with no text of a note", b, err)
	}
	refuses(t, x, "", "5.2", `the entry n-1 has the disposition ""`, `the entry n-2 has the disposition ""`)
	filled := strings.Replace(string(b), "## n-1\n\ndisposition:", "## n-1\n\ndisposition: dropped\nreason: a new pump comes", 1)
	filled = strings.Replace(filled, "## n-2\n\ndisposition:", "## n-2\n\ndisposition: open point\npoint: who pays\nproblem: no budget names it\nneeds: decision\nwhy_not: we pay or the customer pays\nproposal: the customer pays\ncriticality: high", 1)
	write(report, filled)
	refuses(t, x, "", "5.2", "does not hand over the open questions n-2")
	if len(open) != 2 {
		t.Fatalf("a refusal lost notes: %v", open)
	}
	write("ch5/gate-prep/p.md", "the chapter is handed over; n-2 stays open")
	ends(t, x, "", "5.2", "2 notes settled, 1 open question for gate-5")
	if _, err := x.VCS.Show("HEAD", report); err != nil || len(open) != 0 {
		t.Errorf("the report is not in the commit (%v), or notes are left: %v", err, open)
	}
	write("ch5/gate/r.md", review("passed"))
	refuses(t, x, "", "none-such")
	code, _, errs := run(x, "y\n", "gate-5")
	if code != 2 || !strings.Contains(errs, "gate-5 cannot pass: these open points have no place to go: n-2") {
		t.Fatalf("the verdict with an open question: %d %q", code, errs)
	}
	write("ch5/gate/r.md", review("passed", "who pays (n-2)?", ""))
	if code, _, errs := run(x, "y\n", "gate-5"); code != 2 || !strings.Contains(errs, "OP1 of ch5/gate/ has no place to go") {
		t.Fatalf("an open point with no place: %d %q", code, errs)
	}
	write("ch5/gate/r.md", review("passed", "who pays (n-2)?", "backlog"))
	ends(t, x, "y\n", "gate-5", "gate-5: passed, by SE Test")
}

// The notes of a second preparation, after a failed gate, join the report; the settled ones stay in it.
func TestASecondPreparationKeepsTheFirstNotes(t *testing.T) {
	open := map[string]string{}
	x, write := gates(t, open)
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	const report, settledOne = "docs/gates/notes-5.2.md", "disposition: applied\nreason: it is in"
	for i, id := range []string{"n-1", "n-2"} {
		open[id] = "a word"
		write("ch5/gate-prep/p.md", "handed over, time "+string(rune('1'+i)))
		refuses(t, x, "", "5.2", "1 note open before gate-5: "+id+": a word")
		b, _ := x.Files.Read(report)
		write(report, strings.Replace(string(b), "## "+id+"\n\ndisposition:", "## "+id+"\n\n"+settledOne, 1))
		ends(t, x, "", "5.2", "1 note settled")
	}
	if b, _ := x.Files.Read(report); strings.Count(string(b), settledOne) != 2 {
		t.Errorf("the report lost an entry:\n%s", b)
	}
}

// F61.e: a point of gate 5 for chapter 6 comes back at the preparation of gate 6, with its state; one for chapter 7 does not.
func TestPointsForALaterChapter(t *testing.T) {
	x, write := gates(t, map[string]string{})
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", review("passed", "name the unit", "chapter 7", "test the cold start", "chapter 6"))
	ends(t, x, "y\n", "gate-5", "passed, by")
	write("ch6/a/a.md", "the next chapter")
	ends(t, x, "", "6.1", "committed")
	write("ch6/gate-prep/p.md", "handed over; gate-5 OP2 is known")
	refuses(t, x, "", "6.2", "says nothing of these points for chapter 6: gate-5 OP2", "done, dropped or open")
	if _, _, errs := run(x, "", "6.2"); strings.Contains(errs, "OP1") {
		t.Errorf("it asks for the point of chapter 7: %q", errs)
	}
	write("ch6/gate-prep/p.md", "Points from earlier chapters\n- gate-5 OP2: done, in ch6/a/a.md")
	ends(t, x, "", "6.2", "committed")
}

// F53.d: with the verdict the person answers for each backlogged item. No answer is no verdict. "Work on it" comes first in
// se next until the item leaves the backlog.
func TestBackloggedItemsAreAsked(t *testing.T) {
	x, write := gates(t, map[string]string{})
	const item = "---\nid: F12\ntitle: Cold start\nstate: backlogged\nreason: no customer asks\n---\nIt starts below zero.\n"
	write("docs/f12.md", item)
	write("docs/f13.md", strings.NewReplacer("F12", "F13", "reason: no customer asks\n", "").Replace(item))
	if _, err := x.VCS.Commit("items", nil, []string{"docs/f12.md", "docs/f13.md"}); err != nil {
		t.Fatal(err)
	}
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", review("passed"))
	code, out, errs := run(x, "y\nw\n\n", "gate-5")
	if code != 2 || !strings.Contains(errs, "an item has no answer: F13") || !strings.Contains(out, "F12 Cold start, reason: no customer asks. Keep it backlogged, or work on it? [k/w]") ||
		!strings.Contains(out, "F13 Cold start, reason: no reason given") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	ends(t, x, "y\nw\nk\n", "gate-5", "gate-5: passed, by SE Test")
	st, err := state.ReadStatus(x)
	if v := st.Verdicts["gate-5"]; err != nil || len(v.Backlog) != 2 || !v.Backlog[0].Work || v.Backlog[1].Work || v.Backlog[0].Path != "docs/f12.md" {
		t.Fatalf("the answers in the record: %+v %v", v, err)
	}
	daemon(t, x)
	if _, out, _ := run(x, "", "next"); !strings.Contains(out, "work on: F12 (docs/f12.md), as the person said at gate-5") || strings.Contains(out, "F13") {
		t.Errorf("se next: %q", out)
	}
	write("docs/f12.md", strings.Replace(item, "state: backlogged\n", "", 1))
	if _, out, _ := run(x, "", "next"); strings.Contains(out, "work on") {
		t.Errorf("se next after the item left the backlog: %q", out)
	}
}

// A failed gate needs no answer for the backlog.
func TestAFailedGateAsksNothing(t *testing.T) {
	x, write := gates(t, map[string]string{})
	write("docs/f12.md", "---\nid: F12\nstate: backlogged\n---\nx\n")
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", review("failed", "a point with no place", ""))
	ends(t, x, "y\n", "gate-5", "gate-5: failed, by SE Test")
}

// review gives the report of a gate that proposes the verdict word, with the open points: each a text and where it goes.
func review(word string, points ...string) string {
	var ps []msg.OpenPoint
	for i := 0; i < len(points); i += 2 {
		ps = append(ps, msg.OpenPoint{ID: fmt.Sprintf("OP%d", i/2+1), Point: points[i], Problem: "it is not settled", Needs: "decision",
			WhyNot: "this or that", Proposal: "this", Criticality: "medium", Disposition: points[i+1]})
	}
	return "The review.\n\n## Open points\n\n" + msg.PointTable(ps) + "\n## Verdict\n\nVerdict: " + word + ", by the reviewer\n"
}
