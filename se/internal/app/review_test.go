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
// A late change opens the gate again, as it does each step that reads from it. The reviewers get the commit of the last passed gate, and read what
// changed since and what that touches; a first pass reviews everything.
func TestALateChangeIsReviewedFromTheLastPassedGate(t *testing.T) {
	x, write := threePassed(t)
	cs, _, err := x.VCS.Trailed("HEAD", "SE-Blessed")
	if err != nil {
		t.Fatal(err)
	}
	yes := ""
	for _, c := range cs {
		if c.Trailers.Get("SE-Step") == "gate-3" {
			yes = c.ID
		}
	}
	write("ch3/reqs/r.md", "# Requirements\n\n- F1: It counts the films.\n- F2: It opens the exit.\n")
	ends(t, x, "", "3.2", "committed")
	if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-3"] == "passed" {
		t.Errorf("the gate after a change of its chapter: %q %v", st.Gate["gate-3"], err)
	}
	write("ch5/fit/f.md", "It starts in 3 seconds.\n")
	refuses(t, x, "", "5.6", "gate-3 has not passed, and nothing after a gate starts before it")
	write("ch3/gate-prep/p.md", "The chapter is handed over again.\n")
	ends(t, x, "", "3.5", "committed")
	_, out, _ := run(x, "", "gate-3")
	if !strings.Contains(out, "The person passed this gate before, at the commit "+yes+". Review what changed since then, which git diff "+yes+" shows, and what that change touches.") {
		t.Errorf("the task of the reviewers:\n%s", out)
	}
	write("ch3/gate/r.md", "The change is right.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")
	ends(t, x, "", "gate-3", "ready for the person, as an issue")
	blesses(t, x, "gate-3")
	ends(t, x, "", "5.6", "committed")
}

// se step done gives a lost checkpoint back, and no word of the person: a gate stays with them, and nothing behind it ends so.
// serves: F61.d, F64.c
func TestStepDoneIsNoVerdict(t *testing.T) {
	x, write := threePassed(t)
	x.Env["SE_CHAT"] = "c1"
	write("ch3/notes/n.md", "How we all work on it.\n")
	ends(t, x, "", "3.1", "committed")
	for id, says := range map[string]string{"gate-3": "only the person passes gate-3", "5.4": "gate-3 has not passed"} {
		if code, _, errs := run(x, "", "step", "done", id, "--reason", "it holds"); code != 2 || !strings.Contains(errs, says) {
			t.Errorf("step done %s: %d %q", id, code, errs)
		}
	}
}
