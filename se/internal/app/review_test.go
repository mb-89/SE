package app

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/outputs"
	"se/internal/vc"
)

// threeGates is a process with the steps of SE that hold requirements, decisions, budgets and contracts, and their gates.
const threeGates = `package model
#Stop: #StepDef & {#params: {n: int}, with: #params, kind: "gate", tags: "chapter-\(with.n)": true, holds: [{in: "ch\(with.n)/gate/", verdict: true}], owns: ["ch\(with.n)/gate/"]}
uses: {
	"3.1": #Step & {tags: "chapter-3": true, owns: ["ch3/notes/"]}
	"3.2": #Step & {tags: "chapter-3": true, owns: ["ch3/reqs/"], holds: [{in: "ch3/reqs/", items: {prefix: "F", says: "one"}}]}
	"3.5": #Step & {tags: {"chapter-3": true, "gate-prep": true}, inputs: ["3.1", "3.2"], owns: ["ch3/gate-prep/"]}
	"gate-3": #Stop & {with: n: 3, inputs: ["3.5"]}
	"5.4": #Step & {tags: "chapter-5": true, inputs: ["3.2"], owns: ["ch5/dec/"], holds: [{in: "ch5/dec/", items: {prefix: "D", says: "one"}}]}
	"5.6": #Step & {tags: "chapter-5": true, inputs: ["5.4"], owns: ["ch5/fit/"]}
	"5.7": #Step & {tags: {"chapter-5": true, "gate-prep": true}, inputs: ["5.4", "5.6"], owns: ["ch5/gate-prep/"]}
	"gate-5": #Stop & {with: n: 5, inputs: ["5.7"]}
	"6.3": #Step & {tags: "chapter-6": true, inputs: ["5.4"], owns: ["ch6/contracts/"]}
	"6.9": #Step & {tags: {"chapter-6": true, "gate-prep": true}, inputs: ["6.3"], owns: ["ch6/gate-prep/"]}
	"gate-6": #Stop & {with: n: 6, inputs: ["6.9"]}
}
`

// threePassed gives a project of threeGates with chapter 3 and chapter 5 behind their passed gates, and the writer of its files.
func threePassed(t *testing.T) (x sio.IO, write func(p, text string)) {
	t.Helper()
	x, write = gates(t, nil, true)
	write(fivesteps.Path, threeGates)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	write("ch3/notes/n.md", "How we work on it.\n")
	ends(t, x, "", "3.1", "committed")
	write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the photos.\n- F2: It opens the exit.\n")
	ends(t, x, "", "3.2", "committed")
	pass(t, x, write, "3", "3.5")
	write("ch5/dec/d.md", "- D1: One hub for all.\n- D2: Files stay local (serves F1).\n")
	ends(t, x, "", "5.4", "committed")
	write("ch5/fit/f.md", "It starts in 2 seconds.\n")
	ends(t, x, "", "5.6", "committed")
	pass(t, x, write, "5", "5.7")
	write("ch6/contracts/c.md", "It takes a file and gives a number.\n")
	ends(t, x, "", "6.3", "committed")
	pass(t, x, write, "6", "6.9")
	return x, write
}

// pass prepares the gate of the chapter and gives it the bless of the person.
func pass(t *testing.T, x sio.IO, write func(p, text string), chapter, prep string) {
	t.Helper()
	write("ch"+chapter+"/gate-prep/p.md", "The chapter is handed over.\n")
	ends(t, x, "", prep, "committed")
	write("ch"+chapter+"/gate/r.md", "The review.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")
	ends(t, x, "", "gate-"+chapter, "ready for the person, as an issue")
	blesses(t, x, "gate-"+chapter)
}

