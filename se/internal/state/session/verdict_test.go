package session

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/state/late"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/outputs"
	"se/internal/vc/trail"
	wstate "se/internal/work/state"
)

// A chapter with one step, its preparation and its gate.
const gated = `package model
uses: {
	"1.1": #Step & {owns: ["ch1/a/"]}
	"1.2": #Step & {inputs: ["1.1"], owns: ["ch1/gate-prep/"]}
	"gate-1": #Step & {kind: "gate", inputs: ["1.2"], owns: ["ch1/gate/"], holds: [{in: "ch1/gate/", verdict: true}]}
	"2.1": #Step & {inputs: ["gate-1"], owns: ["ch2/a/"]}
}
`

// chapter gives a project whose gate-1 is open, with a report that proposes the verdict line.
func chapter(t *testing.T, line string) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	x, tree, g := project(t, "work")
	tree.Delete(fivesteps.Path)
	if err := tree.Seed(fivesteps.Path, []byte(gated)); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	end(t, x, tree, "1.1", "ch1/a/a.md", "the text of the chapter")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "the chapter is handed over")
	end(t, x, tree, "gate-1", "ch1/gate/r.md", "The review of the chapter.\n\n## Open points\n\nnone\n\n"+line+"\n")
	return x, tree, g
}

// end writes the output of a step and ends the step.
func end(t *testing.T, x sio.IO, tree *files.Fake, step, p, text string) cli.Answer {
	t.Helper()
	if err := tree.Seed(p, []byte(text)); err != nil {
		t.Fatal(err)
	}
	a := CommitStep(x, step, Ending{})
	if a.Kind != cli.Done {
		t.Fatalf("se %s: %+v", step, a)
	}
	return a
}

// stands checks the state of gate-1 and the step that comes next.
func stands(t *testing.T, x sio.IO, when, gate, next, waits string) {
	t.Helper()
	st, err := ReadStatus(x)
	if err != nil {
		t.Fatal(err)
	}
	got := ""
	if st.Next != nil {
		got = st.Next.ID
	}
	if st.Gate["gate-1"] != gate || got != next || !strings.Contains(st.Waits[next], waits) {
		t.Errorf("%s: the gate is %q, next %s (%q); want %q, next %s, waiting for %q", when, st.Gate["gate-1"], got, st.Waits[got], gate, next, waits)
	}
}

// bless merges the branch of the gate as the flow tool does, once the person blessed its issue.
func bless(t *testing.T, x sio.IO, step string) {
	t.Helper()
	ts, err := outputs.Blessed(x.VCS, step)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := x.VCS.CommitEmpty("Merge work/"+step, ts); err != nil {
		t.Fatal(err)
	}
}

// serves: F61.d
// The line in a report passes no gate, whoever wrote it: the bless of its issue does, and not that of another step.
func TestALineInTheReportPassesNoGate(t *testing.T) {
	x, _, _ := chapter(t, "Verdict: passed, by Kim")
	stands(t, x, "a report that says passed", wstate.GateOpen, "gate-1", "waits for the bless of the person")
	if st, _ := ReadStatus(x); !slices.Equal(st.HandIn, []string{"gate-1"}) {
		t.Errorf("to hand in: %v", st.HandIn)
	}
	if st, _ := ReadStatus(x); !strings.HasSuffix(st.Lines()[0], "next: gate-1: waits for the bless of the person") {
		t.Errorf("se state: %q", st.Lines()[0])
	}
	bless(t, x, "1.1")
	stands(t, x, "the bless of another step", wstate.GateOpen, "gate-1", "waits for the bless of the person")
	bless(t, x, "gate-1")
	stands(t, x, "blessed", wstate.GatePassed, "2.1", "")
	if st, _ := ReadStatus(x); st.Blessed["gate-1"].By != "kim" || st.Blessed["gate-1"].Issue != "o/r#7" || len(st.HandIn) != 0 {
		t.Errorf("%+v, to hand in: %v", st.Blessed["gate-1"], st.HandIn)
	}
}

