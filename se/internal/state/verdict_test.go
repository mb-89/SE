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
	if _, err := x.VCS.CommitEmpty("Merge work/"+step, outputs.Blessed(step)); err != nil {
		t.Fatal(err)
	}
}

// serves: F61.d
// The line in a report passes no gate, whoever wrote it: the bless of its issue does, and not that of another step.
func TestALineInTheReportPassesNoGate(t *testing.T) {
	x, _, _ := chapter(t, "Verdict: passed, by Kim")
	stands(t, x, "a report that says passed", wstate.GateOpen, "gate-1", "waits for the bless of its issue")
	if st, _ := ReadStatus(x); !slices.Equal(st.HandIn, []string{"gate-1"}) {
		t.Errorf("to hand in: %v", st.HandIn)
	}
	bless(t, x, "1.1")
	stands(t, x, "the bless of another step", wstate.GateOpen, "gate-1", "waits for the bless of its issue")
	bless(t, x, "gate-1")
	stands(t, x, "blessed", wstate.GatePassed, "2.1", "")
	if st, _ := ReadStatus(x); st.Blessed["gate-1"].By != "kim" || st.Blessed["gate-1"].Issue != "o/r#7" || len(st.HandIn) != 0 {
		t.Errorf("%+v, to hand in: %v", st.Blessed["gate-1"], st.HandIn)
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
		stands(t, x, "the second report", wstate.GateOpen, "gate-1", "waits for the bless of its issue")
		bless(t, x, "gate-1")
		stands(t, x, "blessed again", wstate.GatePassed, "2.1", "")
	}
}

// serves: F61.d
// What the reviewer finds is repaired before the person sees the gate, twice in a row too.
func TestARepairComesBeforeThePerson(t *testing.T) {
	for line, says := range map[string]string{
		"Verdict: failed, by the reviewer": "the reviewer says failed: repair the chapter",
		"Verdict: passed with fixes, by the reviewer\nFix: name the unit\n- Fix: spell the title right": "passed with fixes; name the unit; spell the title right: repair",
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
			stands(t, x, "checked with no bless", wstate.GateOpen, "gate-1", "waits for the bless of its issue")
		}
	}
}