// F37.e: what the change touches decides the size of the review, and no line of the steps with decisions, budgets and
// contracts is too small for one.
func TestSizeOfAReview(t *testing.T) {
	for _, c := range []struct{ name, gate, path, text, want string }{
		{"a new layout", "gate-3", "ch3/reqs/r.md", "# Requirements\r\n\r\n\r\n- F1: It counts\r\n  the photos.\r\n- F2: It opens the   exit.\r\n", "checks only, the text of the chapter is the one of the last review"},
		{"a text with no item", "gate-3", "ch3/notes/n.md", "How we all work on it.\n", "checks only, no requirement, interface, budget or decision was touched"},
		{"a requirement", "gate-3", "ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the films.\n- F2: It opens the exit.\n", "review of the change only, F1 changed since the last passed gate"},
		{"a new requirement", "gate-3", "ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the photos.\n- F2: It opens the exit.\n- F3: It prints.\n", "review of the change only, F3 changed since the last passed gate"},
		{"a requirement that goes", "gate-3", "ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the photos.\n", "review of the change only, F2 changed since the last passed gate"},
		{"a story in its place", "gate-3", "ch3/notes/s.md", "---\nid: S1\nkind: story\n---\n\nA day at the desk.\n", "checks only, no requirement, interface, budget or decision was touched"},
		{"a file of no known form", "gate-3", "ch3/notes/x.yaml", "a: 1\n", "review of the change only, ch3/notes/x.yaml changed since the last passed gate"},
		{"a decision of the gate", "gate-5", "ch5/dec/d.md", "- D1: One hub for each.\n- D2: Files stay local (serves F1).\n", "review of the whole chapter, the decision D1 changed"},
		{"a budget", "gate-5", "ch5/fit/f.md", "It starts in 3 seconds.\n", "review of the change only, ch5/fit/f.md changed since the last passed gate"},
		{"a contract", "gate-6", "ch6/contracts/c.md", "It takes a folder and gives a number.\n", "review of the change only, ch6/contracts/c.md changed since the last passed gate"},
		{"a contract in two paragraphs", "gate-6", "ch6/contracts/c.md", "It takes a file\n\nand gives a number.\n", "review of the change only, ch6/contracts/c.md changed since the last passed gate"},
		{"a new empty file", "gate-6", "ch6/contracts/e.yaml", "", "review of the change only, ch6/contracts/e.yaml changed since the last passed gate"},
		{"a sentence beside the items", "gate-3", "ch3/reqs/r.md", "# Requirements\n\nNone of them holds at night.\n\n- F1: It counts the photos.\n- F2: It opens the exit.\n- F3: It prints.\n", "review of the change only, F3, ch3/reqs/r.md changed since the last passed gate"},
		{"another chapter", "gate-6", "ch5/fit/f.md", "It starts in 3 seconds.\n", "checks only, the text of the chapter is the one of the last review"},
	} {
		x, write := threePassed(t)
		write(c.path, c.text)
		model, err := state.Model(x.Files, x.VCS)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range model {
			if g.ID != c.gate {
				continue
			}
			r, ok, err := reviewOf(x, g)
			if err != nil || !ok || r.Says() != c.want {
				t.Errorf("%s: %q %v %v; want %q", c.name, r.Says(), ok, err, c.want)
			}
		}
	}
	x, write := gates(t, nil, true) // a gate that was never reviewed has no smaller review
	write("ch5/a/a.md", "the text of the chapter")
	model, _ := state.Model(x.Files, x.VCS)
	for _, g := range model {
		if _, ok, err := reviewOf(x, g); ok || err != nil {
			t.Errorf("%s was never reviewed: %v %v", g.ID, ok, err)
		}
	}
}

// F37.e: when nothing that asks for a review changed, the bless of the person stands after the checks of SE, and with an
// error it does not.
func TestChecksOnlyLetsTheBlessStand(t *testing.T) {
	x, write := threePassed(t)
	x.Env["SE_CHAT"] = "c1" // an agent works: no person is needed
	write("ch3/notes/n.md", "How we all work on it.\n")
	ends(t, x, "", "3.1", "committed")
	write("ch3/gate-prep/p.md", "The chapter is handed over again.\n")
	write("se.yaml", "rule.chk-030.level: error\n")
	write("ch3/notes/n.md", "How we all work on [it](gone.md).\n")
	ends(t, x, "", "3.1", "committed")
	if code, _, errs := run(x, "", "3.5"); code == 0 || !strings.Contains(errs, "SE's checks of the chapter find: chk-030") {
		t.Errorf("with an error: %d %q", code, errs)
	}
	if st, _ := state.ReadStatus(x); st.Gate["gate-3"] == "passed" && len(st.Changed["3.5"]) == 0 {
		t.Errorf("the gate passed with an error")
	}
	write("ch3/notes/n.md", "How we all work on it.\n")
	ends(t, x, "", "3.1", "committed")
	ends(t, x, "", "3.5", "gate-3: no new review, no requirement, interface, budget or decision was touched")
	st, err := state.ReadStatus(x)
	if b := st.Blessed["gate-3"]; err != nil || st.Gate["gate-3"] != "passed" || b.By != "kim" {
		t.Errorf("the gate after the checks: %q %+v %v", st.Gate["gate-3"], b, err)
	}
}

