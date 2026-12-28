package app

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/log"
	"se/internal/msg"
	"se/internal/state"
)

// unreadable is the text of a note that the store cannot give.
const unreadable = "?"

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
			if open[n.ID] == unreadable {
				return nil, errors.New("the note does not read")
			}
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
// An open question is handed over, and the gate passes only when the table of the report has a row for it: a sentence that names it
// gives it no place to go.
func TestOpenNotesBlockTheGate(t *testing.T) {
	open := map[string]string{"n-1": "the pump is loud", "n-2": "who pays the licence?"}
	x, write := gates(t, open, true)
	const report = "docs/gates/notes-5.2.md"
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	x.Env["SE_CHAT"] = "c1"
	if code, out, errs := run(x, "", "5.2"); code != 2 || !strings.Contains(errs, "2 notes open before gate-5: n-1; n-2") || strings.Contains(out+errs, "pump") || !strings.Contains(errs, `one that you do not know is no "dropped"`) {
		t.Fatalf("an agent: %d %q %q; want the names of the notes and no text", code, out, errs)
	}
	if _, err := x.VCS.Commit("by hand", nil, []string{"ch5/gate-prep/p.md"}); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(x, "", "step", "done", "5.2", "--reason", "it holds"); code != 2 || !strings.Contains(errs, "the notes before gate-5: the entry n-1") {
		t.Fatalf("step done leaves the notes behind: %d %q", code, errs)
	}
	write("ch5/gate-prep/p.md", "the chapter is handed over now")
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
	filled = strings.Replace(filled, "## n-2\n\ndisposition:", "## n-2\n\ndisposition: open point\npoint: who pays\nproblem: no budget names it\nneeds: decision\nwhy_not: we pay or the customer pays\nproposal: the customer pays\ncriticality: medium", 1)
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
	refuses(t, x, "", "gate-5", "has no row in its table \"Open points\" for the open questions n-2")
	write("ch5/gate/r.md", "The question n-2 is still open.\n"+review("passed", "who pays (n-21)?", "backlog"))
	refuses(t, x, "", "gate-5", "has no row in its table \"Open points\" for the open questions n-2")
	write("ch5/gate/r.md", review("passed", "who pays (n-2)?", ""))
	if code, _, errs := run(x, "", "gate-5"); code != 0 || !strings.Contains(errs, "step gate-5 is not done: OP1 of ch5/gate/ has no place to go") {
		t.Fatalf("an open point with no place: %d %q", code, errs)
	}
	if st, err := state.ReadStatus(x); err != nil || slices.Contains(st.Done, "gate-5") || slices.Contains(st.HandIn, "gate-5") { // the report is kept, and nobody is asked for a yes to it
		t.Fatalf("the gate went on with an open point that has no place: %+v %v", st, err)
	}
	write("ch5/gate/r.md", review("passed", "who pays (n-2)?", "backlog"))
	ends(t, x, "", "gate-5", "gate-5: ready for the person, as an issue")
}

// The notes of a second preparation, after a failed gate, join the report; the settled ones stay in it.
func TestASecondPreparationKeepsTheFirstNotes(t *testing.T) {
	open := map[string]string{}
	x, write := gates(t, open, true)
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
	if b, _ := x.Files.Read(report); strings.Count(string(b), "disposition: applied\nby: terminal\nreason: it is in") != 2 {
		t.Errorf("the report lost an entry:\n%s", b)
	}
	// After "passed with fixes" the repair is no new preparation, and a note that came since is for the next gate. After "failed" it is one.
	again := func(time, says string) {
		t.Helper()
		write("ch5/gate/r.md", time+" "+review("passed with fixes")+"\nFix: name the unit\n")
		if says == "failed" {
			write("ch5/gate/r.md", time+" "+review("failed"))
		}
		ends(t, x, "", "gate-5", "committed")
		open["n-3"] = "a late word"
		write("ch5/a/a.md", "the text of the chapter, repaired "+time)
		ends(t, x, "", "5.1", "committed")
		write("ch5/gate-prep/p.md", "handed over, "+time)
	}
	again("the third time", "with fixes")
	ends(t, x, "", "5.2", "committed")
	if len(open) != 1 {
		t.Errorf("the note was taken with nobody asked: %v", open)
	}
	write("ch5/gate/r.md", review("passed with fixes")+"\nFix: name the unit. Done: a.md:1\n")
	ends(t, x, "", "gate-5", "as an issue")
	again("the fourth time", "failed")
	refuses(t, x, "", "5.2", "1 note open before gate-5: n-3: a late word")
}

