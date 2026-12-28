package state

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/outputs"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// A chapter with one step, its preparation and its gate.
const gated = `package model
uses: {
	"1.1": #Step & {owns: ["ch1/a/"]}
	"1.2": #Step & {inputs: ["1.1"], owns: ["ch1/gate-prep/"]}
	"gate-1": #Step & {kind: "gate", inputs: ["1.2"], owns: ["ch1/gate/"], holds: [{in: "ch1/gate/", verdict: true}]}
	"2.1": #Step & {inputs: ["gate-1"], owns: ["ch2/a/"]}
}
`

// chapter gives a project whose gate-1 is open, with a report that proposes the verdict line.
func chapter(t *testing.T, line string) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	x, tree, g := project(t, "work")
	tree.Delete(fivesteps.Path)
	if err := tree.Seed(fivesteps.Path, []byte(gated)); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	end(t, x, tree, "1.1", "ch1/a/a.md", "the text of the chapter")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "the chapter is handed over")
	end(t, x, tree, "gate-1", "ch1/gate/r.md", "The review of the chapter.\n\n## Open points\n\nnone\n\n"+line+"\n")
	return x, tree, g
}

// end writes the output of a step and ends the step.
func end(t *testing.T, x sio.IO, tree *files.Fake, step, p, text string) cli.Answer {
	t.Helper()
	if err := tree.Seed(p, []byte(text)); err != nil {
		t.Fatal(err)
	}
	a := CommitStep(x, step)
	if a.Kind != cli.Done {
		t.Fatalf("se %s: %+v", step, a)
	}
	return a
}

// stands checks the state of gate-1 and the step that comes next.
func stands(t *testing.T, x sio.IO, when, gate, next, waits string) {
	t.Helper()
	st, err := ReadStatus(x)
	if err != nil {
		t.Fatal(err)
	}
	got := ""
	if st.Next != nil {
		got = st.Next.ID
	}
	if st.Gate["gate-1"] != gate || got != next || !strings.Contains(st.Waits[next], waits) {
		t.Errorf("%s: the gate is %q, next %s (%q); want %q, next %s, waiting for %q", when, st.Gate["gate-1"], got, st.Waits[got], gate, next, waits)
	}
}

// bless merges the branch of the gate as the flow tool does, once the person blessed its issue.
func bless(t *testing.T, x sio.IO, step string) {
	t.Helper()
	ts, err := outputs.Blessed(x.VCS, step)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := x.VCS.CommitEmpty("Merge work/"+step, ts); err != nil {
		t.Fatal(err)
	}
}

// serves: F61.d
// The line in a report passes no gate, whoever wrote it: the bless of its issue does, and not that of another step.
func TestALineInTheReportPassesNoGate(t *testing.T) {
	x, _, _ := chapter(t, "Verdict: passed, by Kim")
	stands(t, x, "a report that says passed", wstate.GateOpen, "2.1", "")
	if st, _ := ReadStatus(x); !slices.Equal(st.HandIn, []string{"gate-1"}) {
		t.Errorf("to hand in: %v", st.HandIn)
	}
	if st, _ := ReadStatus(x); st.Waits["gate-1"] != "waits for the bless of the person" || st.Is("gate-1", "green") {
		t.Errorf("the gate waits for %q, green: %v", st.Waits["gate-1"], st.Green)
	}
	bless(t, x, "1.1")
	stands(t, x, "the bless of another step", wstate.GateOpen, "2.1", "")
	bless(t, x, "gate-1")
	stands(t, x, "blessed", wstate.GatePassed, "2.1", "")
	if st, _ := ReadStatus(x); st.Blessed["gate-1"].By != "kim" || st.Blessed["gate-1"].Issue != "o/r#7" || len(st.HandIn) != 0 {
		t.Errorf("%+v, to hand in: %v", st.Blessed["gate-1"], st.HandIn)
	}
}

