package app

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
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
		write(".flow/flow.html", "the flow tool")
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
	write("ch5/gate/r.md", review("who pays | when?", "chapter 6"))
	for _, in := range []string{"", "y\n"} { // no answer in the terminal passes a gate
		ends(t, x, in, "gate-5", "as an issue; its text is in .se/issues/gate-5.md")
	}
	b, err := x.Files.Read(".se/issues/gate-5.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"---\ntemplate: step\nid: gate-5\nstep: gate-5\nafter: [\"5.1\", \"5.2\"]\nestimate_min: 15\n---\n# gate-5 ", "| the report of the reviewers is in ch5/gate/; it lists no fix and leaves 1 point open |",
		`| CH1 | impact M, difficulty L, OP1: who pays \| when? To chapter 6 | settle it before this gate | settle it there |`, "| OP1 | Keep it backlogged, or work on it: F12 Cold start | no customer asks | decision | `keep it backlogged` or `work on it` | keep it backlogged |  |",
		"\n## Result\n\n**What it is.** The end of chapter 5.\n\n**What changes for you.**\n\n- Fresh reviewers list nothing to repair.\n\n**What you decide.** Is this right? Your yes passes chapter 5. It fails when it very likely misses its goals, or is too incomplete to judge: then send it back, and it is done again. Nothing after it starts before it has passed.\n\n**What stays open.** who pays | when? It goes to chapter 6.\n\n**In the backlog.** Keep each backlogged, or work on it?\n\n- F12 Cold start: no customer asks.\n\nOutcome: chapter 5 is passed.\n",
		"Bottom line: Bless says: passed. Send back, with your reason: failed, and the issue is worked again. A small fix can wait: bless with the line \"forward to #12: the fix\""} {
		if !strings.Contains(string(b), w) {
			t.Errorf("the text lacks %q:\n%s", w, b)
		}
	}
	if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != "open" || len(st.Open) > 0 {
		t.Errorf("the gate is %q, open steps %v, %v; want it to wait, and the text to be no change", st.Gate["gate-5"], st.Open, err)
	}
	blesses(t, x, "gate-5")
	ends(t, x, "", "gate-5", "up to date")
}

// serves: F61.d
// The listed fixes come after the bless: SE says that they are one ordinary issue, which the next chapter waits for too.
func TestTheListedFixesAreAnIssue(t *testing.T) {
	for _, flow := range []bool{true, false} {
		x, write := gates(t, nil, flow)
		x.Programs = programs.NewFake()
		if err := x.VCS.(*vcs.Fake).SetIdentity("Kim Lee", "kim@example.com"); err != nil {
			t.Fatal(err)
		}
		write("ch5/a/a.md", "the text of the chapter")
		ends(t, x, "", "5.1", "committed")
		write("ch5/gate-prep/p.md", "handed over")
		ends(t, x, "", "5.2", "committed")
		write("ch5/gate/r.md", fixing("name the unit of the light, ch5/a/a.md"))
		if !flow {
			write(fivesteps.Path, strings.Replace(twoGates, `"6.1": #Step & {inputs: ["5.1"]`, `"6.1": #Step & {inputs: ["gate-5"]`, 1))
			ends(t, x, "yes\n", "gate-5", "make the listed fixes before the next chapter, with no review of their own: name the unit of the light, ch5/a/a.md")
			for _, id := range []string{"gate-5", "6.1"} { // no issue holds them, so the gate and the next chapter name them
				ends(t, x, "", id, "the listed fixes of gate-5 come before the next chapter, with no review of their own: name the unit of the light, ch5/a/a.md")
			}
			write("ch6/a/a.md", "written already")
			ends(t, x, "", "6.1", "the listed fixes of gate-5 come before the next chapter")
			continue
		}
		ends(t, x, "", "gate-5", `after their bless the listed fixes are one ordinary issue, with no review and no bless of its own; it blocks the next chapter too: name the unit`)
		b, err := x.Files.Read(".se/issues/gate-5.md")
		for _, w := range []string{"list one fix: name the unit of the light, a.md in a.", "Your yes passes chapter 5, once the listed fixes are made, with no second review.",
			"Outcome: chapter 5 is passed, once the listed fixes are made.", "- Fix: name the unit of the light, ch5/a/a.md", "Bless says: passed, once the listed fixes are made."} {
			if err != nil || !strings.Contains(string(b), w) {
				t.Errorf("no %q, %v:\n%s", w, err, b)
			}
		}
	}
}

// serves: F61.d
// The flow tool links an issue only when it is made, and only to issues that are open then. So no issue of the next chapter is made before the
// gate has passed, and SE then names them in their order: the listed fixes first, and the next chapter waits for the gate and for them.
func TestTheNextChapterWaitsForTheFixes(t *testing.T) {
	x, write := gates(t, nil, true)
	write(fivesteps.Path, strings.Replace(twoGates, `"6.1": #Step & {inputs: ["5.1"]`, `"6.0": #Step & {inputs: ["gate-5"], owns: ["ch6/kickoff/"]}
	"6.1": #Step & {inputs: ["6.0", "5.1"]`, 1))
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	ends(t, x, "", "5.1", "in its line after:\n- 5.1, after nothing\n- 5.2, after [\"5.1\"]\n- gate-5, after [\"5.1\", \"5.2\"]") // the first chapter
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "handed over")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", fixing("name the unit of the light, ch5/a/a.md"))
	ends(t, x, "", "gate-5", "take over the rows that the issue has under Versions, and add one\n") // the flow tool refuses a second report without them
	ends(t, x, "", "gate-5", "make no issue of the next chapter before it has passed: se gate-5 then names them in their order")
	blesses(t, x, "gate-5")
	ends(t, x, "", "gate-5", `make these issues now where they are missing, in this order, each with this in its line after:
- fixes of gate-5, with its text in .se/issues/fixes-gate-5.md, after nothing
- 6.0, after ["fixes of gate-5"]
- 6.1, after ["6.0"]
- 6.2, after ["6.0", "6.1"]
- gate-6, after ["6.0", "6.1", "6.2"]`)
	// Only the issue of the fixes goes in with no bless, and is worked with no person.
	for p, want := range map[string]bool{".se/issues/fixes-gate-5.md": true, ".se/issues/gate-5.md": false} {
		b, err := x.Files.Read(p)
		if err != nil || strings.Contains(string(b), "\nwith_person: false\nbless: no\n") != want || strings.Contains(string(b), "\nbless:") != want || strings.Contains(string(b), "\nwith_person:") != want || !strings.Contains(string(b), "name the unit of the light") {
			t.Errorf("%s: %v, want bless: no %v:\n%s", p, err, want, b)
		}
	}
	write("ch6/kickoff/k.md", "the goals")
	ends(t, x, "", "6.0", "committed")
	write("ch6/a/a.md", "the text of the next chapter")
	ends(t, x, "", "6.1", "committed")
	write("ch6/gate-prep/p.md", "handed over")
	ends(t, x, "", "6.2", "committed")
	write("ch6/gate/r.md", review())
	ends(t, x, "", "gate-6", "ready for the person")
	blesses(t, x, "gate-6")
	// A late change, in a project with the flow tool and a process of its own: the task of the small review comes first, then the list.
	write("ch6/a/a.md", "the text of the next chapter, and more")
	ends(t, x, "", "6.1", "gate-6 has passed and stays so, and its chapter changed after the reviewers looked (ch6/a/a.md): se gate-6 gives the task for the small review")
	_, out, _ := run(x, "", "gate-6")
	last := 0
	for _, w := range []string{"its chapter changed after the reviewers looked", "in ch6/a/a.md, which git diff ", "Write into ch6/gate/late.md what changed and what you found", "make these issues now"} {
		if i := strings.Index(out, w); i < last {
			t.Errorf("se gate-6 lacks %q, or has it in the wrong place:\n%s", w, out)
		} else {
			last = i
		}
	}
	ends(t, x, "", "gate-6", "in its line after:\n- 7.1, after nothing\n- 7.2, after [\"7.1\"]\n- gate-7, after [\"7.1\", \"7.2\"]") // no fix, so no issue of one
}