// F61.f, F37.e: a late change of a requirement is reviewed at each gate that it reaches, each against the text that the person
// passed there. The reviewers get the change and what it touches, their report needs a part on it, and the person is asked again: their yes
// was to another text.
func TestLateChangeIsReviewedAtEachGate(t *testing.T) {
	x, write := threePassed(t)
	write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the films.\n- F2: It opens the exit.\n")
	ends(t, x, "", "3.2", "committed")
	write("ch3/gate-prep/p.md", "The chapter is handed over again.\n")
	ends(t, x, "", "3.5", "gate-3: review of the change only, F1 changed since the last passed gate")
	_, out, _ := run(x, "", "gate-3")
	for _, w := range []string{"Review what changed for gate-3 since the last passed gate", "and what that change touches, round 1. Read only these files: ch3/reqs/r.md, ch3/gate/.",
		"rounds 2 to 7. Read only these files: ch3/reqs/r.md, ch3/gate/.", "F1 was:\n> It counts the photos.", "F1 is now:\n> It counts the films."} {
		if !strings.Contains(out, w) {
			t.Errorf("the brief lacks %q:\n%s", w, out)
		}
	}
	for _, w := range []string{"F2", "ch3/notes/"} {
		if strings.Contains(out[strings.Index(out, "Review what changed"):], w) {
			t.Errorf("the brief holds %q, which did not change:\n%s", w, out)
		}
	}
	write("ch3/gate/r.md", "Another review.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")
	refuses(t, x, "", "gate-3", `has no part "Change since `, "F1 changed since the last passed gate")
	r, _, _ := reviewOf(x, gateStep(t, x, "gate-3"))
	write("ch3/gate/r.md", "The review.\n\n## "+r.Part()+"\n\nNo finding on films.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")
	ends(t, x, "", "gate-3", "gate-3: ready for the person, as an issue")
	if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-3"] != "open" || !slices.Contains(st.HandIn, "gate-3") {
		t.Errorf("nobody asks the person: %q %v, %v", st.Gate["gate-3"], st.HandIn, err)
	}
	if b, err := x.Files.Read(issuePath("gate-3.2")); err != nil || !strings.Contains(string(b), "You passed this before. Since then something changed: F1 changed since the last passed gate.") {
		t.Errorf("the person does not read what changed: %v\n%s", err, b)
	}
	blesses(t, x, "gate-3")
	// the change goes on into chapter 5, whose gate is measured from its own yes
	write("ch5/dec/d.md", "- D1: One hub for all.\n- D2: Films stay local (serves F1).\n")
	ends(t, x, "", "5.4", "committed")
	write("ch5/fit/f.md", "It starts in 2 seconds, with films too.\n")
	ends(t, x, "", "5.6", "committed")
	write("ch5/gate-prep/p.md", "The chapter is handed over again.\n")
	ends(t, x, "", "5.7", "gate-5: review of the whole chapter, the decision D2 changed")
	if _, out, _ = run(x, "", "gate-5"); !strings.Contains(out, "Review gate-5, round 1. Read only these files: ch5/dec/, ch5/fit/") {
		t.Errorf("the brief of the whole chapter:\n%s", out)
	}
	write("ch5/gate/r.md", "The review, again.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")
	ends(t, x, "", "gate-5", "gate-5: ready for the person, as an issue") // a decision changed: they say yes again
}