// serves: F61.d, F7.a
// The work goes on behind a gate that waits for the person, and carries the mark: the next step, what is done on that gate, and nothing
// before it. The mark goes with their yes. A new report of the gate puts no later step out of date.
func TestTheWorkGoesOnBehindAnOpenGate(t *testing.T) {
	const line, on = "on a provisional gate: gate-1 waits for the yes of the person; se gate-1 says how", "on gate-1 stand: 2.1"
	x, tree, _ := chapter(t, "Verdict: passed, by the reviewer")
	stands(t, x, "a report that says passed", wstate.GateOpen, "2.1", "")
	if st, _ := ReadStatus(x); !slices.Contains(st.Lines(), line) || slices.Contains(st.Lines(), on) || len(st.StandsOn("gate-1")) != 0 {
		t.Errorf("before the next chapter: %q", st.Lines())
	}
	if a := end(t, x, tree, "2.1", "ch2/a/a.md", "the second chapter"); !strings.Contains(a.Result, "next: gate-1: "+wstate.WaitsForYou) {
		t.Errorf("only the gate is left: %q", a.Result)
	}
	if st, _ := ReadStatus(x); !slices.Contains(st.Lines(), on) {
		t.Errorf("only the gate is left, and nothing says what stands on it: %q", st.Lines())
	}
	if st, _ := ReadStatus(x); !st.Is("2.1", "green") || !slices.Equal(st.StandsOn("gate-1"), []string{"2.1"}) || len(st.On["1.1"]) != 0 {
		t.Errorf("behind the gate: %v, green %v", st.On, st.Green)
	}
	bless(t, x, "gate-1")
	if st, _ := ReadStatus(x); st.Next != nil || len(st.On) != 0 || strings.Contains(strings.Join(st.Lines(), "\n"), "provisional") {
		t.Errorf("after the yes: %q, %v", st.Lines(), st.On)
	}

	x, tree, _ = chapter(t, "Verdict: passed, by the reviewer")
	end(t, x, tree, "2.1", "ch2/a/a.md", "the second chapter")
	end(t, x, tree, "1.1", "ch1/a/a.md", "the person said no, and the chapter changed")
	if st, _ := ReadStatus(x); !st.Is("2.1", "unknown") {
		t.Errorf("a gate that is not ready: %q", st.Lines())
	}
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over again")
	end(t, x, tree, "gate-1", "ch1/gate/r.md", "The second review.\n\n## Open points\n\nnone\n\nVerdict: passed, by the reviewer\n")
	if st, _ := ReadStatus(x); !st.Is("2.1", "green") || st.Next == nil || st.Next.ID != "gate-1" {
		t.Errorf("a new report: %q", st.Lines())
	}
}

// serves: F61.a
// The person sees only what the preparation handed over: a change of the chapter after the report brings the preparation first,
// and a bless on the older report counts no more.
func TestAChangeOpensTheGateAgain(t *testing.T) {
	for _, blessed := range []bool{false, true} {
		x, tree, _ := chapter(t, "Verdict: passed, by the reviewer")
		if blessed {
			bless(t, x, "gate-1")
		}
		_ = tree.Seed("ch1/gate-prep/p.md", []byte("handed over in other words"))
		if st, err := ReadStatus(x); err != nil || len(st.HandIn) != 0 || st.Gate["gate-1"] != wstate.GateNotReady {
			t.Errorf("blessed %v, a change that is not committed: %v, the gate is %s; %v", blessed, st.HandIn, st.Gate["gate-1"], err)
		}
		end(t, x, tree, "1.1", "ch1/a/a.md", "another text")
		stands(t, x, "a change after the report", wstate.GateNotReady, "1.2", "")
		end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
		stands(t, x, "handed over again", wstate.GateOpen, "gate-1", "older than the gate preparation")
		end(t, x, tree, "gate-1", "ch1/gate/r.md", "The second review.\n\n## Open points\n\nnone\n\nVerdict: passed, by the reviewer\n")
		stands(t, x, "the second report", wstate.GateOpen, "2.1", "")
		bless(t, x, "gate-1")
		stands(t, x, "blessed again", wstate.GatePassed, "2.1", "")
	}
}