// serves: F61.d, Q20
// A step where the person decides ends without issues only by their yes in a terminal of their own. With issues the issue of the step waits.
func TestAStepWhereThePersonDecides(t *testing.T) {
	for _, flow := range []bool{false, true} {
		x, write := gates(t, nil, flow)
		x.Programs = programs.NewFake()
		write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, `"5.1": #Step & {holds: [{in: "ch5/a/", person: ["Which light is it?"]}], `, 1))
		write("ch5/a/a.md", "the text of the chapter")
		if flow {
			ends(t, x, "", "5.1", "committed")
			continue
		}
		ends(t, x, "no\n", "5.1", "- Which light is it?\n\nyes ends the step, and anything else leaves it open: 5.1 waits; tell the agent what you want instead")
		ends(t, x, "", "5.1", "5.1 waits")
		x.Env["SE_CHAT"] = "c1"
		refuses(t, x, "yes\n", "5.1", "nothing committed: the person decides here: Which light is it?")
		delete(x.Env, "SE_CHAT")
		ends(t, x, "yes\n", "5.1", "committed")
		// Where the question hangs on a line of the output, a line that says none asks nobody.
		x, write = gates(t, nil, flow)
		x.Programs = programs.NewFake()
		write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, `"5.1": #Step & {holds: [{in: "ch5/a/", lines: [{name: "Changed line", says: "it", none: true}], person: ["Is it the right line?"], person_if: "Changed line"}], `, 1))
		write("ch5/a/a.md", "the text\n\nChanged line: the second one\n")
		ends(t, x, "", "5.1", "- Is it the right line?\n\nyes ends the step, and anything else leaves it open: 5.1 waits")
		write("ch5/a/a.md", "the text\n\nChanged line: none\n")
		ends(t, x, "", "5.1", "committed")
	}
}

// serves: F61.d, Q20
// The person is asked last, for an output that SE takes: else they would say yes, SE would refuse the step, and their word would be lost. That holds
// at the first end of a step too, and for its tests. Their yes is for what they read: an output that changes while they answer waits for a new one.
func TestThePersonIsAskedLast(t *testing.T) {
	x, write := gates(t, nil, false)
	p := programs.NewFake()
	x.Programs = p
	write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, `"5.1": #Step & {holds: [{in: "ch5/a/", sections: [{name: "Lights", says: "each light with its price"}], person: ["Which light is it?"]}, {in: "ch5/a/", tests: "pass", command: "ch5/a/"}], `, 1))
	try := func(want string, asked bool, meanwhile func()) {
		t.Helper()
		var out, errs strings.Builder
		person := &atTheirs{Reader: strings.NewReader("yes\n"), meanwhile: meanwhile}
		code := Run([]string{"5.1"}, person, &out, &errs, x)
		if said := out.String() + errs.String(); !strings.Contains(said, want) || person.asked != asked || (code == 0) != (want == "committed") {
			t.Errorf("%d %q, asked: %v; want %q, asked: %v", code, said, person.asked, want, asked)
		}
	}
	const whole = "## Lights\n\nThe red light costs 3, the blue one 4.\n\nTest command: run-tests\n"
	write("ch5/a/a.md", "The red light and the blue one.\n")
	try(`has no heading "Lights"`, false, nil)
	write("ch5/a/a.md", whole)
	p.Teach("sh -c run-tests", sio.Result{Exit: 1, Stdout: "1 failed"})
	try("the tests fail", false, nil)
	p.Teach("sh -c run-tests", sio.Result{Stdout: "1 passed"})
	try("changed while you answered", true, func() { write("ch5/a/a.md", whole+"\nThe green light costs 9.\n") })
	try("committed", true, nil)
}

// skipping is a hold on 5.1 with a question for the person, and a rule that lets the output go.
const skipping = `"5.1": #Step & {holds: [{in: "ch5/a/", sections: [{name: "The lights", says: "each light with its price"}], person: ["Which light is it?"], skip: ["one row has more than one option"]}], `

// aSkip leaves the output of 5.1 out by that rule.
const aSkip = "Skipped: one row has more than one option. Here: the light has only one lamp.\n"

// serves: F61.d, Q20
// SE asks nothing at a skipped step only while the gate of its chapter waits, which then names the skip to the person, and only where no end of the
// step went before: else an agent could take back what the person said yes to, with nobody asked.
func TestASkipTakesNoYesBack(t *testing.T) {
	agent := func(x sio.IO, on bool) {
		delete(x.Env, "SE_CHAT")
		if on {
			x.Env["SE_CHAT"] = "c1"
		}
	}
	start := func() (sio.IO, func(p, text string)) {
		x, write := gates(t, nil, false)
		x.Programs = programs.NewFake()
		if err := x.VCS.(*vcs.Fake).SetIdentity("Kim Lee", "kim@example.com"); err != nil {
			t.Fatal(err)
		}
		write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, skipping, 1))
		return x, write
	}
	const asks = "the person decides here: Which light is it?"
	x, write := start() // they said yes, and the gate still waits
	write("ch5/a/a.md", "## The lights\n\nThe red light costs 3, the blue one 4.\n")
	ends(t, x, "yes\n", "5.1", "committed")
	agent(x, true)
	write("ch5/a/a.md", aSkip)
	refuses(t, x, "", "5.1", asks)
	if _, err := x.VCS.Commit("by hand", nil, []string{"ch5/a/a.md"}); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(x, "", "step", "done", "5.1", "--reason", "it holds"); code != 2 || !strings.Contains(errs, asks) {
		t.Errorf("a mark on the skip: %d %q", code, errs)
	}
	x, write = start() // the gate has passed: it names nothing any more
	agent(x, true)
	write("ch5/a/a.md", aSkip)
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "The chapter is handed over.\n")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", review())
	agent(x, false)
	ends(t, x, "yes\n", "gate-5", "gate-5: passed, by Kim Lee")
	agent(x, true)
	write("ch5/a/a.md", strings.Replace(aSkip, "only one lamp", "no lamp at all", 1))
	refuses(t, x, "", "5.1", asks)
}

// serves: F61.d, Q20
// The same holds for a line that says "none" where the person is asked by what it says. An end that asked them nothing is no yes, so a repair after it
// asks nothing either, neither there nor at a skip.
func TestANoneTakesNoYesBack(t *testing.T) {
	const asks = "the person decides here: Is it the right line?"
	const none, other = "the text\n\nChanged line: none\n", "the text\n\nChanged line: the second one\n"
	start := func(hold string) (sio.IO, func(p, text string)) {
		x, write := gates(t, nil, false)
		x.Programs = programs.NewFake()
		if err := x.VCS.(*vcs.Fake).SetIdentity("Kim Lee", "kim@example.com"); err != nil {
			t.Fatal(err)
		}
		write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, hold, 1))
		return x, write
	}
	const line = `"5.1": #Step & {holds: [{in: "ch5/a/", lines: [{name: "Changed line", says: "it", none: true}], person: ["Is it the right line?"], person_if: "Changed line"}], `
	x, write := start(line) // nobody was ever asked, and the gate waits
	x.Env["SE_CHAT"] = "c1"
	write("ch5/a/a.md", none)
	ends(t, x, "", "5.1", "committed")
	write("ch5/a/a.md", "Better: "+none)
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "The chapter is handed over.\n")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", review())
	delete(x.Env, "SE_CHAT")
	ends(t, x, "yes\n", "gate-5", "gate-5: passed, by Kim Lee")
	x.Env["SE_CHAT"] = "c1" // the gate has passed
	write("ch5/a/a.md", "Later: "+none)
	refuses(t, x, "", "5.1", asks)

	x, write = start(line) // they said yes to another line, and an end after it does not hide that
	write("ch5/a/a.md", other)
	ends(t, x, "yes\n", "5.1", "committed")
	x.Env["SE_CHAT"] = "c1"
	write("ch5/a/a.md", none)
	refuses(t, x, "", "5.1", asks)
	delete(x.Env, "SE_CHAT")
	ends(t, x, "yes\n", "5.1", "committed")
	x.Env["SE_CHAT"] = "c1"
	write("ch5/a/a.md", "Again: "+none)
	refuses(t, x, "", "5.1", asks)

	x, write = start(skipping) // a skip that nobody was asked about gets a better reason
	x.Env["SE_CHAT"] = "c1"
	write("ch5/a/a.md", aSkip)
	ends(t, x, "", "5.1", "committed")
	write("ch5/a/a.md", strings.Replace(aSkip, "only one lamp", "one lamp alone", 1))
	ends(t, x, "", "5.1", "committed")
}

