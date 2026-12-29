package app

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/state"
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
	write(fivesteps.Path, strings.NewReplacer(`"5.4": #Step & {tags: "chapter-5": true, inputs: ["3.2"]`, `"5.4": #Step & {tags: "chapter-5": true, inputs: ["gate-3", "3.2"]`,
		`"6.3": #Step & {tags: "chapter-6": true, inputs: ["5.4"]`, `"6.3": #Step & {tags: "chapter-6": true, inputs: ["gate-5", "5.4"]`).Replace(threeGates)) // each chapter reads from the gate before it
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

// serves: F37.e, F61.f
// A gate that passed stays passed. After a late change SE gives the task of the small review: what changed in the chapter since the commit of the
// bless, and what that touches. Its answer is a note on the issue of the gate, and nothing comes back to the person.
func TestALateChangeGetsASmallReview(t *testing.T) {
	x, write := threePassed(t)
	const small, changedLater = "its chapter changed after the reviewers looked", "gate-3 has passed and stays so, and its chapter changed after the reviewers looked (ch3/reqs/r.md): se gate-3 gives the task for the small review"
	if _, out, _ := run(x, "", "state"); strings.Contains(out, "reviewers looked") {
		t.Errorf("se state with no change:\n%s", out)
	}
	if _, out, _ := run(x, "", "gate-3"); strings.Contains(out, small) {
		t.Errorf("with no change:\n%s", out)
	}
	was, err := state.ReadStatus(x)
	looked := was.Looked["gate-3"] // the commit of the preparation, not that of the bless
	if err != nil || looked == "" || looked == was.Blessed["gate-3"].Commit {
		t.Fatal(looked, err)
	}
	write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the films.\n- F2: It opens the exit.\n")
	ends(t, x, "", "3.2", changedLater)
	if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-3"] != "passed" || !st.Is("3.5", "green") {
		t.Errorf("the gate after a change of its chapter: %q %v", st.Gate["gate-3"], err)
	}
	_, out, _ := run(x, "", "gate-3")
	for _, w := range []string{small, "leave the answer as a note on the issue of gate-3", "The reviewers looked at the commit " + looked + ". Review what changed since then in ch3/reqs/r.md, which git diff " + looked + " shows, and what that change touches.", "Write into ch3/gate/late.md what changed and what you found"} {
		if !strings.Contains(out, w) {
			t.Errorf("the small review lacks %q:\n%s", w, out)
		}
	}
	write("ch5/fit/f.md", "It starts in 3 seconds.\n")
	ends(t, x, "", "5.6", "committed")
	// A change committed by hand says the same, at se step done and in se state.
	write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the slides.\n- F2: It opens the exit.\n")
	if _, err := x.VCS.Commit("by hand", nil, []string{"ch3/reqs/r.md"}); err != nil {
		t.Fatal(err)
	}
	for _, words := range [][]string{{"step", "done", "3.2", "--reason", "it holds"}, {"state"}} {
		if code, out, errs := run(x, "", words...); code != 0 || !strings.Contains(out, changedLater) {
			t.Errorf("se %v: %d %q %q", words, code, out, errs)
		}
	}
	// The small review ends the gate once more, and SE compares from there. The gate stays passed all the time.
	write("ch3/gate/late.md", "The photos are slides now. Nothing else rests on it.\n")
	ends(t, x, "", "gate-3", "committed")
	st, err := state.ReadStatus(x)
	if _, out, _ := run(x, "", "state"); err != nil || strings.Contains(out, "gate-3 has passed and stays so") || st.Gate["gate-3"] != "passed" || !st.Is("gate-3", "green") {
		t.Errorf("after the small review: the gate is %q, %v\n%s", st.Gate["gate-3"], err, out)
	}
	write("ch3/notes/n.md", "How we all work on it.\n")
	ends(t, x, "", "3.1", "changed after the reviewers looked (ch3/notes/n.md)") // the next change, and not the one before it
}

// se step done gives a lost checkpoint back, and no word of the person: a gate stays with them, and nothing behind it ends so.
// serves: F61.d, F64.c
func TestStepDoneIsNoVerdict(t *testing.T) {
	x, write := gates(t, nil, true)
	write(fivesteps.Path, strings.Replace(twoGates, `"6.1": #Step & {inputs: ["5.1"]`, `"6.1": #Step & {inputs: ["gate-5"]`, 1))
	overTheGate(t, x, write)
	x.Env["SE_CHAT"] = "c1"
	write("ch6/a/a.md", "the next chapter")
	for id, says := range map[string]string{"gate-5": "only the person passes gate-5", "6.1": "gate-5 has not passed"} {
		if code, _, errs := run(x, "", "step", "done", id, "--reason", "it holds"); code != 2 || !strings.Contains(errs, says) {
			t.Errorf("step done %s: %d %q", id, code, errs)
		}
	}
}