// serves: F61.g
// What the person writes in the report of the notes stays there: a second preparation adds its notes, and changes nothing else.
func TestTheWordsOfThePersonStayInTheNotesReport(t *testing.T) {
	open := map[string]string{"n-1": "a word"}
	x, write := gates(t, open, true)
	const report = "docs/gates/notes-5.2.md"
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "handed over")
	refuses(t, x, "", "5.2", "n-1: a word")
	b, _ := x.Files.Read(report)
	mine := strings.Replace(string(b), "Give each note", "I looked at these with Kim.\n\nGive each note", 1)
	mine = strings.Replace(mine, "## n-1\n\ndisposition:", "## n-1\n\ndisposition: open point\npoint: who pays\nproblem: no budget names it\nneeds: decision\nwhy_not: we pay or the customer pays\nproposal: the customer pays\ncriticality: low", 1)
	write(report, mine)
	open["n-2"] = "another word"
	refuses(t, x, "", "5.2", "n-2: another word")
	b, _ = x.Files.Read(report)
	for _, w := range []string{"I looked at these with Kim.\n\nGive each note", "criticality: low", "## n-2\n\ndisposition:\n", "- n-2\n"} {
		if !strings.Contains(string(b), w) {
			t.Errorf("the report lost %q:\n%s", w, b)
		}
	}
	write(report, strings.Replace(string(b), "## n-2\n\ndisposition:", "## n-2\n\ndisposition: applied\nreason: it is in", 1))
	write("ch5/gate-prep/p.md", "handed over; n-1 stays open")
	ends(t, x, "", "5.2", "2 notes settled")
}

// F61.e: a point of gate 5 for chapter 6 comes back at the preparation of gate 6, with its state; one for chapter 7 does not.
func TestPointsForALaterChapter(t *testing.T) {
	x, write := gates(t, nil, true)
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	ends(t, x, "", "5.2", "committed")
	for _, to := range []string{"chapter 4", "chapter 5", "chapter 9"} { // nobody would ask for it again
		write("ch5/gate/r.md", review("passed", "test the cold start", "chapter 6", "name the unit", to))
		refuses(t, x, "", "gate-5", "OP2 of ch5/gate/ goes to "+to+", which is no later chapter with a gate")
	}
	write("ch5/gate/r.md", review("passed", "name the unit", "chapter 7", "test the cold start", "chapter 6"))
	ends(t, x, "", "gate-5", "as an issue")
	blesses(t, x, "gate-5")
	write("ch6/a/a.md", "the next chapter")
	ends(t, x, "", "6.1", "committed")
	write("ch6/gate-prep/p.md", "handed over; gate-5 OP2 is known")
	refuses(t, x, "", "6.2", "says nothing of these points for chapter 6: gate-5 OP2", "done, dropped or open")
	if _, _, errs := run(x, "", "6.2"); strings.Contains(errs, "OP1") {
		t.Errorf("it asks for the point of chapter 7: %q", errs)
	}
	write("ch6/gate-prep/p.md", "Points from earlier chapters\n- gate-5 OP2: open, the chamber is not here yet")
	ends(t, x, "", "6.2", "committed")
	write("ch6/gate/r.md", review("passed"))
	refuses(t, x, "", "gate-6", "has no row in its table \"Open points\" for these points, which the preparation leaves open: gate-5 OP2")
	write("ch6/gate/r.md", review("passed", "test the cold start (gate-5 OP2)", "chapter 7"))
	ends(t, x, "", "gate-6", "as an issue")
	write("ch6/a/a.md", "the next chapter, with a test")
	ends(t, x, "", "6.1", "committed")
	write("ch6/gate-prep/p.md", "Points from earlier chapters\n- gate-5 OP2: done, in ch6/a/a.md")
	ends(t, x, "", "6.2", "committed")
}