// serves: F61.d, Q20
// A squash holds the ends of several steps, and only its last text. A yes that it can hide asks again; a skip alone in it does not.
func TestAYesInASquashIsSeen(t *testing.T) {
	const full = "## The lights\n\nThe red light costs 3, the blue one 4.\n"
	for name, c := range map[string]struct {
		texts []string // of 5.1, one after the other, each with its end
		asks  bool
	}{"the text they said yes to": {[]string{full}, true}, "a skip after it": {[]string{full, aSkip}, true}, "a skip alone": {[]string{aSkip}, false}} {
		t.Run(name, func(t *testing.T) {
			x, write := gates(t, nil, false)
			x.Programs = programs.NewFake()
			write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, skipping, 1))
			if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
				t.Fatal(err)
			}
			into, err := x.VCS.Branch()
			if err == nil {
				err = x.VCS.CheckoutNew("work/1")
			}
			if err != nil {
				t.Fatal(err)
			}
			ts := sio.Trailers{{Key: vc.TrailerStep, Value: "6.1"}, {Key: vc.TrailerVersion, Value: "1"}, {Key: vc.TrailerInputs, Value: "x"}, {Key: vc.TrailerOutput, Value: "x"}} // of another step, first
			for _, text := range c.texts {
				write("ch5/a/a.md", text)
				ends(t, x, "yes\n", "5.1", "committed")
				end, err := x.VCS.Head("HEAD")
				if err != nil {
					t.Fatal(err)
				}
				ts = append(ts, end.Trailers...)
			}
			if err := x.VCS.Checkout(into); err != nil {
				t.Fatal(err)
			}
			write("ch5/a/a.md", c.texts[len(c.texts)-1])
			if _, err := x.VCS.Commit("the branch in one", ts, []string{"ch5/a/a.md"}); err != nil {
				t.Fatal(err)
			}
			x.Env["SE_CHAT"] = "c1"
			write("ch5/a/a.md", strings.Replace(aSkip, "only one lamp", "one lamp alone", 1))
			if c.asks {
				refuses(t, x, "", "5.1", "the person decides here: Which light is it?")
			} else {
				ends(t, x, "", "5.1", "committed")
			}
		})
	}
}

// serves: F61.d, Q20
// GitHub lists the messages of a branch one below the other in its squash, and Git reads only the last block as trailers. The ends above it, and the
// text that they left, still say whether the person was asked. Where nobody ever asked them, nobody does now.
func TestAYesWhoseEndASquashLostIsSeen(t *testing.T) {
	const line = `"5.1": #Step & {holds: [{in: "ch5/a/", lines: [{name: "Changed line", says: "it", none: true}], person: ["Is it the right line?"], person_if: "Changed line"}], `
	const none, other = "the text\n\nChanged line: none\n", "the text\n\nChanged line: the second one\n"
	const full = "## The lights\n\nThe red light costs 3, the blue one 4.\n"
	const theLine, theLight = "the person decides here: Is it the right line?", "the person decides here: Which light is it?"
	better := strings.Replace(aSkip, "only one lamp", "one lamp alone", 1)
	for name, c := range map[string]struct {
		hold  string
		texts []string // of 5.1 on the branch, each with its end
		now   string
		asks  string
		plain bool // the message of the squash has nothing of the ends
	}{
		"none after a yes":               {line, []string{other}, none, theLine, false},
		"a skip after a yes":             {skipping, []string{full}, aSkip, theLight, false},
		"none after a yes, no word":      {line, []string{other}, none, theLine, true},
		"a skip after a yes, no word":    {skipping, []string{full}, aSkip, theLight, true},
		"the branch had the none":        {line, []string{other, none}, "Better: " + none, theLine, false},
		"the branch had the skip":        {skipping, []string{full, aSkip}, better, theLight, false},
		"none before and now":            {line, []string{none}, "Better: " + none, "", false},
		"a skip before and now":          {skipping, []string{aSkip}, better, "", false},
		"a skip before and now, no word": {skipping, []string{aSkip}, better, "", true},
	} {
		for _, byHand := range []bool{false, true} { // plain Git commits the text of now before SE sees it
			t.Run(fmt.Sprintf("%s, by hand %v", name, byHand), func(t *testing.T) {
				x, write := gates(t, nil, false)
				x.Programs = programs.NewFake()
				write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, c.hold, 1))
				_, err := x.VCS.Commit("process", nil, []string{fivesteps.Path})
				into, berr := x.VCS.Branch()
				if err := errors.Join(err, berr, x.VCS.CheckoutNew("work/1")); err != nil {
					t.Fatal(err)
				}
				message := "The branch (#7)"
				for _, text := range c.texts {
					write("ch5/a/a.md", text)
					ends(t, x, "yes\n", "5.1", "committed")
					end, err := x.VCS.Head("HEAD")
					if err != nil {
						t.Fatal(err)
					}
					if !c.plain {
						message += "\n\n* " + end.Message
					}
				}
				if err := x.VCS.Checkout(into); err != nil {
					t.Fatal(err)
				}
				write("ch5/a/a.md", c.texts[len(c.texts)-1])
				var last sio.Trailers
				if !c.plain {
					message += "\n\n* step 6.1"
					last = sio.Trailers{{Key: vc.TrailerStep, Value: "6.1"}, {Key: vc.TrailerVersion, Value: "1"}, {Key: vc.TrailerInputs, Value: "x"}, {Key: vc.TrailerOutput, Value: "x"}}
				}
				if _, err := x.VCS.Commit(message, last, []string{"ch5/a/a.md"}); err != nil {
					t.Fatal(err)
				}
				if head, err := x.VCS.Head("HEAD"); err != nil || len(head.Trailers) != len(last) {
					t.Fatalf("the squash has the trailers %v, %v; want only the last block", head.Trailers, err)
				}
				x.Env["SE_CHAT"] = "c1"
				write("ch5/a/a.md", c.now)
				end := []string{"5.1"}
				if byHand {
					x.VCS = asGitHub{x.VCS}
					if _, err := x.VCS.Commit("by hand", nil, []string{"ch5/a/a.md"}); err != nil {
						t.Fatal(err)
					}
					end = []string{"step", "done", "5.1", "--reason", "it holds"}
				}
				code, out, errs := run(x, "", end...)
				if c.asks != "" && (code != 2 || !strings.Contains(errs, c.asks)) || c.asks == "" && code != 0 {
					t.Errorf("%d %q %q; want asked: %q", code, out, errs, c.asks)
				}
			})
		}
	}
}

// asGitHub is a Git whose messages have the ends of a squash as GitHub writes them: SE itself puts a ">" before such a line.
type asGitHub struct{ sio.VersionControl }

func (g asGitHub) Log(ref string) ([]sio.Commit, error) {
	cs, err := g.VersionControl.Log(ref)
	for i := range cs {
		cs[i].Message = strings.ReplaceAll(cs[i].Message, "\n> ", "\n")
	}
	return cs, err
}

