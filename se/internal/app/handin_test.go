package app

import (
	"fmt"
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
		`| CH1 | medium: point OP1 of the report goes to chapter 6: who pays \| when? | settle it before this gate |`, "| OP1 | F12 Cold start is in the backlog (docs/f12.md) | Reason: no customer asks | decision | `it stays`: a plain bless. `into the work`: bless with the line \"forward to #12: work on F12\", where 12 is an open issue that you have not blessed yet. Does no issue fit? Bless, and say in the chat: \"take F12 out of the backlog\" | it stays |  |",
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
	p.Over = []sio.Running{{PID: 3, Name: "script"}, {PID: 2, Name: "sh", Env: map[string]string{"CLAUDE_CODE_SESSION_ID": "s"}}}
	if code, _, errs := run(x, "y\n", "gate-5"); code != 0 || !strings.Contains(errs, "this terminal hangs below sh (PID 2)") || !strings.Contains(errs, "a login by ssh") {
		t.Errorf("an agent in a terminal of script, with no mark on its call: %d %q", code, errs)
	}
	gate("a terminal below a session", "open")
	p.Over = nil
	p.Headless = true
	ends(t, x, "y\n", "gate-5", "the reviewer says passed")
	gate("a pipe", "open")
	p.Headless = false
	write("docs/f12.md", "---\nid: F12\ntitle: Cold start\nstate: backlogged\n---\nIt starts below zero.\n")
	ends(t, x, "n\n", "gate-5", "in the backlog, and it stays there: F12 Cold start, no reason given\nBless this gate? [y/N] no bless: gate-5 waits")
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
	for _, w := range []string{"| CH1 | medium: point OP2 of the report goes to #12: who pays |", "| CH2 | medium: point OP3 of the report goes to o/r#7: the name |", "| CH3 | low: point OP1 of the report goes to chapter 6: the colour |"} {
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
	has("gate-5", five, true, "F12 Title of F12 is in the backlog (requirements/f12.md)", "F13 Title of F13 is in the backlog (docs/f13.md)",
		"n-1 (a note) is in the backlog (docs/gates/notes-5.2.md) | Reason: after the release")
	has("gate-5", five, false, "F14", "who pays", "loud") // the points of its own review stand under Choices

	write("requirements/f12.md", free("F12"))
	if _, err := x.VCS.Commit("Merge work/12", sio.Trailers{{Key: "SE-Issue", Value: "o/r#12"}, {Key: "SE-Blessed", Value: "kim 2026-12-24T21:08:00Z"}}, []string{"requirements/f12.md"}); err != nil {
		t.Fatal(err)
	}
	fixed, err := x.VCS.CommitEmpty("who pays stands in the contract", nil)
	if err != nil {
		t.Fatal(err)
	}
	choices, six := through("6", "- gate-5 OP1: done, "+fixed+"\n- gate-5 OP2: done, see table 2\n- n-1 is open\n- gate-5 OP3: done, #99")
	has("gate-6", choices, true, "F12 Title of F12 is out of the backlog | it stays there | done with o/r#12 |", pays+" is out of the backlog | it stays there | done with the commit "+fixed[:7]+" |")
	has("gate-6", six, true, "F13 ", "n-1 (a note) is in the backlog", unit+" leaves the backlog (ch5/gate/) | The preparation says that it is done. SE cannot see that", colour+" leaves the backlog", "| it is done |",
		`forward to #12: work on n-1`)
	has("gate-6", six, false, "F12 ", pays)

	choices, seven := through("7", "")
	has("gate-7", seven, true, "F13 ", "n-1 (a note) is in the backlog")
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
