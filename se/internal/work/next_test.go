package work

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/work/state"
)

// rig is a work branch with the steps 3.1, 3.2 (reads 3.1) and 3.3 (reads 3.2), each owning <id>.md.
type rig struct {
	t     *testing.T
	tree  *files.Fake
	g     *vcs.Fake
	steps []state.Step
}

func newRig(t *testing.T) *rig {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("README.md", []byte("# rig\n"))
	_ = tree.Seed("se.yaml", []byte("# an SE project (DEC-U13)\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	return &rig{t, tree, g, []state.Step{
		{ID: "3.1", Owns: []string{"3.1.md"}, DefHash: "d1"},
		{ID: "3.2", Inputs: []string{"3.1"}, Owns: []string{"3.2.md"}, DefHash: "d2"},
		{ID: "3.3", Inputs: []string{"3.2"}, Owns: []string{"3.3.md"}, DefHash: "d3"},
	}}
}

// checkpoint writes the step's output and commits it with the trailers of se checkpoint.
func (r *rig) checkpoint(id, text string) {
	r.t.Helper()
	_ = r.tree.Seed(id+".md", []byte(text))
	i := slices.IndexFunc(r.steps, func(s state.Step) bool { return s.ID == id })
	_, hash, err := state.InputHash(r.steps, r.steps[i], r.tree)
	if err != nil {
		r.t.Fatal(err)
	}
	tr := sio.Trailers{{Key: "SE-Step", Value: id}, {Key: "SE-Version", Value: "0.0.0"}, {Key: "SE-Inputs", Value: hash}}
	if _, err := r.g.Commit("step "+id, tr, []string{id + ".md"}); err != nil {
		r.t.Fatal(err)
	}
}

// all checkpoints every step: every step is green.
func (r *rig) all() {
	for _, s := range r.steps {
		r.checkpoint(s.ID, "# "+s.ID+"\n")
	}
}

func (r *rig) answer() Answer {
	r.t.Helper()
	st, err := state.Read(r.steps, r.g, r.tree)
	if err != nil {
		r.t.Fatal(err)
	}
	return Next(st, r.steps)
}

