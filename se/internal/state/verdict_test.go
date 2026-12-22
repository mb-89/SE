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
	x.Identity = g
	if err := g.SetIdentity("Kim", "kim@example.com"); err != nil {
		t.Fatal(err)
	}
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

// F61.d: the line in a report is a proposal, whoever wrote it, and no gate passes by it.
func TestALineInTheReportPassesNoGate(t *testing.T) {
	x, _, _ := chapter(t, "Verdict: passed, by Kim")
	stands(t, x, "a report that says passed", wstate.GateOpen, "gate-1", "waits for the verdict of the person; the reviewer proposes: passed")
}

// F61.a: the person judges only what the preparation handed over. With no preparation, or one that a change of the chapter
// overtook, the gate takes no verdict, and SE says which step comes first.
func TestNoVerdictBeforeThePreparation(t *testing.T) {
	for name, spoil := range map[string]func(x sio.IO, tree *files.Fake){
		"a change after the report": func(x sio.IO, tree *files.Fake) { end(t, x, tree, "1.1", "ch1/a/a.md", "another text") },
		"a change that is not committed": func(x sio.IO, tree *files.Fake) {
			_ = tree.Seed("ch1/gate-prep/p.md", []byte("handed over in other words"))
		},
	} {
		x, tree, _ := chapter(t, "Verdict: passed, by the reviewer")
		spoil(x, tree)
		if a := Verdict(x, "gate-1", "passed", nil, nil); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "1.2 is not done") {
			t.Errorf("%s: %+v", name, a)
		}
		if st, err := ReadStatus(x); err != nil || len(st.Judge) != 0 || st.Waits["gate-1"] != "1.2 is not done" {
			t.Errorf("%s: %v waits %q; %v", name, st.Judge, st.Waits["gate-1"], err)
		}
	}
}

// F61.d: each of the three verdicts to its end, with the second gate after a failed one.
func TestThreeVerdicts(t *testing.T) {
	x, tree, _ := chapter(t, "Verdict: passed, by the reviewer")
	if a := Verdict(x, "gate-1", "passed", nil, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "gate-1: passed, by Kim") {
		t.Fatalf("%+v", a)
	}
	stands(t, x, "passed", wstate.GatePassed, "2.1", "")
	end(t, x, tree, "1.1", "ch1/a/a.md", "another text") // a later change opens it again
	stands(t, x, "changed after the verdict", wstate.GateNotReady, "1.2", "")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over once more")
	stands(t, x, "handed over again", wstate.GateOpen, "gate-1", "older than the gate preparation")

	x, tree, _ = chapter(t, "Verdict: failed, by the reviewer")
	if a := Verdict(x, "gate-1", "failed", nil, nil); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	stands(t, x, "failed", wstate.GateFailed, "1.2", "repair the chapter")
	end(t, x, tree, "1.1", "ch1/a/a.md", "the repaired text")
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "handed over after the repair")
	stands(t, x, "repaired", wstate.GateOpen, "gate-1", "older than the gate preparation")
	end(t, x, tree, "gate-1", "ch1/gate/r.md", "The second review.\n\n## Open points\n\nnone\n\nVerdict: passed, by the reviewer\n")
	stands(t, x, "the second report", wstate.GateOpen, "gate-1", "proposes: passed")
	if a := Verdict(x, "gate-1", "passed", nil, nil); a.Kind != cli.Done {
		t.Fatalf("the second verdict: %+v", a)
	}
	stands(t, x, "the second verdict", wstate.GatePassed, "2.1", "")

	x, tree, g := chapter(t, "Verdict: passed with fixes, by the reviewer\nFix: name the unit in ch1/a/a.md\n- Fix: spell the title right")
	if a := Verdict(x, "gate-1", "passed with fixes", []string{"name the unit in ch1/a/a.md", "spell the title right"}, nil); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	stands(t, x, "passed with fixes", wstate.GatePassed, "1.2", "name the unit in ch1/a/a.md; spell the title right")
	own, _ := g.Head("HEAD")
	end(t, x, tree, "1.1", "ch1/a/a.md", "the text with its unit")
	_ = tree.Seed("ch1/gate-prep/p.md", []byte("Done: name the unit in `ch1/a/a.md`, in line 1."))
	if a := CommitStep(x, "1.2"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "spell the title right") || strings.Contains(a.Note.Cause, "name the unit") {
		t.Fatalf("a fix is not named: %+v", a)
	}
	end(t, x, tree, "1.2", "ch1/gate-prep/p.md", "Done: name the unit in `ch1/a/a.md`, in line 1. Spell the title right: in line 2.")
	stands(t, x, "the fixes are made", wstate.GatePassed, "2.1", "")
	if c, _ := g.Head("HEAD"); c.Trailers.Get(wstate.TrailerOf) != own.ID || c.Trailers.Get(wstate.TrailerVerdict) != "passed with fixes, by Kim" {
		t.Errorf("the commit that lets the verdict stand: %+v; want it to name %s", c, own.ID)
	}
}