// serves: F61.d, Q20
// The gate names a line that says none, where the person would have decided something else, as it names a step that is left out.
func TestTheGateNamesANone(t *testing.T) {
	const says = "5.1 says \"Changed line: none\", so nobody asks you there. Else you would decide: Is it the right line?"
	for _, flow := range []bool{false, true} {
		x, write := gates(t, nil, flow)
		x.Programs = programs.NewFake()
		write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, `"5.1": #Step & {holds: [{in: "ch5/a/", lines: [{name: "Changed line", says: "it", none: true}], person: ["Is it the right line?"], person_if: "Changed line"}], `, 1))
		write("ch5/a/a.md", "the text\n\nChanged line: none\n")
		ends(t, x, "", "5.1", "committed")
		write("ch5/gate-prep/p.md", "The chapter is handed over.\n")
		ends(t, x, "", "5.2", "committed")
		write("ch5/gate/r.md", review())
		_, out, _ := run(x, "", "gate-5")
		if b, err := x.Files.Read(".se/issues/gate-5.md"); err == nil {
			out += string(b)
		}
		if strings.Contains(out, says) == flow { // with the flow the issue of the step waited for them
			t.Errorf("flow: %v: %q", flow, out)
		}
		if flow {
			continue
		}
		write("ch5/a/a.md", "the text\n\nChanged line: the second one\n")
		ends(t, x, "yes\n", "5.1", "committed")
		if _, out, _ := run(x, "", "gate-5"); strings.Contains(out, "Else you would decide") {
			t.Errorf("a line that asked them: %q", out)
		}
	}
}

// serves: F61.d, Q20
// A report that plain Git committed is the end of the gate as one that SE commits, and goes to the person.
func TestAReportThatGitCommittedGoesToThePerson(t *testing.T) {
	for _, before := range []bool{true, false} { // whether SE ended the gate before with another report
		x, write := gates(t, nil, false)
		x.Programs = programs.NewFake()
		if err := x.VCS.(*vcs.Fake).SetIdentity("Kim Lee", "kim@example.com"); err != nil {
			t.Fatal(err)
		}
		if before {
			overTheGate(t, x, write)
		} else {
			write("ch5/a/a.md", "the text of the chapter")
			ends(t, x, "", "5.1", "committed")
			write("ch5/gate-prep/p.md", "the chapter is handed over")
			ends(t, x, "", "5.2", "committed")
		}
		write("ch5/gate/r.md", review("the bell is silent", "chapter 6"))
		if _, err := x.VCS.Commit("by hand", nil, []string{"ch5/gate/r.md"}); err != nil {
			t.Fatal(err)
		}
		x.Env["SE_CHAT"] = "c1"
		if code, out, errs := run(x, "", "gate-5"); code != 0 || !strings.Contains(out, "the bell is silent") || !strings.Contains(errs, "only the person passes gate-5") {
			t.Errorf("before: %v; for the agent: %d %q %q", before, code, out, errs)
		}
		delete(x.Env, "SE_CHAT")
		if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] == "passed" {
			t.Errorf("before: %v; it has passed: %v", before, err)
		}
		ends(t, x, "yes\n", "gate-5", "gate-5: passed, by Kim Lee")
		if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != "passed" {
			t.Errorf("before: %v; the gate is %q, %v", before, st.Gate["gate-5"], err)
		}
	}
}

// serves: F61.d, Q20
// The yes at a gate is for the text and the report that the person saw. Where one of them changes while they answer, or is in no commit, nothing
// passes, and SE shows what is there now.
func TestAYesAtTheGateIsForWhatWasShown(t *testing.T) {
	x, write := gates(t, nil, false)
	x.Programs = programs.NewFake()
	if err := x.VCS.(*vcs.Fake).SetIdentity("Kim Lee", "kim@example.com"); err != nil {
		t.Fatal(err)
	}
	overTheGate(t, x, write)
	try := func(name, want string, meanwhile func()) {
		t.Helper()
		var out, errs strings.Builder
		code := Run([]string{"gate-5"}, &atTheirs{Reader: strings.NewReader("yes\n"), meanwhile: meanwhile}, &out, &errs, x)
		if said := out.String() + errs.String(); !strings.Contains(said, want) || code == 0 {
			t.Errorf("%s: %d %q; want %q", name, code, said, want)
		}
		if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] == "passed" || len(st.Blessed) > 0 {
			t.Errorf("%s: the gate is %q, blessed %v, %v", name, st.Gate["gate-5"], st.Blessed, err)
		}
	}
	worse := review("the bell is silent", "chapter 6")
	try("the report changes", "changed while you answered", func() { write("ch5/gate/r.md", worse) })
	try("and is in no commit", "the bell is silent", func() { write("ch5/gate/r.md", worse+"\n") })
	write("ch5/gate/r.md", review())
	try("an agent commits another report", "changed while you answered", func() {
		write("ch5/gate/r.md", worse)
		if _, err := x.VCS.Commit("by hand", nil, []string{"ch5/gate/r.md"}); err != nil {
			t.Error(err)
		}
	})
	write("ch5/gate/r.md", review()) // as at its last end, but the last commit has the other one
	try("in no commit from the start", "ch5/gate/r.md changed and is in no commit", nil)
	if _, err := x.VCS.Commit("by hand again", nil, []string{"ch5/gate/r.md"}); err != nil {
		t.Fatal(err)
	}
	ends(t, x, "yes\n", "gate-5", "gate-5: passed, by Kim Lee")
	if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != "passed" {
		t.Errorf("the same yes with nothing changed: %q, %v", st.Gate["gate-5"], err)
	}
}

// serves: F61.d, Q20
// The same holds for a step that is marked done: SE looks at its output, at the commit and at its tests before it asks.
func TestThePersonIsAskedLastForAMark(t *testing.T) {
	x, write := gates(t, nil, false)
	p := programs.NewFake()
	x.Programs = p
	write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, `"5.1": #Step & {holds: [{in: "ch5/a/", sections: [{name: "Lights", says: "each light with its price"}], person: ["Which light is it?"]}, {in: "ch5/a/", tests: "pass", command: "ch5/a/"}], `, 1))
	byHand := func(text string) {
		t.Helper()
		write("ch5/a/a.md", text)
		if _, err := x.VCS.Commit("by hand", nil, []string{fivesteps.Path, "ch5/a/a.md"}); err != nil {
			t.Fatal(err)
		}
	}
	try := func(want string, asked bool, meanwhile func()) {
		t.Helper()
		var out, errs strings.Builder
		person := &atTheirs{Reader: strings.NewReader("yes\n"), meanwhile: meanwhile}
		code := Run([]string{"step", "done", "5.1", "--reason", "it holds"}, person, &out, &errs, x)
		if said := out.String() + errs.String(); !strings.Contains(said, want) || person.asked != asked || (code == 0) != (want == "marked done") {
			t.Errorf("%d %q, asked: %v; want %q, asked: %v", code, said, person.asked, want, asked)
		}
	}
	const whole = "## Lights\n\nThe red light costs 3, the blue one 4.\n\nTest command: run-tests\n"
	byHand("The red light and the blue one.\n")
	try(`has no heading "Lights"`, false, nil)
	write("ch5/a/a.md", whole)
	p.Teach("sh -c run-tests", sio.Result{Stdout: "1 passed"})
	try("is in no commit", false, nil)
	byHand(whole)
	p.Teach("sh -c run-tests", sio.Result{Exit: 1, Stdout: "1 failed"})
	try("the tests fail", false, nil)
	p.Teach("sh -c run-tests", sio.Result{Stdout: "1 passed"})
	try("changed while you answered", true, func() { write("ch5/a/a.md", whole+"\nThe green light costs 9.\n") })
	byHand(whole + "\n")
	git := x.VCS
	x.VCS = noState{git} // when SE cannot see what went before, it does not go on without them
	try("cannot read the state", false, nil)
	x.VCS = git
	try("marked done", true, nil)
}