// serves: F61.f, F61.d
// A gate that the person never passed is reviewed whole, also when a report on an older text is there. After a second change in a row the review is
// measured from the last yes, and not from the last report. A new layout after a report asks for no reviewer.
func TestTheReviewIsMeasuredFromTheLastPassedGate(t *testing.T) {
	const reqs = "# Requirements\n\n- F1: It counts the %s.\n- F2: It opens %s.\n"
	x, write := gates(t, nil, true)
	write(fivesteps.Path, threeGates)
	step := func(what, exit, says string) {
		t.Helper()
		write("ch3/reqs/r.md", fmt.Sprintf(reqs, what, exit))
		ends(t, x, "", "3.2", "committed")
		write("ch3/gate-prep/p.md", "Handed over: "+what+", "+exit)
		ends(t, x, "", "3.5", says)
	}
	report := func(part string) {
		t.Helper()
		write("ch3/gate/r.md", "The review.\n\n"+part+"\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")
		ends(t, x, "", "gate-3", "as an issue")
	}
	write("ch3/notes/n.md", "How we work on it.\n")
	ends(t, x, "", "3.1", "committed")
	step("photos", "the exit", "committed")
	report("The first.")
	step("films", "the exit", "committed")
	if r, ok, err := reviewOf(x, gateStep(t, x, "gate-3")); ok || err != nil {
		t.Errorf("a gate that nobody passed: %q %v", r.Says(), err)
	}
	report("The second.")
	step("films", "  the exit", "gate-3: no new review, the text of the chapter is the one of the last review")
	blesses(t, x, "gate-3")
	step("prints", "the exit", "gate-3: review of the change only, F1 changed")
	r, _, _ := reviewOf(x, gateStep(t, x, "gate-3"))
	report("## " + r.Part() + "\n\nNo finding on this.")
	step("prints", "no exit", "gate-3: review of the change only, F1, F2 changed since the last passed gate")
}

// se step done gives a lost checkpoint back, and no word of the person: a gate stays with them, and a decision that changed since
// the last review is reviewed.
// serves: F61.d, F37.e, F64.c
func TestStepDoneIsNoReviewOfAGate(t *testing.T) {
	x, write := threePassed(t)
	x.Env["SE_CHAT"] = "c1"
	write("ch5/dec/d.md", "- D1: One hub for each project.\n- D2: Files stay local (serves F1).\n")
	ends(t, x, "", "5.4", "committed")
	for _, id := range []string{"5.6", "5.7"} {
		if code, _, errs := run(x, "", "step", "done", id, "--reason", "it holds"); code != 0 {
			t.Fatalf("%s: %d %q", id, code, errs)
		}
	}
	if code, _, errs := run(x, "", "step", "done", "gate-5", "--reason", "it holds"); code != 2 || !strings.Contains(errs, "only the person passes gate-5") {
		t.Errorf("step done of a gate: %d %q", code, errs)
	}
	code, out, errs := run(x, "", "gate-5")
	st, err := state.ReadStatus(x)
	if err != nil || st.Gate["gate-5"] == "passed" || strings.Contains(out, "no new review") {
		t.Errorf("the gate is %q after se gate-5: %d %q %q %v", st.Gate["gate-5"], code, out, errs, err)
	}
}

// gateStep gives the step of the gate.
func gateStep(t *testing.T, x sio.IO, id string) state.Step {
	t.Helper()
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	return model[slices.IndexFunc(model, func(s state.Step) bool { return s.ID == id })]
}

// serves: F61.f, F37.e
// The reviewer of a change sees all that changed on a page: the items, and what stands beside them.
func TestTheBriefShowsWhatStandsBesideTheItems(t *testing.T) {
	x, write := threePassed(t)
	write("ch3/reqs/r.md", "# Requirements\n\nNone of them holds at night.\n\n- F1: It counts the films.\n- F2: It opens the exit.\n")
	ends(t, x, "", "3.2", "committed")
	write("ch3/gate-prep/p.md", "The chapter is handed over again.\n")
	ends(t, x, "", "3.5", "gate-3: review of the change only, F1, ch3/reqs/r.md changed since the last passed gate")
	_, out, _ := run(x, "", "gate-3")
	for _, w := range []string{"F1 is now:\n> It counts the films.", "ch3/reqs/r.md was:\n> nothing\nch3/reqs/r.md is now:\n> None of them holds at night.\n"} {
		if !strings.Contains(out, w) {
			t.Errorf("the brief lacks %q:\n%s", w, out)
		}
	}
	if strings.Contains(out, "It opens the exit") {
		t.Errorf("the brief holds an item that stayed:\n%s", out)
	}
}

