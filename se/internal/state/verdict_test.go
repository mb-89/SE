package state

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/outputs"
	"se/internal/vc"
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

// chapter gives a project whose gate-1 is open, with a report that lists the fixes.
func chapter(t *testing.T, fixes string) (sio.IO, *files.Fake, *vcs.Fake) {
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
	end(t, x, tree, "gate-1", "ch1/gate/r.md", "The review of the chapter.\n\n## Listed fixes\n\n"+fixes+"\n\n## Open points\n\nnone\n")
	return x, tree, g
}

// end writes the output of a step and ends the step.
func end(t *testing.T, x sio.IO, tree *files.Fake, step, p, text string) cli.Answer {
	t.Helper()
	if err := tree.Seed(p, []byte(text)); err != nil {
		t.Fatal(err)
	}
	a := CommitStep(x, step)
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
// A report passes no gate, whoever wrote it: the bless of its issue does, and not that of another step.
func TestALineInTheReportPassesNoGate(t *testing.T) {
	x, _, _ := chapter(t, "none")
	stands(t, x, "a report", wstate.GateOpen, "gate-1", "waits for the verdict of the person")
	bless(t, x, "1.1")
	stands(t, x, "the bless of another step", wstate.GateOpen, "gate-1", "waits for the verdict of the person")
	bless(t, x, "gate-1")
	stands(t, x, "blessed", wstate.GatePassed, "2.1", "")
	if st, _ := ReadStatus(x); st.Blessed["gate-1"].By != "kim" || st.Blessed["gate-1"].Issue != "o/r#7" {
		t.Errorf("%+v", st.Blessed["gate-1"])
	}
}

// serves: F61.a, F61.d
// The person sees what the preparation handed over. After a change of the chapter before their bless, the gate is worked again: a new preparation, a
// new report, and their bless on it.
func TestAChangeBeforeTheBlessNeedsANewReport(t *testing.T) {
	x, tree, _ := chapter(t, "none")
	end(t, x, tree, "1.1", "ch1/a/a.md", "another text")
	stands(t, x, "a change after the report", wstate.GateNotReady, "1.2", "")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
	stands(t, x, "handed over again", wstate.GateOpen, "gate-1", "older than the gate preparation")
	end(t, x, tree, "gate-1", "ch1/gate/r.md", "The second review.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")
	stands(t, x, "the second report", wstate.GateOpen, "gate-1", "waits for the verdict of the person")
	bless(t, x, "gate-1")
	stands(t, x, "blessed", wstate.GatePassed, "2.1", "")
}

// serves: F37.e, F61.d
// A gate that passed stays passed: a late change of its chapter, such as a listed fix, opens neither the gate nor its preparation, and the next
// chapter goes on.
func TestAPassedGateStaysPassed(t *testing.T) {
	x, tree, _ := chapter(t, "Fix: name the unit in ch1/a/a.md")
	bless(t, x, "gate-1")
	end(t, x, tree, "2.1", "ch2/a/a.md", "the second chapter")
	if err := tree.Seed("ch1/a/a.md", []byte("the text, in cm")); err != nil {
		t.Fatal(err)
	}
	stands(t, x, "a change that is not ended", wstate.GatePassed, "1.1", "")
	end(t, x, tree, "1.1", "ch1/a/a.md", "the text of the chapter, in cm")
	stands(t, x, "a late change", wstate.GatePassed, "", "")
	if err := tree.Seed(fivesteps.Path, []byte(strings.Replace(gated, `"ch1/gate-prep/"`, `"ch1/ready/"`, 1))); err != nil {
		t.Fatal(err)
	}
	if err := tree.Seed("ch1/ready/p.md", []byte("the chapter is handed over")); err != nil {
		t.Fatal(err)
	}
	if st, err := ReadStatus(x); err != nil || st.Gate["gate-1"] != wstate.GatePassed {
		t.Errorf("another folder for the preparation: the gate is %q, %v", st.Gate["gate-1"], err)
	}
	if err := tree.Seed(fivesteps.Path, []byte(gated)); err != nil {
		t.Fatal(err)
	}
	tree.Delete("ch1/ready/p.md")
	if st, _ := ReadStatus(x); !st.Is("1.2", "green") || !st.Is("gate-1", "green") || !st.Is("2.1", "green") {
		t.Errorf("%q", st.Lines())
	}
}

// serves: F61.d
// A bless counts for exactly the report and the preparation in the commit that brings it. One that was given for another text passes nothing, and SE
// says why; the bless of the text that stands there passes the gate, also behind such a one.
func TestABlessIsOnTheReportItWasGivenFor(t *testing.T) {
	report := func(text string) string { return text + "\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n" }
	for name, change := range map[string]func(x sio.IO, tree *files.Fake, g *vcs.Fake){
		"a changed chapter and a new preparation": func(x sio.IO, tree *files.Fake, _ *vcs.Fake) {
			end(t, x, tree, "1.1", "ch1/a/a.md", "another text")
			end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
		},
		"a newer report": func(x sio.IO, tree *files.Fake, _ *vcs.Fake) {
			end(t, x, tree, "gate-1", "ch1/gate/r.md", report("The gate fails: no step serves the goal."))
		},
		"a report rewritten by hand": func(_ sio.IO, tree *files.Fake, g *vcs.Fake) {
			if err := tree.Seed("ch1/gate/r.md", []byte(report("All is well."))); err != nil {
				t.Fatal(err)
			}
			if _, err := g.Commit("by hand", nil, []string{"ch1/gate/r.md"}); err != nil {
				t.Fatal(err)
			}
		},
	} {
		x, tree, g := chapter(t, "none")
		given, err := outputs.Blessed(g, "gate-1")
		if err != nil {
			t.Fatal(err)
		}
		change(x, tree, g)
		if _, err := g.CommitEmpty("Merge work/gate-1", given); err != nil {
			t.Fatal(err)
		}
		if st, err := ReadStatus(x); err != nil || st.Gate["gate-1"] == wstate.GatePassed || len(st.Blessed) > 0 {
			t.Errorf("%s: the gate is %q, blessed %v, %v", name, st.Gate["gate-1"], st.Blessed, err)
		}
		end(t, x, tree, "gate-1", "ch1/gate/r.md", report("The last review."))
		stands(t, x, name+", and a new report", wstate.GateOpen, "gate-1", "waits for the verdict of the person")
		bless(t, x, "gate-1")
		stands(t, x, name+", and its bless", wstate.GatePassed, "2.1", "")
	}

	// A commit by hand with a word of evidence, and no report at all.
	x, tree, g := chapter(t, "none")
	tree.Delete("ch1/gate/r.md")
	if _, err := g.Commit("no report", nil, []string{"ch1/gate/r.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CommitEmpty("by hand", sio.Trailers{{Key: vc.TrailerIssue, Value: "o/r#7"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-22T21:08:00Z"},
		{Key: vc.TrailerStep, Value: "gate-1"}, {Key: vc.TrailerInputs, Value: "x"}, {Key: vc.TrailerOutput, Value: "x"}}); err != nil {
		t.Fatal(err)
	}
	stands(t, x, "a bless with no report", wstate.GateOpen, "gate-1", "passes nothing: it was given for another report")
}

// serves: F37.e, F61.d
// Whatever changed in the chapter after its preparation is a late change, whenever the yes came: before the merge too, in a squash too, and behind
// a second commit with the same bless.
func TestAChangeAfterThePreparationIsLate(t *testing.T) {
	late := func(x sio.IO, when, want string) {
		t.Helper()
		if st, err := ReadStatus(x); err != nil || st.Gate["gate-1"] != wstate.GatePassed || strings.Join(st.Late["gate-1"], " ") != want {
			t.Errorf("%s: the gate is %q, late %v, %v; want %q", when, st.Gate["gate-1"], st.Late["gate-1"], err, want)
		}
	}
	byHand := func(tree *files.Fake, g *vcs.Fake) {
		if err := tree.Seed("ch1/a/a.md", []byte("another text")); err != nil {
			t.Fatal(err)
		}
		if _, err := g.Commit("by hand", nil, []string{"ch1/a/a.md"}); err != nil {
			t.Fatal(err)
		}
	}
	x, tree, g := chapter(t, "none")
	byHand(tree, g)
	bless(t, x, "gate-1")
	late(x, "before the merge", "ch1/a/a.md")
	bless(t, x, "gate-1")
	late(x, "a second commit with the bless", "ch1/a/a.md")

	all := []string{"ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path}
	x, tree, g = chapter(t, "none")
	squash(t, x, tree, g, "work", "gate-1", all...)
	late(x, "a squash with no change", "")
	x, tree, g = chapter(t, "none")
	end(t, x, tree, "1.1", "ch1/a/a.md", "another text")
	squash(t, x, tree, g, "work", "gate-1", all...)
	late(x, "a change before the squash", "ch1/a/a.md")
	// The commit to compare with is one that main has: the squash, and no commit of the branch, which a fresh clone lacks.
	main, _, err := g.Trailed("main", vc.TrailerStep)
	if st, _ := ReadStatus(x); err != nil || !slices.ContainsFunc(main, func(c sio.Commit) bool { return c.ID == st.Looked["gate-1"] }) {
		t.Errorf("the reviewers looked at %q, which main does not have, %v", st.Looked["gate-1"], err)
	}
}

// serves: F61.d
// No process of a project takes the review and the bless away from a gate: SE reads none with a gate that asks for no verdict, before
// and after its commit.
func TestNoProcessTakesTheVerdictAway(t *testing.T) {
	for what, holds := range map[string]string{"the verdict taken out": `, holds: [{in: "ch1/gate/"}]`, "no holds": "", "another file": `, holds: [{in: "ch1/a/", verdict: true}]`} {
		x, tree, g := chapter(t, "none")
		if err := tree.Seed(fivesteps.Path, []byte(strings.Replace(gated, `, holds: [{in: "ch1/gate/", verdict: true}]`, holds, 1))); err != nil {
			t.Fatal(err)
		}
		for _, when := range []string{"as written", "committed"} {
			if st, err := ReadStatus(x); err == nil || !strings.Contains(err.Error(), "gate-1 is a gate and asks for no verdict") || st.Gate["gate-1"] == wstate.GatePassed {
				t.Errorf("%s, %s: the gate is %q, %v", what, when, st.Gate["gate-1"], err)
			}
			if _, err := g.Commit("process", nil, []string{fivesteps.Path}); when == "as written" && err != nil {
				t.Fatal(err)
			}
		}
	}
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
	own, _, err := g.Trailed("main.."+branch, vc.TrailerStep)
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
// A squash has no commit of the branch: its message says which steps were done and which evidence was blessed. The bless goes with its evidence.
func TestTheBlessOutlivesASquash(t *testing.T) {
	x, tree, g := chapter(t, "none")
	all := []string{"ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path}
	squash(t, x, tree, g, "work", "gate-1", all...)
	stands(t, x, "squashed", wstate.GatePassed, "2.1", "")
	if st, _ := ReadStatus(x); st.Blessed["gate-1"].By != "kim" || len(st.Open) > 0 {
		t.Errorf("%+v, open %v", st.Blessed["gate-1"], st.Open)
	}
	end(t, x, tree, "1.1", "ch1/a/a.md", "another text")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
	stands(t, x, "changed after the squash", wstate.GatePassed, "2.1", "")
}

// serves: F61.d
// A squash blesses only what it names: a card that brings a gate in blesses no gate. The report that it brings counts, and no text that changed on
// the branch after its checkpoint.
func TestASquashBlessesOnlyItsEvidence(t *testing.T) {
	x, tree, g := chapter(t, "none")
	squash(t, x, tree, g, "work", "", "ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path)
	stands(t, x, "a card with no step", wstate.GateOpen, "gate-1", "waits for the verdict of the person")

	x, tree, g = chapter(t, "Fix: name the unit in ch1/a/a.md")
	if err := tree.Seed("ch1/gate/r.md", []byte("The review.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Commit("by hand", nil, []string{"ch1/gate/r.md"}); err != nil {
		t.Fatal(err)
	}
	squash(t, x, tree, g, "work", "gate-1", "ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path)
	stands(t, x, "a report that changed after its checkpoint", wstate.GateOpen, "gate-1", "it was given for another report")
}