// Q9.b: the record holds who and when, from Git and its clock, and each fix.
func TestVerdictHoldsWhoAndWhen(t *testing.T) {
	x, _, g := chapter(t, "Verdict: passed with fixes, by Robin\nFix: one\nFix: two words")
	if a := Verdict(x, "gate-1", "passed with fixes", []string{"one", "two words"}, nil); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	st, err := ReadStatus(x)
	head, _ := g.Head("HEAD")
	v := st.Verdicts["gate-1"]
	if err != nil || v.By != "Kim" || v.Word != "passed with fixes" || !v.At.Equal(head.Date) || v.At.IsZero() || !slices.Equal(v.Fixes, []string{"one", "two words"}) {
		t.Errorf("%+v %v; want Kim, at %v, with two fixes", v, err, head.Date)
	}
}

// Each refusal writes nothing: a word that is no verdict, a second verdict, no fix named, no name in Git, a gate that is
// not open and a step that is no gate.
func TestVerdictIsRefused(t *testing.T) {
	refused := func(what string, x sio.IO, g *vcs.Fake, cause, gate, word string, fixes ...string) {
		t.Helper()
		was, _ := g.Head("HEAD")
		a := Verdict(x, gate, word, fixes, nil)
		if now, _ := g.Head("HEAD"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, cause) || a.Note.Remedy == "" || now.ID != was.ID {
			t.Errorf("%s: %+v; want refused with %q and no commit", what, a, cause)
		}
	}
	x, tree, g := chapter(t, "Verdict: passed, by the reviewer")
	refused("another word", x, g, "no verdict fine", "gate-1", "fine")
	refused("no fix", x, g, "names no fix", "gate-1", "passed with fixes", " ")
	refused("no gate", x, g, "no gate with a verdict", "1.1", "passed")
	if err := g.SetIdentity("", ""); err != nil {
		t.Fatal(err)
	}
	refused("no name", x, g, "Git has no name", "gate-1", "passed")
	_ = g.SetIdentity("Kim", "kim@example.com")
	if a := Verdict(x, "gate-1", "passed", nil, nil); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	refused("a second one", x, g, "has its verdict: passed, by Kim", "gate-1", "failed")
	_ = tree.Seed("ch1/a/a.md", []byte("changed"))
	refused("while the chapter changes", x, g, "", "gate-1", "failed")
}

// F4.b: the verdict goes to the remote; with no remote it stands, and SE warns.
func TestVerdictPushes(t *testing.T) {
	x, _, _ := chapter(t, "Verdict: passed, by the reviewer")
	if a := Verdict(x, "gate-1", "passed", nil, nil); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "remote") {
		t.Errorf("no remote: %+v", a)
	}
	x, _, g := chapter(t, "Verdict: passed, by the reviewer")
	g.InitBare("/r/origin.git")
	if err := g.AddRemote("origin", "/r/origin.git"); err != nil {
		t.Fatal(err)
	}
	if err := g.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	a := Verdict(x, "gate-1", "passed", nil, nil)
	head, _ := g.Head("HEAD")
	if far, err := g.Head("refs/remotes/origin/work"); a.Kind != cli.Done || len(a.Warnings) > 0 || err != nil || far.ID != head.ID {
		t.Errorf("%+v; the remote has %s %v, want %s", a, far.ID, err, head.ID)
	}
}