// serves: F61.a
// The person sees only what the preparation handed over: a change of the chapter after the report brings the preparation first,
// and a bless on the older report counts no more.
func TestAChangeOpensTheGateAgain(t *testing.T) {
	for _, blessed := range []bool{false, true} {
		x, tree, _ := chapter(t, "Verdict: passed, by the reviewer")
		if blessed {
			bless(t, x, "gate-1")
		}
		_ = tree.Seed("ch1/gate-prep/p.md", []byte("handed over in other words"))
		if st, err := ReadStatus(x); err != nil || len(st.HandIn) != 0 || st.Gate["gate-1"] != wstate.GateNotReady {
			t.Errorf("blessed %v, a change that is not committed: %v, the gate is %s; %v", blessed, st.HandIn, st.Gate["gate-1"], err)
		}
		end(t, x, tree, "1.1", "ch1/a/a.md", "another text")
		stands(t, x, "a change after the report", wstate.GateNotReady, "1.2", "")
		end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
		stands(t, x, "handed over again", wstate.GateOpen, "gate-1", "older than the gate preparation")
		end(t, x, tree, "gate-1", "ch1/gate/r.md", "The second review.\n\n## Open points\n\nnone\n\nVerdict: passed, by the reviewer\n")
		stands(t, x, "the second report", wstate.GateOpen, "gate-1", "waits for the bless of the person")
		bless(t, x, "gate-1")
		stands(t, x, "blessed again", wstate.GatePassed, "2.1", "")
	}
}

// serves: F61.d
// What the reviewer finds is repaired before the person sees the gate, twice in a row too.
func TestARepairComesBeforeThePerson(t *testing.T) {
	for line, says := range map[string]string{
		"Verdict: failed, by the reviewer": "the reviewer says failed: repair the chapter",
	} {
		x, tree, _ := chapter(t, line)
		for _, time := range []string{"once", "twice"} {
			stands(t, x, line, wstate.GateNotReady, "1.2", says)
			if st, _ := ReadStatus(x); len(st.HandIn) != 0 {
				t.Errorf("%s: to hand in: %v", line, st.HandIn)
			}
			end(t, x, tree, "1.1", "ch1/a/a.md", "the text, repaired "+time)
			end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over after the repair, "+time)
			stands(t, x, "repaired", wstate.GateOpen, "gate-1", "older than the gate preparation")
			end(t, x, tree, "gate-1", "ch1/gate/r.md", "Another review, "+time+".\n\n## Open points\n\nnone\n\n"+line+"\n")
		}
	}
}

// serves: F61.d
// One review, then the person: after "passed with fixes" the author logs each fix in the report, and no second reviewer comes.
func TestLoggedFixesGoToThePerson(t *testing.T) {
	const review = "The review.\n\n## Open points\n\nnone\n\nVerdict: passed with fixes, by the reviewer\n"
	x, tree, _ := chapter(t, "Verdict: passed with fixes, by the reviewer\nFix: name the unit\n- Fix: spell the title right")
	stands(t, x, "the review", wstate.GateNotReady, "1.2", "passed with fixes; name the unit; spell the title right: repair")
	end(t, x, tree, "1.1", "ch1/a/a.md", "the text, repaired")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over after the repair")
	stands(t, x, "repaired and not logged", wstate.GateOpen, "gate-1", "not logged: name the unit; spell the title right")

	end(t, x, tree, "gate-1", "ch1/gate/r.md", review+"Fix: name the unit. Done: a.md:1\n- Fix: spell the title right\n")
	stands(t, x, "logged in part", wstate.GateOpen, "gate-1", "not logged: spell the title right")
	if st, _ := ReadStatus(x); len(st.HandIn) != 0 {
		t.Errorf("one fix has no answer, and the gate goes to the person: %v", st.HandIn)
	}
	end(t, x, tree, "gate-1", "ch1/gate/r.md", review+"Fix: name the unit. Done: a.md:1\n- Fix: spell the title right. Not done: it is a quotation\n")
	stands(t, x, "logged", wstate.GateOpen, "gate-1", "waits for the bless of the person")
	bless(t, x, "gate-1")
	stands(t, x, "blessed", wstate.GatePassed, "2.1", "")

	end(t, x, tree, "1.1", "ch1/a/a.md", "a late change")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
	stands(t, x, "a late change", wstate.GateOpen, "gate-1", "a reviewer with a fresh context writes a new one")
}

