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
	write("ch"+chapter+"/gate/r.md", "The review.\n\n## Open points\n\nnone\n\nVerdict: passed, by the reviewer\n")
	ends(t, x, "", "gate-"+chapter, "ready for the person, as an issue")
	blesses(t, x, "gate-"+chapter)
}

// F37.e: what the change touches decides the size of the review, and no line of the steps with decisions, budgets and
// contracts is too small for one.
func TestSizeOfAReview(t *testing.T) {
	for _, c := range []struct{ name, gate, path, text, want string }{
		{"a new layout", "gate-3", "ch3/reqs/r.md", "# Requirements\r\n\r\n\r\n- F1: It counts\r\n  the photos.\r\n- F2: It opens the   exit.\r\n", "checks only, the text of the chapter is the one of the last review"},
		{"a text with no item", "gate-3", "ch3/notes/n.md", "How we all work on it.\n", "checks only, no requirement, interface, budget or decision was touched"},
		{"a requirement", "gate-3", "ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the films.\n- F2: It opens the exit.\n", "review of the change only, F1 changed since the last review"},
		{"a new requirement", "gate-3", "ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the photos.\n- F2: It opens the exit.\n- F3: It prints.\n", "review of the change only, F3 changed since the last review"},
		{"a requirement that goes", "gate-3", "ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the photos.\n", "review of the change only, F2 changed since the last review"},
		{"a story in its place", "gate-3", "ch3/notes/s.md", "---\nid: S1\nkind: story\n---\n\nA day at the desk.\n", "checks only, no requirement, interface, budget or decision was touched"},
		{"a file of no known form", "gate-3", "ch3/notes/x.yaml", "a: 1\n", "review of the change only, ch3/notes/x.yaml changed since the last review"},
		{"a decision of the gate", "gate-5", "ch5/dec/d.md", "- D1: One hub for each.\n- D2: Files stay local (serves F1).\n", "review of the whole chapter, the decision D1 changed"},
		{"a budget", "gate-5", "ch5/fit/f.md", "It starts in 3 seconds.\n", "review of the change only, ch5/fit/f.md changed since the last review"},
		{"a contract", "gate-6", "ch6/contracts/c.md", "It takes a folder and gives a number.\n", "review of the change only, ch6/contracts/c.md changed since the last review"},
		{"a contract in two paragraphs", "gate-6", "ch6/contracts/c.md", "It takes a file\n\nand gives a number.\n", "review of the change only, ch6/contracts/c.md changed since the last review"},
		{"a new empty file", "gate-6", "ch6/contracts/e.yaml", "", "review of the change only, ch6/contracts/e.yaml changed since the last review"},
		{"a sentence beside the items", "gate-3", "ch3/reqs/r.md", "# Requirements\n\nNone of them holds at night.\n\n- F1: It counts the photos.\n- F2: It opens the exit.\n- F3: It prints.\n", "review of the change only, F3, ch3/reqs/r.md changed since the last review"},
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
	if code, _, errs := run(x, "", "3.5"); code == 0 || !strings.Contains(errs, "gate-3 needs only SE's checks, and they find: ") {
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
// blessed there. The reviewer gets the change alone, and its report needs a part on it. When it says passed the older yes stands.
func TestLateChangeIsReviewedAtEachGate(t *testing.T) {
	x, write := threePassed(t)
	write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the films.\n- F2: It opens the exit.\n")
	ends(t, x, "", "3.2", "committed")
	write("ch3/gate-prep/p.md", "The chapter is handed over again.\n")
	ends(t, x, "", "3.5", "gate-3: review of the change only, F1 changed since the last review")
	_, out, _ := run(x, "", "gate-3")
	for _, w := range []string{"Review the change of gate-3 since the last review", "Read only these files: ch3/reqs/r.md, ch3/gate/.", "F1 was:\n> It counts the photos.", "F1 is now:\n> It counts the films."} {
		if !strings.Contains(out, w) {
			t.Errorf("the brief lacks %q:\n%s", w, out)
		}
	}
	for _, w := range []string{"F2", "ch3/notes/"} {
		if strings.Contains(out[strings.Index(out, "Review the change"):], w) {
			t.Errorf("the brief holds %q, which did not change:\n%s", w, out)
		}
	}
	write("ch3/gate/r.md", "The review.\n\n## Open points\n\nnone\n\nVerdict: passed, by the second reviewer\n")
	refuses(t, x, "", "gate-3", `has no part "Change since `, "F1 changed since the last review")
	model, _ := state.Model(x.Files, x.VCS)
	i := 0
	for model[i].ID != "gate-3" {
		i++
	}
	r, _, _ := reviewOf(x, model[i])
	write("ch3/gate/r.md", "The review.\n\n## "+r.Part()+"\n\nNo finding on films.\n\n## Open points\n\nnone\n\nVerdict: passed, by the second reviewer\n")
	ends(t, x, "", "gate-3", "gate-3: the yes of the person stands: a second agent read the change alone and says passed")
	// the change goes on into chapter 5, whose gate is measured from its own review
	write("ch5/dec/d.md", "- D1: One hub for all.\n- D2: Films stay local (serves F1).\n")
	ends(t, x, "", "5.4", "committed")
	write("ch5/fit/f.md", "It starts in 2 seconds, with films too.\n")
	ends(t, x, "", "5.6", "committed")
	write("ch5/gate-prep/p.md", "The chapter is handed over again.\n")
	ends(t, x, "", "5.7", "gate-5: review of the whole chapter, the decision D2 changed")
	if _, out, _ = run(x, "", "gate-5"); !strings.Contains(out, "Review gate-5. Read only these files of the chapter: ch5/dec/, ch5/fit/") {
		t.Errorf("the brief of the whole chapter:\n%s", out)
	}
	write("ch5/gate/r.md", "The review, again.\n\n## Open points\n\nnone\n\nVerdict: passed, by the third reviewer\n")
	ends(t, x, "", "gate-5", "gate-5: ready for the person, as an issue") // a decision changed: they say yes again, and see what went on without them
	if b, err := x.Files.Read(issuePath("gate-5.2")); err != nil || !strings.Contains(string(b), "After your yes to gate-3: F1 changed since the last review; by the second reviewer") {
		t.Errorf("the issue of the next gate: %v\n%s", err, b)
	}
}

// serves: F61.f, F37.e, F61.d
// The yes of the person stands after a small review that says passed, and after one whose fixes are logged, also twice in a row. It does not
// stand after "failed", without the part on the change, or when a fix changed a decision of the gate. A gate with no yes still needs one.
func TestASmallReviewLetsTheBlessStand(t *testing.T) {
	const reqs = "# Requirements\n\n- F1: It counts the %s.\n- F2: It opens the exit.\n"
	change := func(t *testing.T, x sio.IO, write func(p, text string), gate, step, path, text string) (report func(word, rest string) string) {
		t.Helper()
		write(path, text)
		ends(t, x, "", step, "committed")
		prep := map[string]string{"gate-3": "3.5", "gate-5": "5.7"}[gate]
		write("ch"+gate[5:]+"/gate-prep/p.md", "Handed over: "+text)
		ends(t, x, "", prep, "committed")
		r, ok, err := reviewOf(x, gateStep(t, x, gate))
		if err != nil || !ok || r.Size != state.SizeDelta {
			t.Fatalf("%q asks for %q, %v %v", text, r.Says(), ok, err)
		}
		return func(word, rest string) string {
			return "The review of " + text + "\n\n## " + r.Part() + "\n\nNo finding on this change.\n\n## Open points\n\nnone\n\nVerdict: " + word + ", by the second reviewer\n" + rest
		}
	}
	is := func(t *testing.T, x sio.IO, when, gate, want string) {
		t.Helper()
		if st, err := state.ReadStatus(x); err != nil || st.Gate[gate] != want {
			t.Errorf("%s: %s is %q, waits for %q, %v; want %s", when, gate, st.Gate[gate], st.Waits[gate], err, want)
		}
	}
	x, write := threePassed(t)
	for _, what := range []string{"films", "slides"} {
		report := change(t, x, write, "gate-3", "3.2", "ch3/reqs/r.md", fmt.Sprintf(reqs, what))
		is(t, x, what+", before the review", "gate-3", "open")
		write("ch3/gate/r.md", report("passed", ""))
		ends(t, x, "", "gate-3", "the yes of the person stands")
		is(t, x, what, "gate-3", "passed")
		if st, _ := state.ReadStatus(x); st.Blessed["gate-3"].By != "kim" {
			t.Errorf("whose yes: %+v", st.Blessed["gate-3"])
		}
		write("ch3/gate/r.md", report("passed", "One more word on the list.\n")) // the report is touched up, and nothing else
		ends(t, x, "", "gate-3", "the yes of the person stands")
		is(t, x, what+", with a word more in the report", "gate-3", "passed")
	}
	report := change(t, x, write, "gate-3", "3.2", "ch3/reqs/r.md", fmt.Sprintf(reqs, "prints"))
	write("ch3/gate/r.md", report("passed with fixes", "Fix: name the unit of F1"))
	ends(t, x, "", "gate-3", "committed")
	is(t, x, "the fixes are not made", "gate-3", "not ready")
	write("ch3/reqs/r.md", fmt.Sprintf(reqs, "prints in dozens"))
	ends(t, x, "", "3.2", "committed")
	write("ch3/gate-prep/p.md", "Handed over after the fix.\n")
	ends(t, x, "", "3.5", "committed")
	write("ch3/gate/r.md", report("passed with fixes", "Fix: name the unit of F1. Done: r.md:3"))
	ends(t, x, "", "gate-3", "the yes of the person stands")
	is(t, x, "the fixes are logged", "gate-3", "passed")

	report = change(t, x, write, "gate-3", "3.2", "ch3/reqs/r.md", fmt.Sprintf(reqs, "ghosts"))
	write("ch3/gate/r.md", report("failed", ""))
	ends(t, x, "", "gate-3", "committed")
	if st, _ := state.ReadStatus(x); st.Gate["gate-3"] == "passed" {
		t.Error("a small review that failed lets the yes stand")
	}
	write("ch3/reqs/r.md", fmt.Sprintf(reqs, "photos"))
	ends(t, x, "", "3.2", "committed")
	write("ch3/gate-prep/p.md", "Handed over, repaired.\n")
	ends(t, x, "", "3.5", "committed")
	write("ch3/gate/r.md", report("passed", "")) // a new reviewer read the whole chapter, and kept the old part
	ends(t, x, "", "gate-3", "ready for the person")

	x, write = threePassed(t) // the author changes something else along with the fix, refuses a fix, or changes the chapter under the report
	for name, c := range map[string]struct{ word, fix, log, reqs string }{
		"something else beside the fix": {"passed with fixes", "Fix: name the unit of F1", ". Done: r.md:3", "# Requirements\n\n- F1: It counts the %s in dozens.\n- F2: It opens no exit.\n"},
		"a fix that is refused":         {"passed with fixes", "Fix: name the unit of F1", ". Not done: no time", "# Requirements\n\n- F1: It counts the %s, all.\n- F2: It opens the exit.\n"},
		"a report on an older text":     {"passed", "", "", "# Requirements\n\n- F1: It counts the %s.\n- F2: It opens no exit.\n"},
	} {
		x, write := threePassed(t)
		report := change(t, x, write, "gate-3", "3.2", "ch3/reqs/r.md", fmt.Sprintf(reqs, "films"))
		write("ch3/gate/r.md", report(c.word, c.fix))
		if c.fix != "" {
			ends(t, x, "", "gate-3", "committed")
		}
		write("ch3/reqs/r.md", fmt.Sprintf(c.reqs, "films"))
		ends(t, x, "", "3.2", "committed")
		write("ch3/gate-prep/p.md", "Handed over: "+name)
		ends(t, x, "", "3.5", "committed")
		write("ch3/gate/r.md", report(c.word, c.fix+c.log)+"\n")
		if code, out, errs := run(x, "", "gate-3"); strings.Contains(out, "the yes of the person stands") || c.fix == "" && (code != 2 || !strings.Contains(errs, "has no part")) || c.fix != "" && !strings.Contains(out, "ready for the person") {
			t.Errorf("%s: %d %q %q", name, code, out, errs)
		}
	}
	// a merge brought another report: the gate gives the task for the whole chapter, and refuses nothing in a circle
	x, write = threePassed(t)
	write("ch3/gate/r.md", "The review of another card.\n\n## Open points\n\nnone\n\nVerdict: passed, by somebody\n")
	if _, err := x.VCS.Commit("Merge of another card", nil, []string{"ch3/gate/r.md"}); err != nil {
		t.Fatal(err)
	}
	write("ch3/gate-prep/p.md", "Handed over after the merge.\n")
	ends(t, x, "", "3.5", "committed")
	ends(t, x, "", "gate-3", "Review gate-3. Read only these files of the chapter: ")
	ends(t, x, "", "gate-3", `Begin it with the line "Read: `)

	x, write = threePassed(t)
	report = change(t, x, write, "gate-5", "5.6", "ch5/fit/f.md", "It starts in 3 seconds.\n")
	write("ch5/gate/r.md", report("passed with fixes", "Fix: use one hub"))
	ends(t, x, "", "gate-5", "committed")
	write("ch5/dec/d.md", "- D1: One hub for each machine.\n- D2: Files stay local (serves F1).\n")
	ends(t, x, "", "5.4", "committed")
	write("ch5/fit/f.md", "It starts in 3 seconds, with one hub.\n")
	ends(t, x, "", "5.6", "committed")
	write("ch5/gate-prep/p.md", "Handed over after the fix.\n")
	ends(t, x, "", "5.7", "committed")
	write("ch5/gate/r.md", report("passed with fixes", "Fix: use one hub. Done: d.md:1"))
	ends(t, x, "", "gate-5", "ready for the person")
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
	ends(t, x, "", "3.5", "gate-3: review of the change only, F1, ch3/reqs/r.md changed since the last review")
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
		"ch3/gate/r.md": "The review.\n\n## Open points\n\nnone\n\nVerdict: passed, by the reviewer\n"}
	at := map[string]string{"3.1": "ch3/notes/n.md", "3.2": "ch3/reqs/r.md", "3.5": "ch3/gate-prep/p.md", "gate-3": "ch3/gate/r.md"}
	for _, s := range []string{"3.1", "3.2", "3.5", "gate-3"} {
		write(at[s], now[at[s]])
		ends(t, x, "", s, "committed")
	}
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
	if code != 0 || strings.Contains(out, "no new review") || !strings.Contains(out, "Review gate-3. Read only these files of the chapter: ch3/notes/, ch3/reqs/") {
		t.Errorf("se gate-3: %d %q %q", code, out, errs)
	}
}

// serves: F61.d, F37.e
// Three words in the old report are no review of a changed decision: SE takes no end of a gate whose preparation is not done.
func TestTheEndOfAGateComesAfterItsPreparation(t *testing.T) {
	x, write := threePassed(t)
	write("ch5/dec/d.md", "- D1: One hub for each project.\n- D2: Files stay local (serves F1).\n")
	ends(t, x, "", "5.4", "committed")
	write("ch5/gate/r.md", "The review. Three more words.\n\n## Open points\n\nnone\n\nVerdict: passed, by the reviewer\n")
	refuses(t, x, "", "gate-5", "5.7 is not done, and the report is on what it hands over")
	write("ch5/gate/r.md", "The review.\n\n## Open points\n\nnone\n\nVerdict: passed, by the reviewer\n")
	write("ch5/fit/f.md", "It starts in 2 seconds, on each hub.\n")
	ends(t, x, "", "5.6", "committed")
	write("ch5/gate-prep/p.md", "The chapter is handed over again.\n")
	ends(t, x, "", "5.7", "gate-5: review of the whole chapter, the decision D1 changed")
}

// serves: F61.d, F37.e
// After "failed" the whole chapter is read, and its new report needs no part on a change. A small review that says "failed" needs that part.
func TestTheWordOfTheLastReviewCounts(t *testing.T) {
	const end = "\n\n## Open points\n\nnone\n\nVerdict: %s, by the reviewer\n"
	x, write := threePassed(t)
	change := func(what, says string) {
		t.Helper()
		write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts "+what+".\n- F2: It opens the exit.\n")
		ends(t, x, "", "3.2", "committed")
		write("ch3/gate-prep/p.md", "Handed over with "+what+".\n")
		ends(t, x, "", "3.5", says)
	}
	change("the films", "gate-3: review of the change only")
	write("ch3/gate/r.md", "Films overturn it."+fmt.Sprintf(end, "failed"))
	refuses(t, x, "", "gate-3", `has no part "Change since `)
	r, _, _ := reviewOf(x, gateStep(t, x, "gate-3"))
	write("ch3/gate/r.md", "The review.\n\n## "+r.Part()+"\n\nFilms overturn the whole of it."+fmt.Sprintf(end, "failed"))
	ends(t, x, "", "gate-3", "committed")
	change("the photos and the films", "committed")
	if _, out, _ := run(x, "", "gate-3"); !strings.Contains(out, "Review gate-3. Read only these files of the chapter: ") {
		t.Errorf("the brief after a failed review:\n%s", out)
	}
	write("ch3/gate/r.md", "All of it holds now."+fmt.Sprintf(end, "passed"))
	ends(t, x, "", "gate-3", "ready for the person, as an issue")
}

// serves: F61.d
// After "passed with fixes", se <gate> asks the author for the log and starts no second reviewer, whatever the repair changed: plain text
// or a requirement. The issue shows each fix to the person. Only a later change is reviewed.
func TestFixesAreLoggedAndNotReviewedAgain(t *testing.T) {
	const review = "The review.\n\n## Open points\n\nnone\n\nVerdict: passed with fixes, by the reviewer\nFix: name the unit"
	for what, c := range map[string]struct{ step, path, text string }{
		"plain text":    {"3.1", "ch3/notes/n.md", "How we all work on it, with units.\n"},
		"a requirement": {"3.2", "ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the photos in dozens.\n- F2: It opens the exit.\n"},
	} {
		x, write := gates(t, nil, true)
		write(fivesteps.Path, threeGates)
		write("ch3/notes/n.md", "How we work on it.\n")
		ends(t, x, "", "3.1", "committed")
		write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the photos.\n- F2: It opens the exit.\n")
		ends(t, x, "", "3.2", "committed")
		write("ch3/gate-prep/p.md", "Handed over.\n")
		ends(t, x, "", "3.5", "committed")
		write("ch3/gate/r.md", review+"\n")
		ends(t, x, "", "gate-3", "committed")
		write(c.path, c.text)
		ends(t, x, "", c.step, "committed")
		write("ch3/gate-prep/p.md", "Handed over after the fix.\n")
		if code, out, errs := run(x, "", "3.5"); code != 0 || strings.Contains(out, "review of") {
			t.Errorf("%s: se 3.5 asks for a second review: %d %q %q", what, code, out, errs)
		}
		if code, out, errs := run(x, "", "gate-3"); code != 0 || !strings.Contains(out, "not logged: name the unit") || strings.Contains(out, "reviewer with a fresh context") {
			t.Errorf("%s: se gate-3 after the repair: %d %q %q", what, code, out, errs)
		}
		write("ch3/gate/r.md", review+". Done: n.md names it\n")
		ends(t, x, "", "gate-3", "ready for the person, as an issue")
		if text, err := x.Files.Read(issuePath("gate-3")); err != nil || !strings.Contains(string(text), "name the unit. Done: n.md names it") {
			t.Errorf("%s: the issue does not show the fix: %v\n%s", what, err, text)
		}
		write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the films.\n- F2: It opens the exit.\n")
		ends(t, x, "", "3.2", "committed")
		write("ch3/gate-prep/p.md", "Handed over once more.\n")
		ends(t, x, "", "3.5", "gate-3: review of the change only, F1 changed since the last review")
	}
}

// serves: F61.d
// SE cannot tell a repair from another change, so the issue names each item that changed after the review and that no fix names.
func TestTheIssueNamesWhatNoFixNames(t *testing.T) {
	const review = "The review.\n\n## Open points\n\nnone\n\nVerdict: passed with fixes, by the reviewer\nFix: F1 has no unit%s\nFix: the note names nobody%s\n"
	x, write := gates(t, nil, true)
	write(fivesteps.Path, threeGates)
	write("ch3/notes/n.md", "How we work on it.\n")
	ends(t, x, "", "3.1", "committed")
	write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the photos.\n- F2: It opens the exit.\n")
	ends(t, x, "", "3.2", "committed")
	write("ch3/gate-prep/p.md", "Handed over.\n")
	ends(t, x, "", "3.5", "committed")
	write("ch3/gate/r.md", fmt.Sprintf(review, "", ""))
	ends(t, x, "", "gate-3", "committed")
	write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the photos in dozens.\n- F2: It opens no exit.\n")
	ends(t, x, "", "3.2", "committed")
	write("ch3/gate-prep/p.md", "Handed over after the fixes.\n")
	ends(t, x, "", "3.5", "committed")
	write("ch3/gate/r.md", fmt.Sprintf(review, ". Done: r.md:3", "")) // logged in two goes: both count from the review
	ends(t, x, "", "gate-3", "committed")
	write("ch3/gate/r.md", fmt.Sprintf(review, ". Done: r.md:3", ". Not done: everybody works on it"))
	ends(t, x, "", "gate-3", "ready for the person, as an issue")
	b, err := x.Files.Read(issuePath("gate-3"))
	if text := string(b); err != nil || !strings.Contains(text, "| CH1 | F2 changed after the review, and no fix names it |") || strings.Contains(text, "F1 changed after") || strings.Contains(text, "ch3/notes") {
		t.Errorf("the issue: %v\n%s", err, text)
	}
	for place, named := range map[string]bool{"the units in ch3/reqs/r.md": true, "the units in ch3/reqs/": true, "the units in ch3/reqs, all": true, "all of ch3/": false} {
		write("ch3/gate/r.md", strings.ReplaceAll(fmt.Sprintf(review, ". Done: r.md:3", ". Not done: everybody works on it"), "F1 has no unit", place))
		model, _ := state.Model(x.Files, x.VCS)
		more, err := state.NotInFixes(x, model, gateStep(t, x, "gate-3"))
		if err != nil || (len(more) == 0) != named {
			t.Errorf("a fix of %s: %v, %v", place, more, err)
		}
	}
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
	const older = "The chapter changed after the second agent read it. Nobody reviewed that."
	for _, changed := range []bool{true, false} {
		if changed {
			write("ch5/a/a.md", "the text of the chapter, and more")
			ends(t, x, "", "5.1", "committed")
			write("ch5/gate-prep/p.md", "handed over again")
			ends(t, x, "", "5.2", "committed")
		} else {
			read = handed()
		}
		write("ch5/gate/r.md", read+"\n\n"+review("passed"))
		code, out, errs := run(x, "", "gate-5")
		if code != 0 || strings.Contains(out, older) != changed || strings.Contains(errs, "is on an older text") != changed {
			t.Errorf("changed %v: %d %q %q", changed, code, out, errs)
		}
	}
}