// serves: F37.e, F61.d
// A squash can put a review and a later change into one commit. The text that was reviewed is nowhere then, so the whole chapter is read.
func TestASquashOfAReviewAndAChangeAsksForTheWholeChapter(t *testing.T) {
	x, write := gates(t, nil, true)
	write(fivesteps.Path, threeGates)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	if err := x.VCS.CheckoutNew("card"); err != nil {
		t.Fatal(err)
	}
	now := map[string]string{"ch3/notes/n.md": "How we work on it.\n", "ch3/reqs/r.md": "- F1: It counts the photos.\n", "ch3/gate-prep/p.md": "Handed over.\n",
		"ch3/gate/r.md": "The review.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n"}
	at := map[string]string{"3.1": "ch3/notes/n.md", "3.2": "ch3/reqs/r.md", "3.5": "ch3/gate-prep/p.md", "gate-3": "ch3/gate/r.md"}
	for _, s := range []string{"3.1", "3.2", "3.5", "gate-3"} {
		write(at[s], now[at[s]])
		ends(t, x, "", s, "committed")
	}
	blesses(t, x, "gate-3")
	now["ch3/reqs/r.md"], now["ch3/gate-prep/p.md"] = "- F1: It counts the films.\n", "Handed over again.\n"
	for _, s := range []string{"3.2", "3.5"} {
		write(at[s], now[at[s]])
		ends(t, x, "", s, "committed")
	}
	own, _, err := x.VCS.Trailed("work/5..card", vc.TrailerStep)
	if err != nil {
		t.Fatal(err)
	}
	if err := x.VCS.Checkout("work/5"); err != nil {
		t.Fatal(err)
	}
	var paths []string
	for p, text := range now {
		write(p, text)
		paths = append(paths, p)
	}
	if _, err := x.VCS.Commit("Merge card", outputs.Squashed(own, sio.Trailers{{Key: vc.TrailerIssue, Value: "o/r#8"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-23T21:08:00Z"}}), paths); err != nil {
		t.Fatal(err)
	}
	if r, ok, err := reviewOf(x, gateStep(t, x, "gate-3")); ok || err != nil {
		t.Errorf("the change is measured from the commit that holds it: %q %v", r.Says(), err)
	}
	if _, out, _ := run(x, "", "state"); !strings.Contains(out, "gate-3: review of the whole chapter") {
		t.Errorf("se state: %q", out)
	}
	code, out, errs := run(x, "", "gate-3")
	if code != 0 || strings.Contains(out, "no new review") || !strings.Contains(out, "Review gate-3, round 1. Read only these files: ch3/notes/, ch3/reqs/") {
		t.Errorf("se gate-3: %d %q %q", code, out, errs)
	}
}

// serves: F61.d, F37.e
// Three words in the old report are no review of a changed decision: SE takes no end of a gate whose preparation is not done.
func TestTheEndOfAGateComesAfterItsPreparation(t *testing.T) {
	x, write := threePassed(t)
	write("ch5/dec/d.md", "- D1: One hub for each project.\n- D2: Files stay local (serves F1).\n")
	ends(t, x, "", "5.4", "committed")
	write("ch5/gate/r.md", "The review. Three more words.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")
	refuses(t, x, "", "gate-5", "5.7 is not done, and the report is on what it hands over")
	write("ch5/gate/r.md", "The review.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")
	write("ch5/fit/f.md", "It starts in 2 seconds, on each hub.\n")
	ends(t, x, "", "5.6", "committed")
	write("ch5/gate-prep/p.md", "The chapter is handed over again.\n")
	ends(t, x, "", "5.7", "gate-5: review of the whole chapter, the decision D1 changed")
}

// serves: F61.d
// The report of a whole review names the text that it read. When the chapter changed since, SE says so to the agent and to the person.
func TestAReportOnAnOlderText(t *testing.T) {
	x, write := gates(t, nil, false)
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "handed over")
	ends(t, x, "", "5.2", "committed")
	handed := func() string {
		t.Helper()
		c, err := state.Handed(x, gateStep(t, x, "gate-5"))
		if err != nil || c == "" {
			t.Fatal(c, err)
		}
		return "Read: " + c
	}
	read := handed()
	const older = "The chapter changed after the reviewers read it. Nobody reviewed that."
	for _, changed := range []bool{true, false} {
		if changed {
			write("ch5/a/a.md", "the text of the chapter, and more")
			ends(t, x, "", "5.1", "committed")
			write("ch5/gate-prep/p.md", "handed over again")
			ends(t, x, "", "5.2", "committed")
		} else {
			read = handed()
		}
		write("ch5/gate/r.md", read+"\n\n"+review())
		code, out, errs := run(x, "", "gate-5")
		if code != 0 || strings.Contains(out, older) != changed || strings.Contains(errs, "is on an older text") != changed {
			t.Errorf("changed %v: %d %q %q", changed, code, out, errs)
		}
	}
}