// serves: F61.d
// What the reviewer finds is repaired before the person sees the gate, twice in a row too.
func TestARepairComesBeforeThePerson(t *testing.T) {
	for line, says := range map[string]string{
		"Verdict: failed, by the reviewer": "the reviewer says failed: repair the chapter",
	} {
		x, tree, _ := chapter(t, line)
		for _, time := range []string{"once", "twice"} {
			stands(t, x, line, wstate.GateNotReady, "1.2", says)
			if st, _ := ReadStatus(x); len(st.HandIn) != 0 {
				t.Errorf("%s: to hand in: %v", line, st.HandIn)
			}
			end(t, x, tree, "1.1", "ch1/a/a.md", "the text, repaired "+time)
			end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over after the repair, "+time)
			stands(t, x, "repaired", wstate.GateOpen, "gate-1", "older than the gate preparation")
			end(t, x, tree, "gate-1", "ch1/gate/r.md", "Another review, "+time+".\n\n## Open points\n\nnone\n\n"+line+"\n")
		}
	}
}

// serves: F61.d
// One review, then the person: after "passed with fixes" the author logs each fix in the report, and no second reviewer comes.
func TestLoggedFixesGoToThePerson(t *testing.T) {
	const review = "The review.\n\n## Open points\n\nnone\n\nVerdict: passed with fixes, by the reviewer\n"
	x, tree, _ := chapter(t, "Verdict: passed with fixes, by the reviewer\nFix: name the unit\n- Fix: spell the title right")
	stands(t, x, "the review", wstate.GateNotReady, "1.2", "passed with fixes; name the unit; spell the title right: repair")
	end(t, x, tree, "1.1", "ch1/a/a.md", "the text, repaired")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over after the repair")
	stands(t, x, "repaired and not logged", wstate.GateOpen, "gate-1", "not logged: name the unit; spell the title right")

	end(t, x, tree, "gate-1", "ch1/gate/r.md", review+"Fix: name the unit. Done: a.md:1\n- Fix: spell the title right\n")
	stands(t, x, "logged in part", wstate.GateOpen, "gate-1", "not logged: spell the title right")
	if st, _ := ReadStatus(x); len(st.HandIn) != 0 {
		t.Errorf("one fix has no answer, and the gate goes to the person: %v", st.HandIn)
	}
	end(t, x, tree, "gate-1", "ch1/gate/r.md", review+"Fix: name the unit. Done: a.md:1\n- Fix: spell the title right. Not done: it is a quotation\n")
	stands(t, x, "logged", wstate.GateOpen, "2.1", "")
	bless(t, x, "gate-1")
	stands(t, x, "blessed", wstate.GatePassed, "2.1", "")

	end(t, x, tree, "1.1", "ch1/a/a.md", "a late change")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
	stands(t, x, "a late change", wstate.GateOpen, "gate-1", "a reviewer with a fresh context writes a new one")
}

// serves: F61.d
// No process of a project takes the review and the bless away from a gate: SE reads none with a gate that asks for no verdict, before
// and after its commit.
func TestNoProcessTakesTheVerdictAway(t *testing.T) {
	for what, holds := range map[string]string{"the verdict taken out": `, holds: [{in: "ch1/gate/"}]`, "no holds": "", "another file": `, holds: [{in: "ch1/a/", verdict: true}]`} {
		x, tree, g := chapter(t, "Verdict: failed, by the reviewer")
		if err := tree.Seed(fivesteps.Path, []byte(strings.Replace(gated, `, holds: [{in: "ch1/gate/", verdict: true}]`, holds, 1))); err != nil {
			t.Fatal(err)
		}
		for _, when := range []string{"as written", "committed"} {
			if st, err := ReadStatus(x); err == nil || !strings.Contains(err.Error(), "gate-1 is a gate and asks for no verdict") || st.Gate["gate-1"] == wstate.GatePassed {
				t.Errorf("%s, %s: the gate is %q, %v", what, when, st.Gate["gate-1"], err)
			}
			if _, err := g.Commit("process", nil, []string{fivesteps.Path}); when == "as written" && err != nil {
				t.Fatal(err)
			}
		}
	}
}