// serves: F37.e
// A checkpoint that says that SE's checks were enough lets the bless stand; with none it blesses nothing.
func TestChecksLetTheBlessStand(t *testing.T) {
	for _, blessed := range []bool{true, false} {
		x, tree, _ := chapter(t, "Verdict: passed, by the reviewer")
		if blessed {
			bless(t, x, "gate-1")
		}
		end(t, x, tree, "1.1", "ch1/a/a.md", "another layout")
		end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
		model, err := state.Model(x.Files, x.VCS)
		if err != nil {
			t.Fatal(err)
		}
		if line, no := Carry(x, model, late.Gate{Step: model[2], Review: late.Review{Size: late.SizeTools, Why: "nothing was touched"}}); no != nil || line != "gate-1: no new review, nothing was touched" {
			t.Fatal(line, no)
		}
		if blessed {
			stands(t, x, "checked after the bless", wstate.GatePassed, "2.1", "")
		} else {
			stands(t, x, "checked with no bless", wstate.GateOpen, "gate-1", "waits for the bless of the person")
		}
	}
}

// What stands behind the words of the reviewer is the author's, in whatever form; what the reviewer says or cites answers nothing.
// serves: F61.d
func TestTheAnswerStandsBehindTheReviewersWords(t *testing.T) {
	const verdict = "## The verdict\n\nVerdict: passed with fixes, by the reviewer\n"
	const open, logged = "not logged: ", "waits for the bless of the person"
	for _, c := range []struct{ fix, now, says string }{
		{"Fix: name the unit.", "Fix: name the unit. Done: a.md:1", logged},
		{"Fix: name the unit.", "Fix: name the unit. **Done:** a.md:1", logged},
		{"Fix: name the unit.", "Fix: name the unit. **Not done:** it is a quotation", logged},
		{"Fix: write \"in ms.\"", "Fix: write \"in ms.\" Done: a.md:1", logged},
		{"Fix: write `ms.`", "Fix: write `ms.` Done: a.md:1", logged},
		{"Fix: name the unit", "Fix: name the unit (Done: a.md:1)", logged},
		{"Fix: name the unit", "Fix: name the unit - Done: a.md:1", logged},
		{"Fix: name the unit", "Fix: name the unit → Done: a.md:1", logged},
		{"Fix: name the unit", "Fix: name the unit; Done: a.md:1", logged},
		{"Fix: name the unit", "Fix: name the unit: Done: a.md:1", logged},
		{"Fix: name the unit", "Fix: name the unit Done: a.md:1", logged},
		{"Fix: name the unit.", "Fix: name the unit; done: a.md:1", logged},
		{"Fix: a 3.5\" disk is no unit", "Fix: a 3.5\" disk is no unit. Done: \"a.md\":1", logged},
		{"Fix: name the unit", "Fix: name the unit\n  Done: a.md:1", logged},
		{"- Fix: name the unit", "- [x] Fix: name the unit\n  - Not done: it is a quotation", logged},
		{"| Fix: name the unit | |", "| Fix: name the unit | Done: a.md:1 |", logged},
		{"Fix: strike the row that says Done: x", "Fix: strike the row that says Done: x. Done: a.md:1", logged},
		{"Fix: say when, e.g. Done: later.", "Fix: say when, e.g. Done: later.", open},
		{"Fix: strike 'Done: x' and „Done: y“ and «Done: z» and *Done: u*", "Fix: strike 'Done: x' and „Done: y“ and «Done: z» and *Done: u*", open},
		{"Fix: name the unit.", "Fix: name the unit. Done: <proof>", open},
		{"Fix: name the unit.", "Fix: name the unit. Done:", open},
		{"Fix: name the unit.", "Fix: name the unit. It is done", open},
		{"Fix: name the unit.", "Fix: give the unit. Done: a.md:1", open}, // the words of the reviewer changed, so nobody knows whose they are
	} {
		x, tree, _ := chapter(t, verdict+c.fix)
		stands(t, x, c.fix, wstate.GateNotReady, "1.2", "repair the chapter")
		end(t, x, tree, "1.1", "ch1/a/a.md", "the text, repaired")
		end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over after the repair")
		stands(t, x, c.fix+", and repaired", wstate.GateOpen, "gate-1", open)
		_ = tree.Seed("ch1/gate/r.md", []byte("The review.\n\n## Open points\n\nnone\n\n"+verdict+c.now+"\n"))
		if a := CommitStep(x, "gate-1", Ending{}); a.Kind != cli.Done {
			if c.says == logged || c.fix != c.now {
				t.Errorf("%s: %+v", c.now, a)
			}
			continue
		}
		stands(t, x, c.now, wstate.GateOpen, "gate-1", c.says)
	}
}