// noState is a Git that does not give its checkpoints.
type noState struct{ sio.VersionControl }

func (noState) Trailed(string, string) ([]sio.Commit, []string, error) {
	return nil, nil, errors.New("the history is broken")
}

// atTheirs is a person at their terminal; meanwhile runs once they are asked.
type atTheirs struct {
	io.Reader
	asked     bool
	meanwhile func()
}

func (a *atTheirs) Read(b []byte) (int, error) {
	if !a.asked && a.meanwhile != nil {
		a.meanwhile()
	}
	a.asked = true
	return a.Reader.Read(b)
}

// serves: F61.d, Q20
// A step that is left out by its rule has nothing to decide, so SE asks nothing there. That is no yes: the gate names it to the person, with the
// reason of the agent. Where the skip has no rule or no reason, or where the output says more beside it, the way is the one of any output.
func TestASkippedStepAsksForNothing(t *testing.T) {
	const skip = "Skipped: one row has more than one option. Here: the light has only one lamp.\n"
	const reason = "5.1 is left out. In it you would decide: Which light is it? The reason of the agent: one row has more than one option. Here: the light has only one lamp."
	x, write := gates(t, nil, false)
	x.Programs = programs.NewFake()
	hold := `holds: [{in: "ch5/a/", sections: [{name: "The lights", says: "each light with its price"}], items: {prefix: "L", says: "a light", labels: [{name: "Costs", says: "its price", short: true}]}, person: ["Which light is it?"], skip: ["one row has more than one option"]}]`
	write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, `"5.1": #Step & {`+hold+`, `, 1))
	x.Env["SE_CHAT"] = "c1"
	for _, bad := range []string{"Skipped: we need no light.\n", "Skipped: one row has more than one option.\n"} {
		write("ch5/a/a.md", bad)
		refuses(t, x, "", "5.1", "with no rule of the process that lets it go")
	}
	for _, more := range []string{skip + "\nWe take L1, the red one.\n", "# The red light\n\n" + skip, skip + "\n## The lights\n\nThe red one and the blue one.\n", skip + "\n- L1: The red one. Costs: 3\n"} {
		write("ch5/a/a.md", more)
		refuses(t, x, "", "5.1", "the person decides here: Which light is it?")
	}
	write("ch5/a/a.md", "# 5.1 A\n\n"+skip) // its title says nothing of its own
	ends(t, x, "", "5.1", "committed")
	if st, err := state.ReadStatus(x); err != nil || len(st.Blessed) > 0 {
		t.Errorf("a skip is no yes: %v %v", st.Blessed, err)
	}
	write("ch5/gate-prep/p.md", "The chapter is handed over.\n")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", review())
	delete(x.Env, "SE_CHAT")
	ends(t, x, "", "gate-5", reason)
	ends(t, x, "", "gate-5", "no verdict: gate-5 waits")
}

// serves: F61.b, F61.i
// An agent that can start no other one says so with its reason, and goes on: the end of the step warns, and the gate names the part to the person as
// not met. A part that somebody fresh did is not named, and a no without a reason ends nothing.
func TestTheGateNamesWhatNobodyFreshDid(t *testing.T) {
	x, write := gates(t, nil, false)
	x.Programs = programs.NewFake()
	hold := `holds: [{in: "ch5/a/", sections: [{name: "Walked by", says: "who walked it", fresh: "the scenarios"}, {name: "Checked by", says: "who checked it", fresh: "the decisions"}]}]`
	write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, `"5.1": #Step & {`+hold+`, `, 1))
	x.Env["SE_CHAT"] = "c1"
	text := func(line string) string {
		return "## Walked by\n\nThe writer walked all three.\n" + line + "\n\n## Checked by\n\nA subagent checked both.\nFresh context: yes, it got the two decisions.\n"
	}
	write("ch5/a/a.md", text("Fresh context: no"))
	refuses(t, x, "", "5.1", "the line does not say why")
	write("ch5/a/a.md", text("Fresh context: no, this program can start no other agent."))
	if code, out, errs := run(x, "", "5.1"); code != 0 || !strings.Contains(out+errs, "nobody with a fresh context did Walked by of 5.1, and the gate of the chapter tells the person so") {
		t.Errorf("the end of the step does not warn: %d %q %q", code, out, errs)
	}
	write("ch5/gate-prep/p.md", "The chapter is handed over.\n")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", review())
	delete(x.Env, "SE_CHAT")
	code, out, errs := run(x, "", "gate-5")
	if begin := "**Not met.** The process wants somebody with a fresh context here"; code != 0 || !strings.Contains(out, begin) || strings.Index(out, begin) > strings.Index(out, "**What it is.**") ||
		!strings.Contains(out, `"Walked by". The reason of the agent: this program can start no other agent`) || strings.Contains(out, `"Checked by"`) {
		t.Errorf("the gate does not name it: %d %q %q", code, out, errs)
	}
}

// serves: F61.d, Q9.b, Q20
// Without the flow tool there is no issue: the person answers in a terminal of their own, and the commit says who and when. A no and no answer
// pass nothing. A later change leaves the gate passed.
func TestAGateWithoutIssues(t *testing.T) {
	x, write := gates(t, nil, false)
	x.Programs = programs.NewFake()
	g := x.VCS.(*vcs.Fake)
	gate := func(when, want string) {
		t.Helper()
		if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != want {
			t.Fatalf("%s: the gate is %q, %v; want %s", when, st.Gate["gate-5"], err, want)
		}
	}
	overTheGate(t, x, write)
	g.NoIdentity()
	if code, _, errs := run(x, "y\n", "gate-5"); code != 2 || !strings.Contains(errs, "Git has no name of you") {
		t.Errorf("no name: %d %q", code, errs)
	}
	gate("no name", "open")
	if err := g.SetIdentity("Kim Lee", "kim@example.com"); err != nil {
		t.Fatal(err)
	}
	ends(t, x, "", "gate-5", "The whole report is in ch5/gate/.\n\nyes passes it, no says that it is done again, and anything else leaves it open: no verdict: gate-5 waits")
	gate("no answer", "open")
	ends(t, x, "no\n", "gate-5", "gate-5 has not passed: it is done again, with a new preparation and then the rounds")
	gate("a no", "open")
	ends(t, x, "yes\n", "gate-5", "gate-5: passed, by Kim Lee")
	gate("a yes", "passed")
	if st, _ := state.ReadStatus(x); st.Blessed["gate-5"].By != "Kim Lee" || x.Clock.Now().Sub(st.Blessed["gate-5"].At).Abs() > time.Minute {
		t.Errorf("%+v; want who and when", st.Blessed["gate-5"])
	}
	write("ch5/a/a.md", "another text")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "handed over again")
	ends(t, x, "", "5.2", "committed")
	gate("a late change", "passed")
}