// serves: F37.e
// A checkpoint that says that SE's checks were enough lets the bless stand; with none it blesses nothing.
func TestChecksLetTheBlessStand(t *testing.T) {
	for _, blessed := range []bool{true, false} {
		x, tree, _ := chapter(t, "Verdict: passed, by the reviewer")
		if blessed {
			bless(t, x, "gate-1")
		}
		end(t, x, tree, "1.1", "ch1/a/a.md", "another layout")
		end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
		model, err := Model(x.Files, x.VCS)
		if err != nil {
			t.Fatal(err)
		}
		if line, no := (Late{Gate: model[2], Review: Review{Size: SizeTools, Why: "nothing was touched"}}).Carry(x, model); no != nil || line != "gate-1: no new review, nothing was touched" {
			t.Fatal(line, no)
		}
		if blessed {
			stands(t, x, "checked after the bless", wstate.GatePassed, "2.1", "")
		} else {
			stands(t, x, "checked with no bless", wstate.GateOpen, "2.1", "")
		}
	}
}

// squash ends the work on the branch as GitHub does with a squash: one commit on main, with the message of the flow tool. With
// step the bless is of that step, else of a card with no step.
func squash(t *testing.T, x sio.IO, tree *files.Fake, g *vcs.Fake, branch, step string, paths ...string) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	bless, err := outputs.Blessed(g, step)
	must(err)
	if step == "" {
		bless = bless[:2]
	}
	own, _, err := g.Trailed("main.."+branch, vc.TrailerStep)
	must(err)
	text := map[string][]byte{}
	for _, p := range paths {
		text[p], err = tree.Read(p)
		must(err)
	}
	must(g.Checkout("main"))
	for p, b := range text {
		must(tree.Seed(p, b))
	}
	_, err = g.Commit("Merge "+branch, outputs.Squashed(own, bless), paths)
	must(err)
	must(g.CheckoutNew("after-" + branch))
}

