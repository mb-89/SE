package app

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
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

// F61.d: a late change takes the bless of the person away. The fresh reviewer gets the whole chapter again, and the person blesses it again.
func TestALateChangeIsReviewedAsAWhole(t *testing.T) {
	x, write := threePassed(t)
	write("ch3/notes/n.md", "How we all work on it.\n")
	ends(t, x, "", "3.1", "committed")
	write("ch3/gate-prep/p.md", "The chapter is handed over again.\n")
	ends(t, x, "", "3.5", "committed")
	if _, out, _ := run(x, "", "gate-3"); !strings.Contains(out, "Review gate-3. Read only these files of the chapter: ch3/notes/, ch3/reqs/") {
		t.Errorf("the brief of the whole chapter:\n%s", out)
	}
	write("ch3/gate/r.md", "The second review.\n\n## Open points\n\nnone\n\nVerdict: passed, by the second reviewer\n")
	ends(t, x, "", "gate-3", "gate-3: ready for the person, as an issue")
	if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-3"] == "passed" {
		t.Errorf("the gate is %q before the bless, %v", st.Gate["gate-3"], err)
	}
	blesses(t, x, "gate-3")
}

// se step done gives a lost checkpoint back, and no word of the person: a gate stays with them, and a chapter that
// changed is reviewed again.
// serves: F61.d, F64.c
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
	if err != nil || st.Gate["gate-5"] == "passed" {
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
	if text, err := x.Files.Read(vc.AskPath("gate-3.2")); err != nil || !strings.Contains(string(text), "name the unit. Done: n.md names it") {
		t.Errorf("the issue does not show the fix: %v\n%s", err, text)
	}
}