// An answer behind changed words of the reviewer is asked for once more, behind the words that now stand there: no circle.
func TestAnAnswerBehindChangedWordsIsWrittenAnew(t *testing.T) {
	x, tree, _ := chapter(t, "Verdict: passed with fixes, by the reviewer\nFix: name the unit.")
	end(t, x, tree, "1.1", "ch1/a/a.md", "the text, repaired")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over after the repair")
	const head = "The review.\n\n## Open points\n\nnone\n\nVerdict: passed with fixes, by the reviewer\n"
	end(t, x, tree, "gate-1", "ch1/gate/r.md", head+"Fix: give the unit. Done: a.md:1\n")
	stands(t, x, "changed words", wstate.GateOpen, "gate-1", "not logged: give the unit. Done: a.md:1")
	end(t, x, tree, "gate-1", "ch1/gate/r.md", head+"Fix: name the unit. Done: a.md:1\n")
	stands(t, x, "the words of the reviewer again", wstate.GateOpen, "gate-1", "waits for the bless of the person")
}

// squash ends the work on the branch as GitHub does with a squash: one commit on main, with the message of the flow tool. With
// step the bless is of that step, else of a card with no step.
func squash(t *testing.T, x sio.IO, tree *files.Fake, g *vcs.Fake, branch, step string, paths ...string) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	bless, err := outputs.Blessed(g, step)
	must(err)
	if step == "" {
		bless = bless[:2]
	}
	own, _, err := g.Trailed("main.."+branch, trail.TrailerStep)
	must(err)
	text := map[string][]byte{}
	for _, p := range paths {
		text[p], err = tree.Read(p)
		must(err)
	}
	must(g.Checkout("main"))
	for p, b := range text {
		must(tree.Seed(p, b))
	}
	_, err = g.Commit("Merge "+branch, outputs.Squashed(own, bless), paths)
	must(err)
	must(g.CheckoutNew("after-" + branch))
}