// serves: F61.d
// A squash has no commit of the branch: its message says which steps were done and which evidence was blessed.
func TestTheBlessOutlivesASquash(t *testing.T) {
	x, tree, g := chapter(t, "Verdict: passed, by the reviewer")
	all := []string{"ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path}
	squash(t, x, tree, g, "work", "gate-1", all...)
	stands(t, x, "squashed", wstate.GatePassed, "2.1", "")
	if st, _ := ReadStatus(x); st.Blessed["gate-1"].By != "kim" || len(st.Open) > 0 {
		t.Errorf("%+v, open %v", st.Blessed["gate-1"], st.Open)
	}
	squashed, err := g.Tip("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	// A card whose branch began on the branch of the gate brings the same checkpoints again.
	if err := g.Checkout("work"); err != nil {
		t.Fatal(err)
	}
	again, _, err := g.Trailed("work", vc.TrailerStep)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Checkout("after-work"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CommitEmpty("Merge work/other", outputs.Squashed(again, sio.Trailers{{Key: vc.TrailerIssue, Value: "o/r#8"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-23T21:08:00Z"}})); err != nil {
		t.Fatal(err)
	}
	stands(t, x, "the same checkpoints again", wstate.GatePassed, "2.1", "")
	// A card changes the chapter, SE's checks are enough, and its branch is squashed too.
	end(t, x, tree, "1.1", "ch1/a/a.md", "another layout")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over with another layout")
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	if _, no := (Late{Gate: model[2], Review: Review{Size: SizeTools, Why: "nothing was touched"}}).Carry(x, model); no != nil {
		t.Fatal(no)
	}
	stands(t, x, "checked on the branch", wstate.GatePassed, "2.1", "")
	own, _, err := g.Trailed("after-work", vc.TrailerStep)
	if err != nil {
		t.Fatal(err)
	}
	own = own[:3] // of the card: the checkpoints of 1.1, 1.2 and the gate
	if !strings.Contains(own[0].Trailers.Get(wstate.TrailerReview), "nothing was touched") {
		t.Fatalf("the newest is %v", own[0].Trailers)
	}
	keep := map[string][]byte{}
	for _, p := range all[:2] {
		if keep[p], err = tree.Read(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Checkout(squashed); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("card"); err != nil {
		t.Fatal(err)
	}
	for p, b := range keep {
		_ = tree.Seed(p, b)
	}
	if _, err := g.Commit("Merge work/late", outputs.Squashed(own, sio.Trailers{{Key: vc.TrailerIssue, Value: "o/r#9"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-24T21:08:00Z"}}), all[:2]); err != nil {
		t.Fatal(err)
	}
	stands(t, x, "a late change, squashed", wstate.GatePassed, "2.1", "")
	// The evidence changes: the bless is of the old one.
	end(t, x, tree, "1.1", "ch1/a/a.md", "another text")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
	stands(t, x, "changed after the squash", wstate.GateOpen, "gate-1", "older than the gate preparation")
}

// serves: F61.d
// A squash blesses only what it names: a card that brings a gate in blesses no gate, and a text that changed on the branch after
// its checkpoint is not the one that the checkpoint was made for.
func TestASquashBlessesOnlyItsEvidence(t *testing.T) {
	x, tree, g := chapter(t, "Verdict: passed, by the reviewer")
	squash(t, x, tree, g, "work", "", "ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path)
	stands(t, x, "a card with no step", wstate.GateOpen, "2.1", "")

	x, tree, g = chapter(t, "Verdict: passed with fixes, by the reviewer\nFix: name the unit")
	if err := tree.Seed("ch1/gate/r.md", []byte("The review.\n\n## Open points\n\nnone\n\nVerdict: passed, by nobody\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Commit("by hand", nil, []string{"ch1/gate/r.md"}); err != nil {
		t.Fatal(err)
	}
	squash(t, x, tree, g, "work", "gate-1", "ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path)
	stands(t, x, "a report that changed after its checkpoint", wstate.GateOpen, "gate-1", "")
	if st, _ := ReadStatus(x); len(st.HandIn) > 0 || len(st.Changed["gate-1"]) == 0 {
		t.Errorf("to hand in %v, changed %v", st.HandIn, st.Changed)
	}
}

// serves: F61.f, F61.d
// Two small reviews, one after the other, keep the yes also when the flow tool squashes their branch. When the commit with the yes is gone,
// the person is asked, and no new review.
func TestTheYesAfterSmallReviewsOutlivesASquash(t *testing.T) {
	x, tree, g := chapter(t, "Verdict: passed, by the reviewer")
	all := []string{"ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path}
	squash(t, x, tree, g, "work", "gate-1", all...)
	small := func(n string) Late {
		t.Helper()
		model, err := Model(x.Files, x.VCS)
		if err != nil {
			t.Fatal(err)
		}
		base, ok, err := Base(x.VCS, model[2])
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		end(t, x, tree, "1.1", "ch1/a/a.md", "the text of the chapter, "+n)
		end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over, "+n)
		report := "The review " + n + ".\n\n## " + Review{Base: base, To: tipOf(t, x)}.Part() + "\n\nNo finding on this.\n\n## Open points\n\nnone\n\nVerdict: passed, by another reviewer\n"
		l, ok, err := StandsAfter(x, model, model[2], func(sio.IO) ([]Item, error) { return nil, nil }, report)
		if err != nil || !ok {
			t.Fatalf("%s: %+v %v %v", n, l, ok, err)
		}
		if err := tree.Seed("ch1/gate/r.md", []byte(report)); err != nil {
			t.Fatal(err)
		}
		if a := CommitStep(x, "gate-1", l); a.Kind != cli.Done {
			t.Fatalf("%s: %+v", n, a)
		}
		stands(t, x, n, wstate.GatePassed, "2.1", "")
		return l
	}
	first, second := small("one"), small("two")
	if first.Since != second.Since {
		t.Errorf("the second is measured from the yes too: %q, %q", first.Since, second.Since)
	}
	squash(t, x, tree, g, "after-work", "", all[:3]...)
	stands(t, x, "squashed", wstate.GatePassed, "2.1", "")
	if st, _ := ReadStatus(x); st.Blessed["gate-1"].By != "kim" {
		t.Errorf("whose yes: %+v", st.Blessed["gate-1"])
	}

	second.Since = strings.Repeat("0", len(second.Since)) // as after a rebase
	end(t, x, tree, "1.1", "ch1/a/a.md", "the text of the chapter, three")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over, three")
	_ = tree.Seed("ch1/gate/r.md", []byte("The review three.\n\n## Open points\n\nnone\n\nVerdict: passed, by another reviewer\n"))
	if a := CommitStep(x, "gate-1", second); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	stands(t, x, "the yes is gone", wstate.GateOpen, "2.1", "")
	if st, _ := ReadStatus(x); !slices.Equal(st.HandIn, []string{"gate-1"}) {
		t.Errorf("for the person: %v, waits %v", st.HandIn, st.Waits)
	}
}

// tipOf gives the newest commit.
func tipOf(t *testing.T, x sio.IO) string {
	t.Helper()
	c, err := x.VCS.Head("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return c.ID
}

// serves: F61.f, F61.d
// The checks of SE carry on what was said last, and name it: so a squash of the card, which keeps only the newest checkpoint of the gate, neither
// loses a yes nor hides a review that the person never answered.
func TestAChecksOnlyCheckpointNamesWhatItCarries(t *testing.T) {
	all := []string{"ch1/a/a.md", "ch1/gate-prep/p.md", "ch1/gate/r.md", fivesteps.Path}
	const word = "\n\n## Open points\n\nnone\n\nVerdict: "
	for name, whole := range map[string]bool{"a small review": false, "a failed review, and a whole one": true, "the same, in the words of the old report": true} {
		x, tree, g := chapter(t, "Verdict: passed, by the reviewer")
		second := []byte("The second." + word + "passed, by Rae\n")
		if strings.HasPrefix(name, "the same") {
			second, _ = tree.Read("ch1/gate/r.md")
		}
		squash(t, x, tree, g, "work", "gate-1", all...)
		model, err := Model(x.Files, x.VCS)
		if err != nil {
			t.Fatal(err)
		}
		gate, items := model[2], func(sio.IO) ([]Item, error) { return nil, nil }
		change := func(text string) {
			end(t, x, tree, "1.1", "ch1/a/a.md", text)
			end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over: "+text)
		}
		change("one")
		if whole {
			end(t, x, tree, "gate-1", "ch1/gate/r.md", "The first."+word+"failed, by Rae\n")
			change("two")
			end(t, x, tree, "gate-1", "ch1/gate/r.md", string(second))
		} else {
			r, ok, err := ReviewOf(x, model, gate, items)
			if err != nil || !ok {
				t.Fatal(ok, err)
			}
			report := "The first.\n\n## " + r.Part() + "\n\nNo finding on this." + word + "passed, by Rae\n"
			l, ok, err := StandsAfter(x, model, gate, items, report)
			if err != nil || !ok {
				t.Fatal(ok, err)
			}
			_ = tree.Seed("ch1/gate/r.md", []byte(report))
			if a := CommitStep(x, "gate-1", l); a.Kind != cli.Done {
				t.Fatal(a)
			}
		}
		change("another layout")
		if _, no := (Late{Gate: gate, Review: Review{Size: SizeTools, Why: "nothing was touched"}}).Carry(x, model); no != nil {
			t.Fatal(no)
		}
		want := wstate.GatePassed
		if whole {
			want = wstate.GateOpen
		}
		stands(t, x, name, want, "2.1", "")
		squash(t, x, tree, g, "after-work", "", all[:3]...)
		stands(t, x, name+", squashed", want, "2.1", "")
		if _, ok, err := ReviewOf(x, model, gate, items); err != nil || ok == whole { // the review that was carried on is gone: the whole chapter
			t.Errorf("%s: a next change gets a small review: %v, %v", name, ok, err)
		}
	}
}

// serves: F61.f
// A squash by hand brings a report that no checkpoint names: nobody knows what it says of the change, so the whole chapter is reviewed.
func TestAReportThatNoCheckpointNames(t *testing.T) {
	x, tree, g := chapter(t, "Verdict: passed, by the reviewer")
	bless(t, x, "gate-1")
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	items := func(sio.IO) ([]Item, error) { return nil, nil }
	if _, ok, err := ReviewOf(x, model, model[2], items); err != nil || !ok {
		t.Fatal(ok, err)
	}
	_ = tree.Seed("ch1/gate/r.md", []byte("Another review, squashed by hand.\n\n## Open points\n\nnone\n\nVerdict: passed, by Rae\n"))
	if _, err := g.Commit("Squash of a card (#7)", nil, []string{"ch1/gate/r.md"}); err != nil {
		t.Fatal(err)
	}
	if r, ok, err := ReviewOf(x, model, model[2], items); err != nil || ok {
		t.Errorf("a small review from %q, %v", r.Base, err)
	}
}