// N-T2 (F7.a): a changed step 3.1 is the next step; 3.2 and 3.3 wait until it is green.
func TestTheEarliestOutOfDateStep(t *testing.T) {
	r := newRig(t)
	r.all()
	_ = r.tree.Seed("3.1.md", []byte("# 3.1 changed\n"))
	a := r.answer()
	want := "next: 3.1: out of date (changed: 3.1.md)\n3.1: write 3.1.md, then se 3.1\nthen: 3.2 3.3 wait until 3.1 is green"
	if got := a.Text(); got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

// N-T2: a step with no checkpoint says so; its readers are unknown.
func TestAStepNotDoneYet(t *testing.T) {
	r := newRig(t)
	r.checkpoint("3.1", "# 3.1\n")
	a := r.answer()
	if a.Next != "3.2" || a.Reason != "no checkpoint yet" || !slices.Equal(a.Then, []string{"3.3"}) {
		t.Fatalf("answer %+v", a)
	}
}

// N-T3: every step green gives done.
func TestDone(t *testing.T) {
	r := newRig(t)
	r.all()
	if got := r.answer().Text(); got != "done: every step is green" {
		t.Fatalf("text = %q", got)
	}
}

// N-T4 (F7.f): a checkpoint for a step the process does not know is named; there is no next step.
func TestAStrangeCheckpointIsNamed(t *testing.T) {
	r := newRig(t)
	r.all()
	_ = r.tree.Seed("9.9.md", []byte("x\n"))
	tr := sio.Trailers{{Key: "SE-Step", Value: "9.9"}, {Key: "SE-Version", Value: "0.0.0"}}
	if _, err := r.g.Commit("step 9.9", tr, []string{"9.9.md"}); err != nil {
		t.Fatal(err)
	}
	broken(t, r.answer(), "9.9")
}

// N-T4: a cycle in the inputs is named.
func TestACycleIsNamed(t *testing.T) {
	r := newRig(t)
	r.steps[0].Inputs = []string{"3.3"}
	broken(t, Next(state.States{}, r.steps), "3.1 -> 3.3 -> 3.2 -> 3.1")
}

// N-T4: an input that names no step is named.
func TestAMissingInputIsNamed(t *testing.T) {
	r := newRig(t)
	r.steps[2].Inputs = []string{"3.7"}
	broken(t, Next(state.States{}, r.steps), "3.7")
}

// broken checks that the answer is broken, names what, gives a remedy and no next step.
func broken(t *testing.T, a Answer, what string) {
	t.Helper()
	text := a.Text()
	if len(a.Broken) == 0 || !strings.HasPrefix(text, "broken: ") || !strings.Contains(text, what) ||
		!strings.Contains(text, "\nremedy: ") || strings.Contains(text, "next:") || a.Next != "" || a.Done {
		t.Fatalf("want a broken answer that names %s, got %+v:\n%s", what, a, text)
	}
}

// flowLine is the first line of se next in a project that se-flow manages.
const flowLine = "flow: se-flow has the next step of this project: to go on with it, call the tool how of the server flow (mcp__flow__how) with role dispatcher"

// In a project that se-flow manages the flow has the next step: se next says it first, in one sentence, and names the step
// of SE after it, and no handover. What SE has to say comes after it, and only when it is there: a conflict, a broken state. A
// session with a role in the flow is not called back to the dispatcher.
func TestTheFlowHasTheNextStep(t *testing.T) {
	flow := func(x *bus) { _ = x.tree.Seed(state.FlowTool, []byte("the tool")) }
	text := func(x *bus) string {
		t.Helper()
		x.resolved()
		x.start()
		return next(t, x)
	}
	calm := newBus(t, newRig(t))
	flow(calm)
	_ = calm.tree.Seed(HandoverPath, []byte("---\nformat: handover/1\n---\n\nNext: 3.1.\n"))
	got := text(calm)
	if first, _, _ := strings.Cut(got, "\n"); first != flowLine {
		t.Errorf("se next says %q first; want %q", first, flowLine)
	}
	for _, not := range []string{"next: ", "then: ", "Next: 3.1", "handover", "broken", "remedy"} {
		if strings.Contains(got, not) {
			t.Errorf("se next holds %q in a project of the flow: %q", not, got)
		}
	}
	if !strings.Contains(got, "a worker or an integrator of the flow goes on with its own role") {
		t.Errorf("se next calls each session to the dispatcher: %q", got)
	}

	if !strings.Contains(got, "\nthe step of SE that comes next, for the card of the flow that does it: 3.1 (") {
		t.Errorf("se next does not name the step of SE: %q", got)
	}

	torn := newBus(t, newRig(t))
	flow(torn)
	torn.all()
	_ = torn.tree.Seed("3.1.md", []byte("<<<<<<< ours\na\n=======\nb\n>>>>>>> theirs\n"))
	if got := text(torn); !strings.HasPrefix(got, flowLine+"\n") || !strings.Contains(got, "broken: ") || !strings.Contains(got, "3.1.md") {
		t.Errorf("se next with a conflict in a project of the flow: %q; want the flow first, then the conflict", got)
	}

	// SE did not read the steps yet: that is no broken state, and the flow does not wait for it.
	early := newBus(t, newRig(t))
	flow(early)
	early.start()
	if got := next(t, early); !strings.HasPrefix(got, flowLine) || strings.Contains(got, "broken") {
		t.Errorf("se next before the steps are known: %q; want the flow alone", got)
	}
}

// The step in work/state is what the status bar, the state after a compaction and the guidance of the step follow. The flow
// has the next step, so work/state names none, and says why.
func TestNoStepOfSEInAProjectOfTheFlow(t *testing.T) {
	for _, flow := range []bool{true, false} {
		x := newBus(t, newRig(t))
		if flow {
			_ = x.tree.Seed(state.FlowTool, []byte("the tool"))
		}
		x.resolved()
		x.start()
		v, err := x.shell.Read(state.Name)
		if err != nil || len(v.Messages) != 1 {
			t.Fatal(v, err)
		}
		vs := v.Messages[0].(*msg.State).Values
		if _, step := vs["step"]; step == flow || (vs["flow"] == true) != flow || (vs["out_of_date"] == nil) != flow || vs["steps"] == nil {
			t.Errorf("flow %v: work/state holds %v", flow, vs)
		}
	}
}

// next gives the text of one ask of next/get.
func next(t *testing.T, x *bus) string {
	t.Helper()
	ms, err := x.shell.Call(NextName, &msg.Request{Type: "request", V: msg.Version("request"), Kind: NextName, Actor: "agent", Args: map[string]any{}})
	if err != nil || len(ms) != 1 {
		t.Fatalf("next/get: %v %v", ms, err)
	}
	return ms[0].(*msg.Answer).Text
}