// serves: F61.d
// A squash has no commit of the branch: its message says which steps were done and which evidence was blessed.
func TestTheBlessOutlivesASquash(t *testing.T) {
	x, tree, g := chapter(t, "Verdict: passed, by the reviewer")
	all := []string{"ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path}
	squash(t, x, tree, g, "work", "gate-1", all...)
	stands(t, x, "squashed", wstate.GatePassed, "2.1", "")
	if st, _ := ReadStatus(x); st.Blessed["gate-1"].By != "kim" || len(st.Open) > 0 {
		t.Errorf("%+v, open %v", st.Blessed["gate-1"], st.Open)
	}
	squashed, err := g.Tip("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	// A card whose branch began on the branch of the gate brings the same checkpoints again.
	if err := g.Checkout("work"); err != nil {
		t.Fatal(err)
	}
	again, _, err := g.Trailed("work", trail.TrailerStep)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Checkout("after-work"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CommitEmpty("Merge work/other", outputs.Squashed(again, sio.Trailers{{Key: trail.TrailerIssue, Value: "o/r#8"}, {Key: trail.TrailerBlessed, Value: "kim 2026-12-23T21:08:00Z"}})); err != nil {
		t.Fatal(err)
	}
	stands(t, x, "the same checkpoints again", wstate.GatePassed, "2.1", "")
	// A card changes the chapter, SE's checks are enough, and its branch is squashed too.
	end(t, x, tree, "1.1", "ch1/a/a.md", "another layout")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over with another layout")
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	if _, no := Carry(x, model, late.Gate{Step: model[2], Review: late.Review{Size: late.SizeTools, Why: "nothing was touched"}}); no != nil {
		t.Fatal(no)
	}
	stands(t, x, "checked on the branch", wstate.GatePassed, "2.1", "")
	own, _, err := g.Trailed("after-work", trail.TrailerStep)
	if err != nil {
		t.Fatal(err)
	}
	own = own[:3] // of the card: the checkpoints of 1.1, 1.2 and the gate
	if !strings.Contains(own[0].Trailers.Get(wstate.TrailerReview), "nothing was touched") {
		t.Fatalf("the newest is %v", own[0].Trailers)
	}
	keep := map[string][]byte{}
	for _, p := range all[:2] {
		if keep[p], err = tree.Read(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Checkout(squashed); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("card"); err != nil {
		t.Fatal(err)
	}
	for p, b := range keep {
		_ = tree.Seed(p, b)
	}
	if _, err := g.Commit("Merge work/late", outputs.Squashed(own, sio.Trailers{{Key: trail.TrailerIssue, Value: "o/r#9"}, {Key: trail.TrailerBlessed, Value: "kim 2026-12-24T21:08:00Z"}}), all[:2]); err != nil {
		t.Fatal(err)
	}
	stands(t, x, "a late change, squashed", wstate.GatePassed, "2.1", "")
	// The evidence changes: the bless is of the old one.
	end(t, x, tree, "1.1", "ch1/a/a.md", "another text")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
	stands(t, x, "changed after the squash", wstate.GateOpen, "gate-1", "older than the gate preparation")
}

// serves: F61.d
// A squash blesses only what it names: a card that brings a gate in blesses no gate, and a text that changed on the branch after
// its checkpoint is not the one that the checkpoint was made for.
func TestASquashBlessesOnlyItsEvidence(t *testing.T) {
	x, tree, g := chapter(t, "Verdict: passed, by the reviewer")
	squash(t, x, tree, g, "work", "", "ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path)
	stands(t, x, "a card with no step", wstate.GateOpen, "gate-1", "waits for the bless of the person")

	x, tree, g = chapter(t, "Verdict: passed with fixes, by the reviewer\nFix: name the unit")
	if err := tree.Seed("ch1/gate/r.md", []byte("The review.\n\n## Open points\n\nnone\n\nVerdict: passed, by nobody\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Commit("by hand", nil, []string{"ch1/gate/r.md"}); err != nil {
		t.Fatal(err)
	}
	squash(t, x, tree, g, "work", "gate-1", "ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path)
	stands(t, x, "a report that changed after its checkpoint", wstate.GateOpen, "gate-1", "")
	if st, _ := ReadStatus(x); len(st.HandIn) > 0 || len(st.Changed["gate-1"]) == 0 {
		t.Errorf("to hand in %v, changed %v", st.HandIn, st.Changed)
	}
}
