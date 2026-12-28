package app

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/outputs"
	"se/internal/vc"
)

// twoGates is a process of three chapters, each a step with its gate preparation and its gate.
const twoGates = `package model
uses: {
	"5.1": #Step & {owns: ["ch5/a/"]}
	"5.2": #Step & {inputs: ["5.1"], owns: ["ch5/gate-prep/"]}
	"gate-5": #Step & {kind: "gate", inputs: ["5.2"], owns: ["ch5/gate/"], holds: [{in: "ch5/gate/", verdict: true}]}
	"6.1": #Step & {inputs: ["5.1"], owns: ["ch6/a/"]}
	"6.2": #Step & {inputs: ["6.1"], owns: ["ch6/gate-prep/"]}
	"gate-6": #Step & {kind: "gate", inputs: ["6.2"], owns: ["ch6/gate/"], holds: [{in: "ch6/gate/", verdict: true}]}
	"7.1": #Step & {inputs: ["6.1"], owns: ["ch7/a/"]}
	"7.2": #Step & {inputs: ["7.1"], owns: ["ch7/gate-prep/"]}
	"gate-7": #Step & {kind: "gate", inputs: ["7.2"], owns: ["ch7/gate/"], holds: [{in: "ch7/gate/", verdict: true}]}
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
		write(".flow/flow.html", "the flow tool, whose merge says SE-Blessed-By: person")
		if err := x.VCS.AddRemote("origin", "https://github.com/o/r.git"); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, ".flow/flow.html")
	}
	if _, err := x.VCS.Commit("process", nil, paths); err != nil {
		t.Fatal(err)
	}
	if flow { // a project of the flow works on the branch of a card
		if err := x.VCS.CheckoutNew("work/5"); err != nil {
			t.Fatal(err)
		}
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
		`| CH1 | medium, OP1: who pays \| when? To chapter 6 | settle it before this gate |`, "| OP1 | Is the backlog as you want it? It holds 1: F12 Cold start (no customer asks) | What stays there is out of the work. To bring one back, name it | decision | `it stays` or `into the work` | it stays |  |",
		"\n## Result\n\n**What it is.** The end of chapter 5.\n\n**What changes for you.**\n\n- A second agent read it and found nothing that has to change first.\n\n**What you decide.** Is this right? Your yes passes chapter 5. 1 thing of the backlog stays out; name it to bring it back.\n\n**What stays open.** who pays | when? It goes to chapter 6.\n\nOutcome: chapter 5 is passed.\n",
		"\n### Report\n\n- Verdict: passed, by the reviewer\n",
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
		ends(t, x, "", "gate-5", "A second agent read it and found nothing that has to change first.")
	}
	gate := func(when, want string) {
		t.Helper()
		if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != want {
			t.Fatalf("%s: the gate is %q, %v; want %s", when, st.Gate["gate-5"], err, want)
		}
	}
	handOver("one")
	x.Env["SE_CHAT"] = "c1"
	if code, out, errs := run(x, "y\n", "gate-5"); code != 0 || !strings.Contains(errs, "a yes in this chat is not seen: SE cannot read the record of this chat") ||
		!strings.Contains(out, "To pass chapter 5, open a terminal of your own in the folder of the project, type: se gate-5, and answer y") || strings.Contains(out, "type: yes") {
		t.Errorf("a chat that SE cannot read: %d %q %q", code, out, errs)
	}
	x.Harness.(*harness.Fake).Chats["c1"] = []string{}
	if code, _, errs := run(x, "y\n", "gate-5"); code != 0 || !strings.Contains(errs, "in the chat, or se gate-5 in a terminal of their own") {
		t.Errorf("an agent: %d %q", code, errs)
	}
	gate("an agent answers y", "open")
	delete(x.Env, "SE_CHAT")
	p.Over = []sio.Running{{PID: 3, Name: "script"}, {PID: 2, Name: "sh", Env: map[string]string{"CLAUDE_CODE_SESSION_ID": "s"}}}
	if code, _, errs := run(x, "y\n", "gate-5"); code != 0 || !strings.Contains(errs, "this terminal hangs below sh (PID 2)") || !strings.Contains(errs, "a login by ssh") {
		t.Errorf("an agent in a terminal of script, with no mark on its call: %d %q", code, errs)
	}
	gate("a terminal below a session", "open")
	p.Over = nil
	for _, mark := range []string{"CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_CHILD_SESSION"} { // no hook of SE names the chat
		x.Env[mark] = "1"
		if code, _, errs := run(x, "y\n", "gate-5"); code != 0 || !strings.Contains(errs, "this terminal has the marks of an agent's session") {
			t.Errorf("a terminal with %s: %d %q", mark, code, errs)
		}
		delete(x.Env, mark)
		gate("a terminal with "+mark, "open")
	}
	p.Headless = true
	ends(t, x, "y\n", "gate-5", "this project has no flow tool, so its chapters are no issues. Send them this text in the chat, as the end of your message and word for word:\n\n**What it is.** The end of chapter 5.")
	gate("a pipe", "open")
	p.Headless = false
	write("docs/f12.md", "---\nid: F12\ntitle: Cold start\nstate: backlogged\n---\nIt starts below zero.\n")
	ends(t, x, "n\n", "gate-5", "1 thing of the backlog stays out; name it to bring it back.\n\n**What stays open.** Nothing.\n\nAll the rest is in ch5/gate/.\n- in the backlog: F12 Cold start (no reason given)\n\nBless this gate? [y/N] no bless: gate-5 waits")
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

// overTheGate brings gate-5 of a project to its report that says passed.
func overTheGate(t *testing.T, x sio.IO, write func(p, text string)) {
	t.Helper()
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", review("passed"))
	ends(t, x, "", "gate-5", "committed")
}

// serves: F61.d
// A merge with GitHub's own button leaves no yes and no difference. SE says so and names no hand-in that the flow tool would refuse. After a
// new preparation, for which its own checks are enough, the hand-in has a new name.
func TestAMergeWithNoYesAsksAgain(t *testing.T) {
	x, write := gates(t, nil, true)
	g := x.VCS.(*vcs.Fake)
	far := g.InitBare("https://github.com/o/r.git")
	tip := func(ref string) string {
		t.Helper()
		id, err := g.Tip(ref)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	far.Refs["main"] = tip("main")
	overTheGate(t, x, write)
	ends(t, x, "", "gate-5", ":work/gate-5, then new step .se/issues/gate-5.md")
	byHand := func(branch, next string) {
		t.Helper()
		if err := g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		if _, conflicts, err := g.Merge(branch, "Merge pull request #7", nil); err != nil || len(conflicts) > 0 {
			t.Fatal(conflicts, err)
		}
		far.Refs["main"] = tip("main")
		if err := g.CheckoutNew(next); err != nil {
			t.Fatal(err)
		}
	}
	for n, branch := range []string{"work/5", "work/6"} {
		byHand(branch, fmt.Sprintf("work/%d", 6+n))
		code, out, errs := run(x, "", "gate-5")
		if code != 0 || strings.Contains(out, "hand it in") || !strings.Contains(out, "origin/main has all of it already, with no yes on record") || !strings.Contains(errs, "end it with se 5.2") {
			t.Errorf("after merge %d by hand: %d %q %q", n+1, code, out, errs)
		}
		write("ch5/gate-prep/p.md", fmt.Sprintf("handed over again: merge %d by hand gave no yes", n+1))
		ends(t, x, "", "5.2", "no new review")
		ends(t, x, "", "gate-5", fmt.Sprintf(":work/gate-5.%d, then new step", n+2))
		if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != "open" {
			t.Errorf("the gate is %q, %v", st.Gate["gate-5"], err)
		}
	}
	far.Refs["work/gate-5.3"] = tip("HEAD") // a new clone keeps no list of names: the branch of the open issue says it
	if err := x.Files.Write(namesPath, nil, "process"); err != nil {
		t.Fatal(err)
	}
	ends(t, x, "", "gate-5", ":work/gate-5.3, then")
	blesses(t, x, "gate-5")

	// A squash by hand loses the checkpoints. Each name is used up all the same, and none comes twice.
	squash := func(n int, next string) {
		t.Helper()
		text := map[string][]byte{}
		for _, p := range []string{"ch5/a/a.md", "ch5/gate-prep/p.md", "ch5/gate/r.md", fivesteps.Path, ".flow/flow.html"} {
			text[p], _ = x.Files.Read(p)
		}
		if err := g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		for p, b := range text {
			write(p, string(b))
		}
		if _, err := g.Commit(fmt.Sprintf("Squash (#%d)", n), nil, slices.Sorted(maps.Keys(text))); err != nil {
			t.Fatal(err)
		}
		far.Refs["main"] = tip("main")
		if err := g.CheckoutNew(next); err != nil {
			t.Fatal(err)
		}
	}
	x, write = gates(t, nil, true)
	g = x.VCS.(*vcs.Fake)
	far = g.InitBare("https://github.com/o/r.git")
	far.Refs["main"] = tip("main")
	names := map[string]bool{}
	for n, next := range []string{"work/6", "work/7", "work/8"} {
		text := fmt.Sprintf("version %d", n)
		write("ch5/a/a.md", text)
		ends(t, x, "", "5.1", "committed")
		write("ch5/gate-prep/p.md", text)
		ends(t, x, "", "5.2", "committed")
		write("ch5/gate/r.md", text+" "+review("passed"))
		_, out, _ := run(x, "", "gate-5")
		_, id, _ := strings.Cut(out, ":work/")
		id, _, _ = strings.Cut(id, ",")
		if id == "" || names[id] {
			t.Errorf("hand-in %d has the name %q; before: %v", n, id, names)
		}
		names[id] = true
		ends(t, x, "", "gate-5", ":work/"+id+",") // it waits, and asks for the same name
		write("ch5/gate/r.md", text+", sent back. "+review("passed"))
		ends(t, x, "", "gate-5", ":work/"+id+",")
		squash(n, next)
	}
}

// serves: F61.d
// With the remote out of reach the hand-in stands, and SE says that the name is a guess.
func TestAHandInWithTheRemoteOutOfReach(t *testing.T) {
	x, write := gates(t, nil, true)
	g := x.VCS.(*vcs.Fake)
	g.SetConfig("branch.main.remote", "origin")
	overTheGate(t, x, write)
	if code, out, errs := run(x, "", "gate-5"); code != 0 || !strings.Contains(out, "hand it in") || !strings.Contains(errs, "the remote was not reached") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}

// serves: F61.d, F53.d
// A gate whose review failed comes to the person only when it is asked for as it is, and that passes nothing. Its text says that the
// review failed. With their yes nothing is lost: a point with no place goes to the backlog. After a second failed review SE asks.
func TestAGateAsItIs(t *testing.T) {
	for _, flow := range []bool{false, true} {
		x, write := gates(t, nil, flow)
		if err := x.VCS.(*vcs.Fake).SetIdentity("Kim Lee", "kim@example.com"); err != nil {
			t.Fatal(err)
		}
		gate := func(when, want string) {
			t.Helper()
			if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != want {
				t.Fatalf("flow %v, %s: the gate is %q, %v; want %s", flow, when, st.Gate["gate-5"], err, want)
			}
		}
		refused := func(when string) {
			t.Helper()
			if code, _, errs := run(x, "", "gate-5", "--as-it-is"); code != 2 || !strings.Contains(errs, "whose last committed review says failed") {
				t.Errorf("flow %v, %s: %d %q", flow, when, code, errs)
			}
		}
		refused("before a review")
		for n, second := range []bool{false, true} {
			time := []string{"one", "two"}[n]
			write("ch5/a/a.md", "the text of the chapter "+time)
			ends(t, x, "", "5.1", "committed")
			write("ch5/gate-prep/p.md", "handed over "+time)
			ends(t, x, "", "5.2", "committed")
			write("ch5/gate/r.md", time+" "+review("failed", "it cannot start in the cold", ""))
			if code, _, errs := run(x, "", "gate-5"); code != 0 || strings.Contains(errs, "in a row say failed; remedy: stop and ask the person") != second {
				t.Errorf("flow %v, review %s: %d %q", flow, time, code, errs)
			}
		}
		x.Env["SE_CHAT"] = "c1"
		old, _ := x.Files.Read("ch5/a/a.md") // nobody read the text of today
		write("ch5/a/a.md", "the text of the chapter, repaired")
		if code, _, errs := run(x, "", "gate-5", "--as-it-is"); code != 2 || !strings.Contains(errs, "the chapter changed after the review of gate-5") {
			t.Errorf("flow %v, a chapter that changed: %d %q", flow, code, errs)
		}
		write("ch5/a/a.md", string(old))
		code, out, errs := run(x, "", "gate-5", "--as-it-is")
		text := out
		if flow {
			b, _ := x.Files.Read(".se/issues/gate-5.md")
			text = string(b)
		}
		for _, w := range []string{"**What it is.** The review failed: it cannot start in the cold.", "SE does not know whether you asked for it", "It goes to the backlog"} {
			if code != 0 || !strings.Contains(text, w) {
				t.Errorf("flow %v, as it is: %d %q; no %q in:\n%s", flow, code, errs, w, text)
			}
		}
		gate("as it is", "open")
		delete(x.Env, "SE_CHAT")
		if flow {
			blesses(t, x, "gate-5")
		} else {
			x.Programs = programs.NewFake()
			ends(t, x, "y\n", "gate-5", "is blessed by Kim Lee")
		}
		gate("after the yes", "passed")
		refused("after the yes")
		write("ch6/a/a.md", "the next chapter")
		ends(t, x, "", "6.1", "committed")
		write("ch6/gate-prep/p.md", "handed over")
		ends(t, x, "", "6.2", "committed")
		write("ch6/gate/r.md", review("passed"))
		_, out, _ = run(x, "", "gate-6")
		if b, _ := x.Files.Read(".se/issues/gate-6.md"); !strings.Contains(out+string(b), ": gate-5 OP1 it cannot start in the cold") {
			t.Errorf("flow %v: the point is lost:\n%s%s", flow, out, b)
		}
	}
}

// serves: F61.d
// A step that ends before a step it reads from was ever done says so; it is refused nothing.
func TestAStepBeforeItsInputsSaysSo(t *testing.T) {
	x, write := gates(t, nil, false)
	write("ch6/a/a.md", "the next chapter, too early")
	if code, out, errs := run(x, "", "6.1"); code != 0 || !strings.Contains(out, "committed") || !strings.Contains(errs, "6.1 is done before 5.1, which it reads from; remedy: do 5.1 first") {
		t.Errorf("%d %q %q", code, out, errs)
	}
	overTheGate(t, x, write)
	write("ch6/a/a.md", "the next chapter, behind the open gate")
	if _, _, errs := run(x, "", "6.1"); strings.Contains(errs, "is done before") {
		t.Errorf("behind an open gate: %q", errs)
	}
}

// serves: F61.d, Q9.b, F64.c
// A yes that an agent wrote down passes no gate: not in the merge of its issue, not as a word of the command, not in a pipe. The merge
// has to say that the person gave it.
func TestAYesOfAnAgentPassesNothing(t *testing.T) {
	x, write := gates(t, nil, true)
	overTheGate(t, x, write)
	merge := func(by string) {
		t.Helper()
		ts, err := outputs.Blessed(x.VCS, "gate-5")
		if err != nil {
			t.Fatal(err)
		}
		ts = slices.DeleteFunc(ts, func(tr sio.Trailer) bool { return tr.Key == vc.TrailerBlessedBy })
		if by != "" {
			ts = slices.Insert(ts, 2, sio.Trailer{Key: vc.TrailerBlessedBy, Value: by})
		}
		if _, err := x.VCS.CommitEmpty("Merge work/gate-5", ts); err != nil {
			t.Fatal(err)
		}
	}
	gate := func(when, want, waits string) {
		t.Helper()
		st, err := state.ReadStatus(x)
		if err != nil || st.Gate["gate-5"] != want || !strings.Contains(st.Waits["gate-5"], waits) {
			t.Errorf("%s: the gate is %q, waiting for %q, %v; want %s, %q", when, st.Gate["gate-5"], st.Waits["gate-5"], err, want, waits)
		}
	}
	x.Env["SE_CHAT"] = "c1"
	if code, _, errs := run(x, "y\n", "gate-5", "--yes", "good"); code == 0 {
		t.Errorf("a yes as a word of the command: %d %q", code, errs)
	}
	gate("a yes in a command", "open", "waits for the bless of the person")
	merge("session")
	gate("a merge by the yes of a session", "open", "does not say that the person gave the yes themselves")
	merge("")
	gate("a merge of an older flow tool", "open", "does not say that the person gave the yes themselves")
	merge(vc.ByPerson)
	gate("a merge by their press", "passed", "")
}

// serves: F61.d
// Where no issue can carry the yes, SE says why, gives the text for the chat, and names no hand-in. The person passes the gate in a
// terminal of their own. Where an issue carries it, that terminal passes nothing.
func TestWhereNoIssueCarriesTheYes(t *testing.T) {
	const newTool = "it says SE-Blessed-By"
	for name, c := range map[string]struct{ tool, origin, why string }{
		"no flow tool":       {"", "https://github.com/o/r.git", "no flow tool"},
		"no remote":          {newTool, "", "origin of this project is not on GitHub"},
		"another host":       {newTool, "https://git.corp.example/o/r.git", "origin of this project is not on GitHub"},
		"an old flow tool":   {"it says SE-Blessed", "git@github.com:o/r.git", "too old"},
		"an issue does this": {newTool, "ssh://git@github.com/o/r.git", ""},
	} {
		x, write := gates(t, nil, false)
		x.Identity = x.VCS.(*vcs.Fake)
		if err := x.VCS.(*vcs.Fake).SetIdentity("Kim Lee", "kim@example.com"); err != nil {
			t.Fatal(err)
		}
		if c.tool != "" {
			write(".flow/flow.html", c.tool)
			if _, err := x.VCS.Commit("tool", nil, []string{".flow/flow.html"}); err != nil {
				t.Fatal(err)
			}
		}
		if c.origin != "" {
			if err := x.VCS.AddRemote("origin", c.origin); err != nil {
				t.Fatal(err)
			}
		}
		if err := x.VCS.CheckoutNew("work/5"); err != nil {
			t.Fatal(err)
		}
		overTheGate(t, x, write)
		x.Env["SE_CHAT"] = "c1"
		code, out, errs := run(x, "", "gate-5")
		if hands := strings.Contains(out, "hand it in"); code != 0 || hands != (c.why == "") || !strings.Contains(out, c.why) || hands == strings.Contains(out, "**What you decide.** Is this right? Your yes passes chapter 5.") {
			t.Errorf("%s, an agent: %d %q %q", name, code, out, errs)
		}
		if st, err := state.ReadStatus(x); err != nil || !st.Flow && (st.Next == nil || st.Next.ID != "6.1") {
			t.Errorf("%s: the next chapter does not start: %+v %v", name, st.Next, err)
		}
		delete(x.Env, "SE_CHAT")
		x.Programs = programs.NewFake()
		if code, out, errs = run(x, "y\n", "gate-5"); code != 0 {
			t.Errorf("%s, the terminal of the person: %d %q %q", name, code, out, errs)
		}
		want := "passed"
		if c.why == "" {
			want = "open"
		}
		if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != want {
			t.Errorf("%s: after the y the gate is %q, %v; want %s", name, st.Gate["gate-5"], err, want)
		}
	}
}

// serves: F61.d
// What the reviewer found is repaired in the chapter, and not in the report: SE refuses a new word over a failed review, and over
// fixes that nobody made, until the chapter has a newer preparation. It refuses the end of a gate whose preparation is not done.
func TestANewWordNeedsANewPreparation(t *testing.T) {
	const fixes = "\nFix: name the unit\n"
	for what, c := range map[string]struct{ first, over, then string }{
		"failed":              {review("failed"), review("passed"), review("passed")},
		"with fixes":          {review("passed with fixes") + fixes, review("passed"), review("passed with fixes") + "\nFix: name the unit. Done: a.md:1\n"},
		"with fixes, no work": {review("passed with fixes") + fixes, review("passed with fixes") + "\nFix: name the unit. Done: a.md:1\n", review("passed with fixes") + "\nFix: name the unit. Done: a.md:1\n"},
	} {
		x, write := gates(t, nil, true)
		write("ch5/a/a.md", "the text of the chapter")
		ends(t, x, "", "5.1", "committed")
		write("ch5/gate-prep/p.md", "the chapter is handed over")
		ends(t, x, "", "5.2", "committed")
		write("ch5/gate/r.md", c.first)
		ends(t, x, "", "gate-5", "committed")
		refused := func(when, says string) {
			t.Helper()
			was, _ := x.VCS.Head("HEAD")
			code, out, errs := run(x, "", "gate-5")
			if now, _ := x.VCS.Head("HEAD"); code == 0 || !strings.Contains(errs, says) || now.ID != was.ID {
				t.Errorf("%s, %s: %d %q %q; want a refusal with %q", what, when, code, out, errs, says)
			}
		}
		write("ch5/gate/r.md", "Another word. "+c.over)
		refused("the report alone is new", "the reviewer said "+strings.SplitN(c.first[strings.Index(c.first, "Verdict: ")+9:], ",", 2)[0])
		write("ch5/a/a.md", "the text of the chapter, repaired")
		ends(t, x, "", "5.1", "committed")
		refused("the preparation is of the old text", "5.2 is not done")
		write("ch5/gate-prep/p.md", "the chapter is handed over again")
		ends(t, x, "", "5.2", "committed")
		write("ch5/gate/r.md", "The last word. "+c.then)
		ends(t, x, "", "gate-5", "ready for the person, as an issue")
	}
}

// serves: F61.d, F61.g, F44.d
// The issue says first how much a point matters, and what matters most comes first. SE names each point that goes to an issue,
// for that issue does not know of it. In a project of the flow, se state says what the gate waits for.
func TestThePointsOfAGateReachTheirPlace(t *testing.T) {
	x, write := gates(t, nil, true)
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", strings.Replace(review("passed", "the colour", "chapter 6", "who pays", "#12", "the name", "o/r#7"), "medium", "low", 1))
	ends(t, x, "", "gate-5", "write each point into its issue, which does not know of it: OP2 into #12 (who pays), OP3 into o/r#7 (the name)")
	b, err := x.Files.Read(".se/issues/gate-5.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"| CH1 | medium, OP2: who pays. To #12 |", "| CH2 | medium, OP3: the name. To o/r#7 |", "| CH3 | low, OP1: the colour. To chapter 6 |"} {
		if !strings.Contains(string(b), w) {
			t.Errorf("the text lacks %q:\n%s", w, b)
		}
	}
	if code, out, errs := run(x, "", "state"); code != 0 || !strings.Contains(out, "\ngate-5: waits for the bless of the person") {
		t.Errorf("se state: %d %q %q", code, out, errs)
	}
}

// serves: F53.d, F61.e
// Each gate asks for all that is in the backlog: each item wherever its file is, each point that the review of an earlier gate sent
// there, and each note. What is done stands in one more issue, with the issue or the commit where Git shows one; else the bless of the
// person takes it off the list.
func TestEachGateAsksForTheWholeBacklog(t *testing.T) {
	x, write := gates(t, map[string]string{"n-1": "the pump is loud"}, true)
	item := func(id string) string {
		return "---\nid: " + id + "\ntitle: Title of " + id + "\nstate: backlogged\nreason: later\n---\nText.\n"
	}
	free := func(id string) string { return strings.Replace(item(id), "state: backlogged\n", "", 1) }
	write("requirements/f12.md", item("F12"))
	write("docs/f13.md", item("F13"))
	write("requirements/f14.md", free("F14"))
	if _, err := x.VCS.Commit("items", nil, []string{"requirements/f12.md", "docs/f13.md", "requirements/f14.md"}); err != nil {
		t.Fatal(err)
	}
	through := func(ch, prep string, points ...string) (choices, asks string) {
		t.Helper()
		write("ch"+ch+"/a/a.md", "the text of the chapter "+ch)
		ends(t, x, "", ch+".1", "committed")
		write("ch"+ch+"/gate-prep/p.md", "the chapter is handed over\n"+prep)
		if ch == "5" {
			refuses(t, x, "", "5.2", "n-1: the pump is loud")
			b, _ := x.Files.Read("docs/gates/notes-5.2.md")
			write("docs/gates/notes-5.2.md", strings.Replace(string(b), "disposition:", "disposition: backlogged\nreason: after the release", 1))
		}
		ends(t, x, "", ch+".2", "committed")
		write("ch"+ch+"/gate/r.md", ch+" "+review("passed", points...))
		ends(t, x, "", "gate-"+ch, "as an issue")
		b, err := x.Files.Read(".se/issues/gate-" + ch + ".md")
		if err != nil {
			t.Fatal(err)
		}
		blesses(t, x, "gate-"+ch)
		choices, asks, _ = strings.Cut(string(b), "### Open points")
		return choices, asks
	}
	has := func(gate, text string, want bool, texts ...string) {
		t.Helper()
		for _, w := range texts {
			if strings.Contains(text, w) != want {
				t.Errorf("%s has %q: %v, want %v:\n%s", gate, w, !want, want, text)
			}
		}
	}
	const pays, unit, colour = "gate-5 OP1 who pays", "gate-5 OP2 the unit", "gate-5 OP3 the colour"
	_, five := through("5", "", "who pays", "backlog", "the unit", "backlog", "the colour", "backlog")
	has("gate-5", five, true, "It holds 3: F13 Title of F13 (later); F12 Title of F12 (later); n-1 (a note) (after the release) |")
	has("gate-5", five, false, "F14", "who pays", "loud") // the points of its own review stand under Choices

	write("requirements/f12.md", free("F12"))
	if _, err := x.VCS.Commit("Merge work/12", sio.Trailers{{Key: "SE-Issue", Value: "o/r#12"}, {Key: "SE-Blessed", Value: "kim 2026-12-24T21:08:00Z"}}, []string{"requirements/f12.md"}); err != nil {
		t.Fatal(err)
	}
	fixed, err := x.VCS.CommitEmpty("who pays stands in the contract", nil)
	if err != nil {
		t.Fatal(err)
	}
	x.VCS.(*vcs.Fake).InitBare("https://github.com/o/r.git") // the flow merged it
	if err := errors.Join(x.VCS.Push("origin", fixed+":refs/heads/main"), x.VCS.Fetch("origin", "main")); err != nil {
		t.Fatal(err)
	}
	choices, six := through("6", "- gate-5 OP1: done, "+fixed+"\n- gate-5 OP2: done, see table 2\n- n-1 is open\n- gate-5 OP3: done, #99")
	has("gate-6", choices, true, "F12 Title of F12 is out of the backlog | it stays there | done with o/r#12 |", pays+" is out of the backlog | it stays there | done with the commit "+fixed[:7]+" |")
	const says = " (the preparation says that it is done, and SE sees no proof; your yes takes it out)"
	has("gate-6", six, true, "It holds 4: F13 ", "n-1 (a note) (after the release)", unit+says, colour+says)
	has("gate-6", six, false, "F12 ", pays)

	choices, seven := through("7", "")
	has("gate-7", seven, true, "It holds 2: F13 ", "n-1 (a note) ")
	has("gate-7", choices+seven, false, "F12 ", pays, unit, colour)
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