// serves: F61.d, F64.c, Q20
// No agent passes a gate, at no door: not with an answer on the input of the command, in a session, in a pipe or in a terminal below a session, not
// with a word of the command, and not with a tool of SE for agents. What the reviewers write passes nothing either.
func TestNoAgentPassesAGate(t *testing.T) {
	x, write := gates(t, nil, false)
	p := programs.NewFake()
	x.Programs = p
	if err := x.VCS.(*vcs.Fake).SetIdentity("Kim Lee", "kim@example.com"); err != nil {
		t.Fatal(err)
	}
	overTheGate(t, x, write)
	write("ch5/gate/r.md", "Verdict: passed, by the reviewer\n\n"+review())
	open := func(when, says string) {
		t.Helper()
		for _, word := range []string{"yes", "y", "passed"} {
			if code, out, errs := run(x, word+"\n", "gate-5"); code != 0 || !strings.Contains(errs, "only the person passes gate-5") || !strings.Contains(errs, says) {
				t.Errorf("%s: %d %q %q", when, code, out, errs)
			}
			if code, _, _ := run(x, "", "gate-5", word); code == 0 {
				t.Errorf("%s: a word of the command is taken: %s", when, word)
			}
		}
		if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != "open" || len(st.Blessed) > 0 {
			t.Fatalf("%s: the gate is %q, blessed %v, %v", when, st.Gate["gate-5"], st.Blessed, err)
		}
	}
	x.Env["SE_CHAT"] = "c1"
	open("an agent", "the person types se gate-5 in a terminal of their own")
	delete(x.Env, "SE_CHAT")
	p.Over = []sio.Running{{PID: 3, Name: "script"}, {PID: 2, Name: "sh", Env: map[string]string{"CLAUDE_CODE_SESSION_ID": "s"}}}
	open("a terminal below a session", "this terminal hangs below sh (PID 2)")
	p.Over = nil
	for _, mark := range []string{"CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_CHILD_SESSION"} { // no hook of SE names the chat
		x.Env[mark] = "1"
		open("a terminal with "+mark, "this terminal has the marks of an agent's session")
		delete(x.Env, mark)
	}
	p.Headless = true
	open("a pipe", "only the person")
	w, _ := world(t, true)
	line, err := commandLine(w)
	if err != nil || len(line.Tools.In(resolve.PlaceTool)) == 0 {
		t.Fatal("no tools", err)
	}
	for _, tool := range line.Tools.In(resolve.PlaceTool) {
		for _, w := range []string{"gate", "bless", "step", "state"} {
			if strings.Contains(tool.Name, w) {
				t.Errorf("a tool of SE for agents can reach a gate: %s", tool.Name)
			}
		}
	}
}

// serves: F61.d, F7.a
// Nothing after a gate starts before it has passed: se next names the gate, and SE ends no step behind it, however far behind.
func TestNothingStartsBehindAGate(t *testing.T) {
	x, write := gates(t, nil, false)
	x.Programs = programs.NewFake()
	if err := x.VCS.(*vcs.Fake).SetIdentity("Kim Lee", "kim@example.com"); err != nil {
		t.Fatal(err)
	}
	write(fivesteps.Path, strings.NewReplacer(`"6.1": #Step & {inputs: ["5.1"]`, `"6.1": #Step & {inputs: ["gate-5"]`, `"7.1": #Step & {inputs: ["6.1"]`, `"7.1": #Step & {inputs: ["gate-6"]`).Replace(twoGates))
	overTheGate(t, x, write)
	if st, err := state.ReadStatus(x); err != nil || st.Next == nil || st.Next.ID != "gate-5" {
		t.Errorf("the next step is %+v, %v", st.Next, err)
	}
	for _, id := range []string{"6.1", "6.2", "7.1"} { // before anything is written, SE says it first, and nothing on what to write
		code, out, errs := run(x, "", id)
		if code != 2 || out != "" || !strings.Contains(errs, "gate-5 has not passed, and nothing after a gate starts before it: "+id+" waits; remedy: se gate-5 says what it waits for") {
			t.Errorf("se %s behind an open gate: %d %q %q", id, code, out, errs)
		}
	}
	write("ch6/a/a.md", "the next chapter")
	write("ch7/a/a.md", "and the one after it")
	for _, id := range []string{"6.1", "7.1"} { // the second one is a chapter further on
		refuses(t, x, "", id, "gate-5 has not passed, and nothing after a gate starts before it")
	}
	ends(t, x, "yes\n", "gate-5", "passed")
	ends(t, x, "", "6.1", "committed")
	refuses(t, x, "", "7.1", "gate-6 has not passed")
}

// overTheGate brings gate-5 of a project to its report.
func overTheGate(t *testing.T, x sio.IO, write func(p, text string)) {
	t.Helper()
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	ends(t, x, "", "5.2", "committed")
	write("ch5/gate/r.md", review())
	ends(t, x, "", "gate-5", "committed")
}

// serves: F61.d
// The reviewers say that the gate fails: it goes to the person all the same, whose word it is, and their text says it first. No agent repairs
// it before, and none says the word.
func TestAFindingThatFailsTheGateGoesToThePerson(t *testing.T) {
	for _, flow := range []bool{false, true} {
		x, write := gates(t, nil, flow)
		write("ch5/a/a.md", "the text of the chapter")
		ends(t, x, "", "5.1", "committed")
		write("ch5/gate-prep/p.md", "handed over")
		ends(t, x, "", "5.2", "committed")
		write("ch5/gate/r.md", "The gate fails: no step serves the goal (ch5/a/a.md)\nThe gate fails: 5.1 lacks its output\n\n"+review("it is late", "chapter 6"))
		x.Env["SE_CHAT"] = "c1"
		code, out, errs := run(x, "", "gate-5")
		if flow {
			b, _ := x.Files.Read(".se/issues/gate-5.md")
			out = string(b)
		}
		if code != 0 || !strings.Contains(out, "**What changes for you.**\n\n- The reviewers say that the gate fails: no step serves the goal. The report has 1 more reason.") {
			t.Errorf("flow %v: %d %q\n%s", flow, code, errs, out)
		}
		if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != "open" || st.Waits["gate-5"] != "waits for the verdict of the person" {
			t.Errorf("flow %v: the gate is %q, waits for %q, %v", flow, st.Gate["gate-5"], st.Waits["gate-5"], err)
		}
	}
}