// A note is private: from SE an agent has its name only. It closes a note that it knows, and writes down what became of it. The text of a
// settled note stays on this machine, with whose answer it was and why; no agent can write that line for the person.
// serves: F61.g
func TestAnAgentClosesANoteWithItsReason(t *testing.T) {
	open := map[string]string{"n-1": "the pump is loud"}
	x, write := gates(t, open, true)
	const report = "docs/gates/notes-5.2.md"
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	x.Env["SE_CHAT"] = "c1"
	refuses(t, x, "", "5.2", "1 note open before gate-5: n-1")
	b, _ := x.Files.Read(report)
	draft := string(b)
	write(report, strings.Replace(draft, "## n-1\n\ndisposition:", "## n-1\n\ndisposition: dropped", 1))
	refuses(t, x, "", "5.2", "the entry n-1 has no reason")
	if len(open) != 1 {
		t.Fatal("the note is gone")
	}
	write(report, strings.Replace(draft, "## n-1\n\ndisposition:", "## n-1\n\ndisposition: dropped\nreason: not worth it\nby: terminal", 1))
	ends(t, x, "", "5.2", "1 note settled, 0 open questions for gate-5; what they said stays on this machine, in .se/settled/notes.md")
	kept, err := x.Files.Read(".se/settled/notes.md")
	for _, w := range []string{"## n-1", "the pump is loud", "dropped", "not worth it", "by: agent c1", "gate-5"} {
		if err != nil || !strings.Contains(string(kept), w) {
			t.Errorf("no %q in what is kept: %v\n%s", w, err, kept)
		}
	}
	if b, _ := x.VCS.Show("HEAD", report); len(open) != 0 || strings.Contains(string(b), "loud") || !strings.Contains(string(b), "disposition: dropped\nby: agent c1\nreason: not worth it") || strings.Contains(string(b), "terminal") {
		t.Errorf("the note is still open (%v), or its text is in the repository, or it does not say whose answer it is:\n%s", open, b)
	}

	open["n-2"] = "a second word" // typed by the person, in their own terminal
	delete(x.Env, "SE_CHAT")
	write("ch5/gate/r.md", review("failed"))
	ends(t, x, "", "gate-5", "committed")
	write("ch5/gate-prep/p.md", "handed over again")
	refuses(t, x, "", "5.2", "n-2: a second word")
	b, _ = x.Files.Read(report)
	write(report, strings.Replace(string(b), "## n-2\n\ndisposition:", "## n-2\n\ndisposition: applied\nreason: it is in", 1))
	ends(t, x, "", "5.2", "1 note settled")
	if b, _ := x.VCS.Show("HEAD", report); !strings.Contains(string(b), "applied\nby: terminal\n") || !strings.Contains(string(b), "dropped\nby: agent c1\n") {
		t.Errorf("whose answers:\n%s", b)
	}
}

// A note on a gap in a form waits for the next retro and is no question at a gate, and so does a note that somebody left to the retro.
// Both stay open, and the next gate does not ask for them again. A note that does not read stops nothing.
// serves: F61.g
func TestANoteLeftToTheRetroStaysOpen(t *testing.T) {
	open := map[string]string{"n-1": "form form/context: it has no place for the climate", "n-2": "the examples took long", "n-3": "form a team"}
	x, write := gates(t, open, true)
	const report = "docs/gates/notes-5.2.md"
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	refuses(t, x, "", "5.2", "2 notes open before gate-5: n-2: the examples took long; n-3: form a team")
	b, _ := x.Files.Read(report)
	filled := strings.Replace(string(b), "## n-2\n\ndisposition:", "## n-2\n\ndisposition: retro", 1)
	write(report, strings.Replace(filled, "## n-3\n\ndisposition:", "## n-3\n\ndisposition: applied\nreason: it is there", 1))
	ends(t, x, "", "5.2", "2 notes left open for the next retro\n1 note settled, 0 open questions for gate-5")
	if len(open) != 2 || open["n-1"] == "" || open["n-2"] == "" {
		t.Fatalf("open: %v; want the two for the retro", open)
	}
	open["n-4"] = unreadable
	write("ch6/a/a.md", "the next chapter")
	ends(t, x, "", "6.1", "committed")
	write("ch6/gate-prep/p.md", "the chapter is handed over")
	code, out, errs := run(x, "", "6.2")
	if code != 0 || !strings.Contains(out, "2 notes left open for the next retro") || !strings.Contains(errs, "1 note cannot be read and waits for the next retro: n-4") || len(open) != 3 {
		t.Errorf("the second gate: %d %q %q, open %v", code, out, errs, open)
	}
}
