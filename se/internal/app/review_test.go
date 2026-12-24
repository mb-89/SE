package app

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/state"
	"se/internal/state/session"
	"se/internal/testkit/fivesteps"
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
	x, write := threePassed(t) // one project for all cases: each takes its change back
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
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
		{"another chapter", "gate-6", "ch5/fit/f.md", "It starts in 3 seconds.\n", "checks only, the text of the chapter is the one of the last review"},
	} {
		was, no := x.Files.Read(c.path)
		write(c.path, c.text)
		for _, g := range model {
			if g.ID != c.gate {
				continue
			}
			r, ok, err := reviewOf(x, g)
			if err != nil || !ok || r.Says() != c.want {
				t.Errorf("%s: %q %v %v; want %q", c.name, r.Says(), ok, err, c.want)
			}
		}
		if no != nil {
			x.Files.(*files.Fake).Delete(c.path)
		} else {
			write(c.path, string(was))
		}
	}
	x, write = gates(t, nil, true) // a gate that was never reviewed has no smaller review
	write("ch5/a/a.md", "the text of the chapter")
	model, _ = state.Model(x.Files, x.VCS)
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
	write("se.yaml", "project: {}\ncomponents: {se: {config: {process: {process.with-person: 0}}}}\n")
	write("ch3/notes/n.md", "How we all work on it.\n")
	ends(t, x, "", "3.1", "committed")
	write("ch3/gate-prep/p.md", "The chapter is handed over again.\n")
	write("se.yaml", "project: {}\ncomponents: {se: {config: {process: {process.with-person: 0}}}}\nrule.chk-030.level: error\n")
	write("ch3/notes/n.md", "How we all work on [it](gone.md).\n")
	ends(t, x, "", "3.1", "committed")
	if code, _, errs := run(x, "", "3.5"); code == 0 || !strings.Contains(errs, "gate-3 needs only SE's checks, and they find: ") {
		t.Errorf("with an error: %d %q", code, errs)
	}
	if st, _ := session.ReadStatus(x); st.Gate["gate-3"] == "passed" && len(st.Changed["3.5"]) == 0 {
		t.Errorf("the gate passed with an error")
	}
	write("ch3/notes/n.md", "How we all work on it.\n")
	ends(t, x, "", "3.1", "committed")
	ends(t, x, "", "3.5", "gate-3: no new review, no requirement, interface, budget or decision was touched")
	st, err := session.ReadStatus(x)
	if b := st.Blessed["gate-3"]; err != nil || st.Gate["gate-3"] != "passed" || b.By != "kim" {
		t.Errorf("the gate after the checks: %q %+v %v", st.Gate["gate-3"], b, err)
	}
}

// F61.f, F37.e: a late change of a requirement is reviewed at each gate that it reaches, each against the text that the person
// blessed there. The reviewer gets the change alone, its report needs a part on it, and the person blesses it again.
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
	ends(t, x, "", "gate-3", "gate-3: ready for the person, as an issue")
	blesses(t, x, "gate-3")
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
	st, err := session.ReadStatus(x)
	if err != nil || st.Gate["gate-5"] == "passed" || strings.Contains(out, "no new review") {
		t.Errorf("the gate is %q after se gate-5: %d %q %q %v", st.Gate["gate-5"], code, out, errs, err)
	}
}

// serves: F61.d
// After "passed with fixes", se <gate> asks the author for the log and starts no second reviewer. The issue shows each fix to the person.
func TestFixesAreLoggedAndNotReviewedAgain(t *testing.T) {
	x, write := threePassed(t)
	const review = "The review.\n\n## Open points\n\nnone\n\nVerdict: passed with fixes, by the reviewer\nFix: name the unit"
	write("ch3/notes/n.md", "How we all work on it.\n")
	ends(t, x, "", "3.1", "committed")
	write("ch3/gate-prep/p.md", "Handed over again.\n")
	ends(t, x, "", "3.5", "committed")
	write("ch3/gate/r.md", review+"\n")
	ends(t, x, "", "gate-3", "committed")
	write("ch3/gate-prep/p.md", "Handed over after the fix.\n")
	ends(t, x, "", "3.5", "committed")
	if code, out, errs := run(x, "", "gate-3"); code != 0 || !strings.Contains(out, "not logged: name the unit") || strings.Contains(out, "reviewer with a fresh context") {
		t.Errorf("se gate-3 after the repair: %d %q %q", code, out, errs)
	}
	write("ch3/gate/r.md", review+". Done: n.md names it\n")
	ends(t, x, "", "gate-3", "ready for the person, as an issue")
	if text, err := x.Files.Read(".se/issues/gate-3.2.md"); err != nil || !strings.Contains(string(text), "name the unit. Done: n.md names it") {
		t.Errorf("the issue does not show the fix: %v\n%s", err, text)
	}
}
