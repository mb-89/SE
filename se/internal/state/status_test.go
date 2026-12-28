package state

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	wstate "se/internal/work/state"
)

// C03 use 1: runs of steps next to each other in one chapter are shown as ranges.
func TestStatusLines(t *testing.T) {
	st := Status{Done: strings.Fields("4.1 4.2 4.3 4.4 5.1 5.2 6.1 6.2"), Green: strings.Fields("4.1 4.2 4.3 4.4 5.1 5.2 6.1"),
		OutOfDate: []string{"6.2"}, Unknown: []string{"6.3"}}
	for _, id := range strings.Fields("4.1 4.2 4.3 4.4 5.1 5.2 6.1 notes 6.2 6.3") {
		st.Model = append(st.Model, Step{ID: id, Name: "S" + id})
	}
	st.Next = &st.Model[8]
	if got := st.Lines()[0]; got != "green: 4.1-4.4, 5.1-5.2, 6.1; out of date: 6.2; unknown: 6.3; next: 6.2 S6.2" {
		t.Fatalf("got %q", got)
	}
	st = Status{Model: st.Model, Green: []string{"4.1"}, Done: []string{"4.1"}}
	if got := st.Lines()[0]; got != "green: 4.1; next: none, the work is done" {
		t.Fatalf("got %q", got)
	}
}

// C42 uses 5 to 8: a step is green when the hash of its inputs equals the SE-Inputs of its checkpoint and its
// inputs are green; unknown when only an input is not green; out of date when the hash differs, it has no
// checkpoint, or its output changed after it. A repeatable step never blocks the order and is never proposed.
func TestStatusStates(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed(stepsFile, []byte("package model\n\nuses: {\n"+
		"\ta: #Step & {name: \"A\", owns: [\"a.md\"]}\n"+
		"\tn: #Step & {name: \"N\", owns: [\"n.md\"], repeatable: true}\n"+
		"\tb: #Step & {name: \"B\", inputs: [\"a\", \"n\"], owns: [\"b.md\"]}\n"+
		"\tc: #Step & {name: \"C\", inputs: [\"b\"], owns: [\"c.md\"]}\n}\n"))
	check := func(green, out, unknown, next string) {
		t.Helper()
		st, err := ReadStatus(x)
		if err != nil {
			t.Fatal(err)
		}
		n := "none"
		if st.Next != nil {
			n = st.Next.ID
		}
		if got := strings.Join([]string{strings.Join(st.Green, " "), strings.Join(st.OutOfDate, " "), strings.Join(st.Unknown, " "), n}, "|"); got != green+"|"+out+"|"+unknown+"|"+next {
			t.Fatalf("got %q", got)
		}
	}
	if _, err := g.CommitAll("model", false); err != nil {
		t.Fatal(err)
	}
	check("", "a b c", "", "a")
	for _, id := range []string{"a", "b", "c"} {
		_ = tree.Seed(id+".md", []byte("# "+id+"\n"))
		if a := CommitStep(x, id); a.Kind != cli.Done {
			t.Fatalf("%s: %+v", id, a)
		}
	}
	check("a b c", "", "", "none")
	if _, err := g.CommitEmpty("a by hand", sio.Trailers{{Key: "SE-Step", Value: "a"}}); err != nil {
		t.Fatal(err)
	}
	check("a b c", "", "", "none")             // a step with no inputs needs no SE-Inputs
	_ = tree.Seed("n.md", []byte("# notes\n")) // b reads the notes: out of date; c cannot tell
	check("a", "b", "c", "b")
	tree.Delete("n.md")
	_ = tree.Seed("a.md", []byte("# a changed\n")) // a open again: out of date, so is b; c cannot tell
	check("", "a b", "c", "a")
}

// Finding 12 of the wave 2 review (C42): a step is done when its checkpoint commit holds an owned path; se step
// done marks a step whose output is committed, not only on the disk.
func TestDoneNeedsTheOutputInTheCommit(t *testing.T) {
	x, tree, g := project(t, "work")
	for _, id := range []string{"kickoff", "6.2"} {
		if _, err := g.CommitEmpty("step "+id, sio.Trailers{{Key: "SE-Step", Value: id}}); err != nil {
			t.Fatal(err)
		}
	}
	if st, _ := ReadStatus(x); len(st.Done) > 0 {
		t.Fatalf("done with no output: %v", st.Done)
	}
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n")) // not committed
	if a := StepCmd(x, []string{"done", "kickoff", "--reason", "squashed"}); a.Kind != cli.Refusal {
		t.Fatalf("uncommitted output: %+v", a)
	}
	_ = tree.Seed("ch6/designs/e1.md", []byte("# E1\n"))
	if _, err := g.CommitAll("output", false); err != nil {
		t.Fatal(err)
	}
	if a := StepCmd(x, []string{"done", "kickoff", "--reason", "squashed"}); a.Kind != cli.Done {
		t.Fatalf("committed output: %+v", a)
	}
	if _, err := g.CommitEmpty("step 6.2 again", sio.Trailers{{Key: "SE-Step", Value: "6.2"}}); err != nil {
		t.Fatal(err)
	}
	if st, _ := ReadStatus(x); !slices.Equal(st.Done, []string{"kickoff", "6.2"}) {
		t.Fatalf("done: %v", st.Done)
	}
}

// In a project that se-flow manages the flow has the next step. The state says it first and names the step of SE after it; what it
// knows of the steps stays. The answer of a checkpoint, the state after a compaction and the handover say the same.
func TestTheFlowHasTheNextStep(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed(FlowTool, []byte("the tool"))
	if _, err := g.CommitAll("the flow", false); err != nil {
		t.Fatal(err)
	}
	st, err := ReadStatus(x)
	if err != nil {
		t.Fatal(err)
	}
	lines := st.Lines()
	if lines[0] != wstate.FlowNext || lines[1] != wstate.FlowRole || !strings.HasPrefix(lines[2], "no steps done; out of date: ") {
		t.Errorf("the state: %q", lines)
	}
	start := Start(x, Schema{}, sio.Event{Kind: "session-start", Dialect: "claude", Chat: "c1", Raw: []byte(`{"source":"compact"}`)})
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	step := CommitStep(x, "kickoff")
	Handover(x)
	note, _ := tree.Read(handoverPath)
	for what, text := range map[string]string{"the state": strings.Join(lines, "\n"), "the start after a compaction": start.Result,
		"the checkpoint": step.Result, "the handover": string(note)} {
		if strings.Contains(text, "next: ") || strings.Contains(text, "then se ") {
			t.Errorf("%s proposes a step of SE in a project of the flow: %q", what, text)
		}
		if what != "the handover" && strings.Count(text, wstate.FlowNext) != 1 {
			t.Errorf("%s does not say once that the flow has the next step: %q", what, text)
		}
	}
	if !strings.Contains(strings.Join(lines, "\n"), "for the card of the flow that does it: kickoff") || !strings.Contains(step.Result, "for the card of the flow that does it: 6.1 Interfaces") {
		t.Errorf("the step of SE behind the flow: %q, after its end %q", lines, step.Result)
	}
	if a := State(x, []string{"--json"}, nil); !strings.Contains(a.Result, `"next":""`) || !strings.Contains(a.Result, `"flow":true`) {
		t.Errorf("se state --json: %s", a.Result)
	}
}
