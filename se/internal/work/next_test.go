package work

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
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
	want := "next: 3.1: out of date (changed: 3.1.md)\nthen: 3.2 3.3 wait until 3.1 is green"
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
