package app

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/outputs"
	"se/internal/vc"
)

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

// gates gives a project of twoGates with the open notes, with the flow tool or not, and the writer of its files.
func gates(t *testing.T, open map[string]string, flow bool) (x sio.IO, write func(p, text string)) {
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
	paths := []string{fivesteps.Path}
	if flow {
		write(".flow/flow.html", "the flow tool")
		paths = append(paths, ".flow/flow.html")
	}
	if _, err := x.VCS.Commit("process", nil, paths); err != nil {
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

// blesses merges the branch of the gate as the flow tool does, once the person blessed its issue.
func blesses(t *testing.T, x sio.IO, gate string) {
	t.Helper()
	ts, err := outputs.Blessed(x.VCS, gate)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := x.VCS.CommitEmpty("Merge work/"+gate, ts); err != nil {
		t.Fatal(err)
	}
	if st, err := state.ReadStatus(x); err != nil || st.Gate[gate] != "passed" {
		t.Fatalf("%s is %q after its bless, %v", gate, st.Gate[gate], err)
	}
}

// serves: F61.d, F53.d
// The text of the issue has all that the person decides on: what the reviewer says, a choice for each open point with its place,
// and a question for each backlogged item. The flow tool takes it (se-flow, template step).
func TestTheIssueOfAGate(t *testing.T) {
	x, write := gates(t, nil, true)
	write("docs/f12.md", "---\nid: F12\ntitle: Cold start\nstate: backlogged\nreason: no customer asks\n---\nIt starts below zero.\n")
	if _, err := x.VCS.Commit("items", nil, []string{"docs/f12.md"}); err != nil {
		t.Fatal(err)
	}
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", review("passed", "who pays | when?", "chapter 6"))
	for _, in := range []string{"", "y\n"} { // no answer in the terminal passes a gate
		ends(t, x, in, "gate-5", ":work/gate-5, then new step .se/issues/gate-5.md with the flow tool")
	}
	b, err := x.Files.Read(".se/issues/gate-5.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"---\ntemplate: step\nid: gate-5\nstep: gate-5\nestimate_min: 15\n---\n# gate-5 ", "| the reviewer says passed; the report is in ch5/gate/ |",
		`| CH1 | point OP1 of the report goes to chapter 6: who pays \| when? | settle it before this gate |`, "| OP1 | F12 Cold start is in the backlog (docs/f12.md) | no customer asks | decision | `it stays` or `into the work` | it stays |  |",
		"Bottom line: the reviewer says passed. A small fix can wait: bless with the line \"forward to #12: the fix\""} {
		if !strings.Contains(string(b), w) {
			t.Errorf("the text lacks %q:\n%s", w, b)
		}
	}
	if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != "open" || len(st.Open) > 0 {
		t.Errorf("the gate is %q, open steps %v, %v; want it to wait, and the text to be no change", st.Gate["gate-5"], st.Open, err)
	}
	blesses(t, x, "gate-5")
	write("ch5/a/a.md", "another text")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over again")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", "Once more. "+review("passed"))
	ends(t, x, "", "gate-5", ":work/gate-5.2, then new step .se/issues/gate-5.2.md with the flow tool")
	if b, err := x.Files.Read(".se/issues/gate-5.2.md"); err != nil || !strings.HasPrefix(string(b), "---\ntemplate: step\nid: gate-5.2\nstep: gate-5\nestimate_min: 15\n---\n# gate-5.2 ") {
		t.Errorf("%v, the text of the second issue:\n%s", err, b)
	}
	if err := x.VCS.(*vcs.Fake).AddRemote("upstream", "/far"); err != nil {
		t.Fatal(err)
	}
	ends(t, x, "", "gate-5", "hand it in: git push upstream main:work/gate-5.2, ") // the remote as this clone names it
}

// serves: F61.d, Q9.b
// Without the flow tool there is no issue: the person answers y in a terminal of their own, and the commit says who and when. An
// agent, a person inside a session, a pipe, a no and a Git with no name pass nothing. A later change opens the gate again.
func TestAGateWithoutIssues(t *testing.T) {
	x, write := gates(t, nil, false)
	p, g := programs.NewFake(), x.VCS.(*vcs.Fake)
	x.Programs = p
	if err := g.SetIdentity("Kim Lee", "kim@example.com"); err != nil {
		t.Fatal(err)
	}
	handOver := func(n string) {
		t.Helper()
		write("ch5/a/a.md", "the text of the chapter "+n)
		ends(t, x, "", "5.1", "committed")
		write("ch5/gate-prep/p.md", "the chapter is handed over "+n)
		ends(t, x, "", "5.2", "committed")
		write("ch5/gate/r.md", n+" "+review("passed"))
		ends(t, x, "", "gate-5", "the reviewer says passed; the report is in ch5/gate/")
	}
	gate := func(when, want string) {
		t.Helper()
		if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != want {
			t.Fatalf("%s: the gate is %q, %v; want %s", when, st.Gate["gate-5"], err, want)
		}
	}
	handOver("one")
	x.Env["SE_CHAT"] = "c1"
	if code, _, errs := run(x, "y\n", "gate-5"); code != 0 || !strings.Contains(errs, "types se gate-5 in a terminal of their own") {
		t.Errorf("an agent: %d %q", code, errs)
	}
	gate("an agent answers y", "open")
	delete(x.Env, "SE_CHAT")
	p.Headless = true
	ends(t, x, "y\n", "gate-5", "the reviewer says passed")
	gate("a pipe", "open")
	p.Headless = false
	ends(t, x, "n\n", "gate-5", "the report is in ch5/gate/\nBless this gate? [y/N] no bless: gate-5 waits")
	gate("a no", "open")
	g.NoIdentity()
	if code, _, errs := run(x, "y\n", "gate-5"); code != 2 || !strings.Contains(errs, "Git has no name of you") {
		t.Errorf("no name: %d %q", code, errs)
	}
	gate("no name", "open")
	if err := g.SetIdentity("Kim Lee", "kim@example.com"); err != nil {
		t.Fatal(err)
	}
	ends(t, x, "y\n", "gate-5", "gate-5 is blessed by Kim Lee")
	gate("a yes", "passed")
	if st, _ := state.ReadStatus(x); st.Blessed["gate-5"].By != "Kim Lee" || x.Clock.Now().Sub(st.Blessed["gate-5"].At).Abs() > time.Minute {
		t.Errorf("%+v; want who and when", st.Blessed["gate-5"])
	}
	handOver("two")
	gate("a second report", "open")
	ends(t, x, "y\n", "gate-5", "gate-5 is blessed by Kim Lee")
	gate("a second yes", "passed")
}

// serves: F53.d
// In a terminal SE asks for each item in the backlog whether it stays. It shows each answer before the last question, keeps
// them with the bless, and records none while an item has no answer: another word and an empty line are none.
func TestEachBackloggedItemGetsAnAnswer(t *testing.T) {
	x, write := gates(t, nil, false)
	x.Programs = programs.NewFake()
	g := x.VCS.(*vcs.Fake)
	if err := g.SetIdentity("Kim Lee", "kim@example.com"); err != nil {
		t.Fatal(err)
	}
	const (
		f12 = "---\nid: F12\ntitle: Cold start\nstate: backlogged\nreason: no customer asks\n---\nIt starts below zero.\n"
		f13 = "---\nid: F13\ntitle: Hot start\nstate: backlogged\n---\nIt starts in the sun.\n"
	)
	write("docs/f12.md", f12)
	write("docs/f13.md", f13)
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", review("passed"))
	ends(t, x, "", "gate-5", "committed") // the report; the next runs have only the questions
	const (
		one  = "the report is in ch5/gate/\nF12 Cold start, reason: no customer asks. Keep it backlogged, or work on it? [k/w] "
		two  = "F13 Hot start, no reason given. Keep it backlogged, or work on it? [k/w] "
		last = "F12 Cold start: keep it backlogged\nF13 Hot start: work on it\nBless this gate? [y/N] "
	)
	for _, c := range []struct{ in, out string }{
		{"", one + two + "no bless: gate-5 waits, and F12, F13 have no answer"},
		{"\nw\ny\n", one + two + "no bless: gate-5 waits, and F12 has no answer"},
		{"k\ny\ny\n", one + two + "no bless: gate-5 waits, and F13 has no answer"},
		{"k\nw\nn\n", one + two + last + "no bless: gate-5 waits"},
	} {
		ends(t, x, c.in, "gate-5", c.out)
		if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != "open" {
			t.Errorf("after %q the gate is %q, %v; want open", c.in, st.Gate["gate-5"], err)
		}
	}
	ends(t, x, "k\nW\ny\n", "gate-5", "\nto work on F13, take the lines state: backlogged and reason: out of docs/f13.md; SE does not change it")
	cs, _, err := g.Trailed("HEAD", vc.TrailerBlessed)
	if err != nil || len(cs) != 1 {
		t.Fatalf("the blesses are %v, %v; want one", cs, err)
	}
	var kept []string
	for _, l := range vc.Marks(cs)[0].Trailers { // as the state of the gate reads the bless
		if l.Key == vc.TrailerBacklog {
			kept = append(kept, l.Value)
		}
	}
	if !slices.Equal(kept, []string{"F12 keep", "F13 work"}) {
		t.Errorf("the bless keeps the answers %q", kept)
	}
	if b, err := x.Files.Read("docs/f13.md"); err != nil || string(b) != f13 {
		t.Errorf("SE changed the item: %q, %v", b, err)
	}
	if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != "passed" {
		t.Errorf("the gate is %q, %v; want passed", st.Gate["gate-5"], err)
	}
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

// aGateWithDecisions is a process whose first chapter is done with the person, and whose step 5.1 is a real choice of theirs.
const aGateWithDecisions = `package model
uses: {
	"1.1": #Step & {name: "Vision", tags: "chapter-1": true, owns: ["ch1/a/"]}
	"1.2": #Step & {name: "Gate preparation", tags: {"chapter-1": true, "gate-prep": true}, inputs: ["1.1"], owns: ["ch1/gate-prep/"]}
	"gate-1": #Step & {kind: "gate", tags: "chapter-1": true, inputs: ["1.2"], owns: ["ch1/gate/"], holds: [{in: "ch1/gate/", verdict: true}]}
	"5.1": #Step & {name: "Pugh matrix", tags: {"chapter-5": true, asks: true}, inputs: ["1.1"], owns: ["ch5/a/"]}
}
`

// serves: F61.d, F8.d
// The issue of a gate lists each thing that the person decided in the chapter, with their words, and only the bless of that issue
// passes the gate: a yes that an agent wrote down does not. After the chapter of the setting, a step with a real choice is an
// issue of its own.
func TestTheGateListsEachDecision(t *testing.T) {
	x, write := gates(t, nil, true)
	write(fivesteps.Path, aGateWithDecisions)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	x.Env["SE_CHAT"] = "c1"
	yes := func(step, what, words, out string) {
		t.Helper()
		if code, got, errs := run(x, "", step, "--decided", what, "--yes", words); code != 0 || !strings.Contains(got, out) {
			t.Fatalf("se %s: %d %q %q; want %q", step, code, got, errs, out)
		}
	}
	if code, out, _ := run(x, "", "1.1"); code != 0 || !strings.Contains(out, `this step is done with the person`) || !strings.Contains(out, `se 1.1 --decided "<what>" --yes "<their words>"`) {
		t.Errorf("before its output: %d %q", code, out)
	}
	write("ch1/a/a.md", "a rig that tests brakes")
	refuses(t, x, "", "1.1", "step 1.1 waits for the yes of the person")
	yes("1.1", "the vision", "good, take it", "committed")
	write("ch1/gate-prep/p.md", "the chapter is handed over")
	yes("1.2", "the chapter is ready", "yes, let them read it", "committed")
	write("ch1/gate/r.md", review("passed"))
	ends(t, x, "", "gate-1", ":work/gate-1, then new step .se/issues/gate-1.md with the flow tool")
	b, err := x.Files.Read(".se/issues/gate-1.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{`| CH1 | 1.1 Vision: the vision | another answer: send back, and name it | "good, take it" (session:`, `| CH2 | 1.2 Gate preparation: the chapter is ready |`} {
		if !strings.Contains(string(b), w) {
			t.Errorf("the text lacks %q:\n%s", w, b)
		}
	}
	if st, _ := state.ReadStatus(x); st.Gate["gate-1"] != "open" {
		t.Errorf("the gate is %q with a yes that an agent wrote down", st.Gate["gate-1"])
	}
	blesses(t, x, "gate-1")
	write("ch5/a/a.md", "the matrix says that the local store wins")
	ends(t, x, "", "5.1", "add a row to its table Choices")
	if b, err := x.Files.Read(".se/issues/5.1.md"); err != nil || !strings.HasPrefix(string(b), "---\ntemplate: step\nid: \"5.1\"\nstep: \"5.1\"\n") || !strings.Contains(string(b), "the output is in ch5/a/") {
		t.Errorf("%v, the text of the step:\n%s", err, b)
	}
}

// se step done gives a yes back that a squash took, and no yes to another text: where the output changed after what the person
// decided, the step waits for their yes again. One commit that holds both, as a squash makes it, is enough.
// serves: F8.c, F64.c
func TestStepDoneNeedsTheYesToThisText(t *testing.T) {
	x, write := gates(t, nil, true)
	write(fivesteps.Path, aGateWithDecisions)
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	x.Env["SE_CHAT"] = "c1"
	write("ch1/a/a.md", "a rig that tests brakes")
	if code, _, errs := run(x, "", "1.1", "--decided", "the vision", "--yes", "good, take it"); code != 0 {
		t.Fatal(errs)
	}
	done := func() (int, string) {
		code, _, errs := run(x, "", "step", "done", "1.1", "--reason", "a squash took it")
		return code, errs
	}
	if code, errs := done(); code != 0 {
		t.Errorf("the text that the person saw: %d %q", code, errs)
	}
	write("ch1/a/a.md", "a rig that tests engines")
	if _, err := x.VCS.Commit("another text", nil, []string{"ch1/a/a.md"}); err != nil {
		t.Fatal(err)
	}
	if code, errs := done(); code != 2 || !strings.Contains(errs, "waits for the yes of the person") {
		t.Errorf("another text: %d %q", code, errs)
	}
}