// serves: F61.d, Q9.b, F64.c
// What an agent says to SE passes no gate: not as a word of the command, not in a pipe. The record of the yes is on the issue, and its merge carries
// it, also where a session wrote down what the person said in the chat.
func TestOnlyTheRecordOnTheIssuePasses(t *testing.T) {
	x, write := gates(t, nil, true)
	overTheGate(t, x, write)
	x.Env["SE_CHAT"] = "c1"
	if code, _, errs := run(x, "y\n", "gate-5", "--yes", "good"); code == 0 {
		t.Errorf("a yes as a word of the command: %d %q", code, errs)
	}
	ends(t, x, "y\n", "gate-5", "only the word of the person passes gate-5: Bless on the issue, or a clear yes in the chat, which you write there in the way of the flow tool, with their words")
	if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != "open" {
		t.Errorf("a yes in a command: the gate is %q, %v", st.Gate["gate-5"], err)
	}
	ts, err := outputs.Blessed(x.VCS, "gate-5")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := x.VCS.CommitEmpty("Merge work/gate-5", append(ts, sio.Trailer{Key: vc.TrailerBlessedBy, Value: "session"})); err != nil {
		t.Fatal(err)
	}
	if st, err := state.ReadStatus(x); err != nil || st.Gate["gate-5"] != "passed" {
		t.Errorf("the merge of the issue: the gate is %q, %v", st.Gate["gate-5"], err)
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
	write("ch5/gate/r.md", strings.Replace(review("the colour", "chapter 6", "who pays", "#12", "the name", "o/r#7"), "| M |", "| L |", 1))
	ends(t, x, "", "gate-5", "write each point into its issue, which does not know of it: OP2 into #12 (who pays), OP3 into o/r#7 (the name)")
	b, err := x.Files.Read(".se/issues/gate-5.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"| CH1 | impact M, difficulty L, OP2: who pays. To #12 |", "| CH2 | impact M, difficulty L, OP3: the name. To o/r#7 |", "| CH3 | impact L, difficulty L, OP1: the colour. To chapter 6 |"} {
		if !strings.Contains(string(b), w) {
			t.Errorf("the text lacks %q:\n%s", w, b)
		}
	}
	if code, out, errs := run(x, "", "state"); code != 0 || !strings.Contains(out, "\ngate-5: waits for the verdict of the person") {
		t.Errorf("se state: %d %q %q", code, out, errs)
	}
}

// serves: F53.d, F61.e
// Each gate asks for each thing in the backlog, with its reason: each item wherever its file is, each point that the review of an earlier gate sent
// there, and each note. A point or a note leaves it when a later preparation says that it is done or dropped.
func TestEachGateAsksForTheWholeBacklog(t *testing.T) {
	x, write := gates(t, map[string]string{"n-1": "the pump is loud"}, true)
	item := func(id string) string {
		return "---\nid: " + id + "\ntitle: Title of " + id + "\nstate: backlogged\nreason: later\n---\nText.\n"
	}
	write("requirements/f12.md", item("F12"))
	write("docs/f13.md", item("F13"))
	write("requirements/f14.md", strings.Replace(item("F14"), "state: backlogged\n", "", 1))
	if _, err := x.VCS.Commit("items", nil, []string{"requirements/f12.md", "docs/f13.md", "requirements/f14.md"}); err != nil {
		t.Fatal(err)
	}
	through := func(ch, prep string, points ...string) string {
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
		write("ch"+ch+"/gate/r.md", ch+" "+review(points...))
		ends(t, x, "", "gate-"+ch, "as an issue")
		b, err := x.Files.Read(".se/issues/gate-" + ch + ".md")
		if err != nil {
			t.Fatal(err)
		}
		blesses(t, x, "gate-"+ch)
		_, asks, _ := strings.Cut(string(b), "### Open points")
		short, _, _ := strings.Cut(string(b), "Outcome:")
		if strings.Count(asks, "work on it: ") != strings.Count(short, "\n- ")-strings.Count(short, "Fresh reviewers") {
			t.Errorf("gate-%s: the short text does not list each:\n%s", ch, b)
		}
		return asks
	}
	has := func(gate, text string, want bool, texts ...string) {
		t.Helper()
		for _, w := range texts {
			if strings.Contains(text, w) != want {
				t.Errorf("%s has %q: %v, want %v:\n%s", gate, w, !want, want, text)
			}
		}
	}
	five := through("5", "", "who pays", "backlog", "the unit", "backlog")
	has("gate-5", five, true, "work on it: F13 Title of F13 | later |", "work on it: F12 Title of F12 | later |", "work on it: n-1 (a note) | after the release |")
	has("gate-5", five, false, "F14", "who pays", "loud") // the points of its own review stand under Choices
	write("requirements/f12.md", strings.Replace(item("F12"), "state: backlogged\n", "", 1))
	if _, err := x.VCS.Commit("work on F12", nil, []string{"requirements/f12.md"}); err != nil {
		t.Fatal(err)
	}
	six := through("6", "- gate-5 OP1: done, see table 2\n- n-1 is open")
	has("gate-6", six, true, "F13 ", "n-1 (a note)", "gate-5 OP2 the unit | settle it there |")
	has("gate-6", six, false, "F12 ", "who pays")
	has("gate-7", through("7", "- n-1: dropped, the pump is gone"), false, "n-1", "who pays")
}

// serves: F61.d
// A step that ends before a step it reads from was ever done says so; it is refused nothing.
func TestAStepBeforeItsInputsSaysSo(t *testing.T) {
	x, write := gates(t, nil, false)
	write("ch6/a/a.md", "the next chapter, too early")
	if code, out, errs := run(x, "", "6.1"); code != 0 || !strings.Contains(out, "committed") || !strings.Contains(errs, "6.1 is done before 5.1, which it reads from; remedy: do 5.1 first") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}

// serves: F61.d
// Where no issue can carry the yes, SE says why, gives the text for them, and names no hand-in. The person passes the gate in a
// terminal of their own. Where an issue carries it, that terminal passes nothing.
func TestWhereNoIssueCarriesTheYes(t *testing.T) {
	const newTool = "the flow tool"
	for name, c := range map[string]struct{ tool, origin, why string }{
		"no flow tool":       {"", "https://github.com/o/r.git", "no flow tool"},
		"no remote":          {newTool, "", "origin of this project is not on GitHub"},
		"another host":       {newTool, "https://git.corp.example/o/r.git", "origin of this project is not on GitHub"},
		"an issue, by SSH":   {newTool, "git@github.com:o/r.git", ""},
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
		if hands := strings.Contains(out, "hand the card in"); code != 0 || hands != (c.why == "") || !strings.Contains(out, c.why) || hands == strings.Contains(out, "**What you decide.** Is this right? Your yes passes chapter 5.") {
			t.Errorf("%s, an agent: %d %q %q", name, code, out, errs)
		}
		if st, err := state.ReadStatus(x); err != nil || !st.Flow && (st.Next == nil || st.Next.ID != "gate-5") {
			t.Errorf("%s: the gate is not next: %+v %v", name, st.Next, err)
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

// review gives the report of a gate that lists no fix, with the open points: each a text and where it goes.
func review(points ...string) string { return fixing("", points...) }

// fixing is review with a listed fix; "" for none.
func fixing(fix string, points ...string) string {
	table := "| ID | Point | Impact | Difficulty | Fix | Where |\n|---|---|---|---|---|---|\n"
	for i := 0; i < len(points); i += 2 {
		table += fmt.Sprintf("| OP%d | %s | M | L | settle it there | %s |\n", i/2+1, strings.ReplaceAll(points[i], "|", `\|`), points[i+1])
	}
	if len(points) == 0 {
		table = "none\n"
	}
	if fix = "Fix: " + fix; fix == "Fix: " {
		fix = "none"
	}
	return "The review.\n\n## Listed fixes\n\n" + fix + "\n\n## Open points\n\n" + table
}

// serves: F61.d, Q20
// The commit of a step where the person decides stands for their yes where no issue does: so no other command makes it without asking them.
func TestNoCommandEndsAStepOfThePersonUnasked(t *testing.T) {
	x, write := gates(t, nil, false)
	x.Programs = programs.NewFake()
	write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, `"5.1": #Step & {holds: [{in: "ch5/a/", person: ["Which light is it?"]}], `, 1))
	write("ch5/a/a.md", "the text of the chapter")
	if _, err := x.VCS.Commit("by hand", nil, []string{fivesteps.Path, "ch5/a/a.md"}); err != nil {
		t.Fatal(err)
	}
	x.Env["SE_CHAT"] = "c1"
	mark := []string{"step", "done", "5.1", "--reason", "it holds"}
	if code, _, errs := run(x, "yes\n", mark...); code != 2 || !strings.Contains(errs, "the person decides here: Which light is it?") || !strings.Contains(errs, "they type se step done 5.1") {
		t.Errorf("an agent marks it done: %d %q", code, errs)
	}
	delete(x.Env, "SE_CHAT")
	if st, err := state.ReadStatus(x); err != nil || slices.Contains(st.Done, "5.1") {
		t.Errorf("5.1 is done with no yes: %v, %v", st.Done, err)
	}
	if code, out, _ := run(x, "no\n", mark...); code != 0 || !strings.Contains(out, "5.1 waits") {
		t.Errorf("a no: %d %q", code, out)
	}
	if code, out, errs := run(x, "yes\n", mark...); code != 0 || !strings.Contains(out, "marked done") {
		t.Errorf("their yes: %d %q %q", code, out, errs)
	}
	x.Env["SE_CHAT"] = "c1" // the text is the one that they said yes to: nobody asks them twice
	if code, out, errs := run(x, "", mark...); code != 0 || !strings.Contains(out, "marked done") {
		t.Errorf("once more, with nothing changed: %d %q %q", code, out, errs)
	}
	// Another text needs another yes, also when plain Git took it.
	write("ch5/a/a.md", "the text of the chapter, with another light")
	if _, err := x.VCS.Commit("by hand again", nil, []string{"ch5/a/a.md"}); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := run(x, "", mark...); code != 2 || !strings.Contains(errs, "the person decides here: Which light is it?") {
		t.Errorf("an agent marks another text done: %d %q %q", code, out, errs)
	}
}

// serves: F61.d, F53.d, Q20
// Only the person puts a package off, so they hear of each, with what it does and why: where they say yes to the plan, and at each gate from then on.
func TestThePersonHearsOfEachPackageThatIsPutOff(t *testing.T) {
	const off = "W3 It prints a page: nobody asks for it"
	plan := strings.Replace(strings.Replace(twoGates, `"6.1": #Step & {inputs: ["5.1"], owns: ["ch6/a/"]}`,
		`"6.1": #Step & {inputs: ["5.1"], owns: ["ch6/a/"], holds: [{in: "ch6/a/", sections: [{name: "Streams", says: "the order", short: true}, {name: "Backlog", says: "what is not done now", none: true, short: true}], names: [{prefix: "W", from: "ch6/cards/", files: true, below: "Streams", later: "Backlog"}], person: ["Is it the plan?"]}]}`, 1), "uses: {", "uses: {\n\t\"5.0\": #Step & {owns: [\"ch6/cards/\"]}", 1)
	for _, flow := range []bool{false, true} {
		x, write := gates(t, nil, flow)
		x.Programs = programs.NewFake()
		if err := x.VCS.(*vcs.Fake).SetIdentity("Kim Lee", "kim@example.com"); err != nil {
			t.Fatal(err)
		}
		write(fivesteps.Path, plan)
		pass := func(gate string) (text string) {
			t.Helper()
			if !flow {
				_, text, _ = run(x, "yes\n", gate)
				return text
			}
			ends(t, x, "", gate, "as an issue")
			b, err := x.Files.Read(".se/issues/" + gate + ".md")
			if err != nil {
				t.Fatal(err)
			}
			blesses(t, x, gate)
			return string(b)
		}
		for w, does := range map[string]string{"W1": "It reads a line.", "W3": "It prints a page."} {
			write("ch6/cards/"+w+".md", "## Does\n\n"+does+"\n\n## Output\n\nA file.\n")
		}
		write("ch5/a/a.md", "the text of the chapter")
		ends(t, x, "", "5.1", "committed")
		write("ch5/gate-prep/p.md", "handed over")
		ends(t, x, "", "5.2", "committed")
		write("ch5/gate/r.md", review())
		if text := pass("gate-5"); strings.Contains(text, "W3 It") {
			t.Errorf("flow %v: gate-5 comes before the plan: %s", flow, text)
		}
		write("ch6/a/a.md", "## Streams\n\nW1\n\n## Backlog\n\n- W3: nobody asks for it\n")
		if flow {
			ends(t, x, "", "6.1", "committed")
		} else {
			x.Env["SE_CHAT"] = "c1"
			refuses(t, x, "", "6.1", "not built now: "+off)
			delete(x.Env, "SE_CHAT")
			ends(t, x, "yes\n", "6.1", "- not built now: "+off)
		}
		for _, ch := range []string{"6", "7"} {
			if ch == "7" {
				write("ch7/a/a.md", "the text of the chapter")
				ends(t, x, "", "7.1", "committed")
			}
			write("ch"+ch+"/gate-prep/p.md", "handed over")
			ends(t, x, "", ch+".2", "committed")
			write("ch"+ch+"/gate/r.md", review())
			if text := pass("gate-" + ch); !strings.Contains(text, "**In the backlog.**") || !strings.Contains(text, "- "+off) || strings.Contains(text, "W1 It reads") {
				t.Errorf("flow %v: gate-%s does not name W3 alone: %s", flow, ch, text)
			}
		}
		if flow {
			continue
		}
		write("ch6/a/a.md", "## Streams\n\nW1, W3\n\n## Backlog\n\nnone\n")
		ends(t, x, "no\n", "6.1", "no package is put off")
	}
}

// serves: F61.d, Q20
// A rating stands in the register: the question shows it and names that place, and a rating that changes while they answer takes no yes.
func TestTheQuestionShowsTheRatings(t *testing.T) {
	x, write := gates(t, nil, false)
	x.Programs = programs.NewFake()
	write(fivesteps.Path, strings.Replace(twoGates, `"5.1": #Step & {`, `"5.1": #Step & {holds: [{in: "ch5/a/", register: [{prefix: "DEC", says: "each decision", high: true}], person: ["Is each rating right?"]}], `, 1))
	raid := func(p, i string) {
		write("docs/raid.md", "| id | type | entry | probability | impact | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n"+
			"| DEC1 | decision | Ring with the bell | "+p+" | "+i+" | it is silent | a lamp | 5.4 | |\n| DEC2 | decision | Another | 1 | 1 | | | 5.4 | |\n")
	}
	raid("2", "5")
	write("ch5/a/a.md", "- DEC1: the bell\n")
	const shown = "Read ch5/a/ and docs/raid.md.\n\n- Is each rating right?\n- DEC1 Ring with the bell: probability 2, impact 5, tripwire: it is silent, fallback: a lamp"
	ends(t, x, "", "5.1", shown)
	if _, out, _ := run(x, "", "5.1"); strings.Contains(out, "DEC2") {
		t.Errorf("a decision of another step: %q", out)
	}
	var out, errs strings.Builder
	if code := Run([]string{"5.1"}, &atTheirs{Reader: strings.NewReader("yes\n"), meanwhile: func() { raid("1", "1") }}, &out, &errs, x); code == 0 || !strings.Contains(errs.String(), "changed while you answered") {
		t.Errorf("a rating changes: %d %q %q", code, out.String(), errs.String())
	}
	ends(t, x, "yes\n", "5.1", "probability 1, impact 1")
}

// serves: F61.d, Q20
// Without the flow nothing waits for the listed fixes. The next gate names them to the person until a preparation says that they are made.
func TestTheNextGateNamesFixesThatNobodySaysAreMade(t *testing.T) {
	const names = "The listed fixes of gate-5, which passed: no preparation says that they are made: name the unit, ch5/a/a.md"
	for _, flow := range []bool{false, true} {
		x, write := gates(t, nil, flow)
		x.Programs = programs.NewFake()
		if err := x.VCS.(*vcs.Fake).SetIdentity("Kim Lee", "kim@example.com"); err != nil {
			t.Fatal(err)
		}
		write("ch5/a/a.md", "the text of the chapter")
		ends(t, x, "", "5.1", "committed")
		write("ch5/gate-prep/p.md", "handed over")
		ends(t, x, "", "5.2", "committed")
		write("ch5/gate/r.md", fixing("name the unit, ch5/a/a.md"))
		if flow {
			ends(t, x, "", "gate-5", "as an issue")
			blesses(t, x, "gate-5")
		} else {
			ends(t, x, "yes\n", "gate-5", "gate-5: passed")
			if _, out, _ := run(x, "", "gate-5"); !strings.Contains(out, `write "gate-5 fixes: done" into the next gate preparation`) {
				t.Errorf("the agent does not hear how to say it: %q", out)
			}
		}
		for prep, want := range map[string]bool{"handed over\n": !flow, "handed over\n\ngate-5 fixes: open\n": !flow, "handed over\n\n- gate-5 fixes: done, the unit is there\n": false} {
			write("ch6/a/a.md", "the text of the chapter, for "+prep)
			ends(t, x, "", "6.1", "committed")
			write("ch6/gate-prep/p.md", prep)
			ends(t, x, "", "6.2", "committed")
			write("ch6/gate/r.md", review()+prep)
			_, out, _ := run(x, "", "gate-6")
			if b, err := x.Files.Read(".se/issues/gate-6.md"); err == nil {
				out += string(b)
			}
			if strings.Contains(out, names) != want {
				t.Errorf("flow %v, %q: want named: %v: %s", flow, prep, want, out)
			}
		}
	}
}
