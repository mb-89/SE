package state

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
)

// E2 behaviour 13 (F5): a clear writes the handover note (handover/1) and commits it alone, with SE-Version and no
// SE-Step: the open step stays open, its files uncommitted. The same note again commits nothing; another end of a
// session writes nothing.
func TestClearWritesAndCommitsTheHandover(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	if a := End(x, sio.Event{Kind: "session-end", Args: "logout"}); a.Kind != cli.Done || a.Result != "" {
		t.Fatalf("logout: %+v", a)
	}
	if _, err := tree.Read(handoverPath); err == nil {
		t.Fatal("logout wrote a handover")
	}
	a := End(x, sio.Event{Kind: "session-end", Args: "clear"})
	if a.Kind != cli.Done || a.Result != "handover written: docs/handover.md and committed" {
		t.Fatalf("clear: %+v", a)
	}
	b, _ := tree.Read(handoverPath)
	want := "---\nformat: handover/1\n---\n\nOpen step: kickoff (changed: ch6/goals.md).\nDone: none.\nNext: kickoff.\n"
	if string(b) != want {
		t.Fatalf("note %q", b)
	}
	log, _ := g.Log("HEAD")
	if c := log[0]; c.Trailers.Get("SE-Version") != Version || c.Trailers.Get("SE-Step") != "" || !slices.Equal(c.Files, []string{handoverPath}) {
		t.Fatalf("commit %+v", c)
	}
	if st, _ := ReadStatus(x); !slices.Equal(st.Open, []string{"kickoff"}) {
		t.Fatalf("the open step after the handover: %+v", st)
	}
	if a := Handover(x); a.Kind != cli.Done || a.Result != "handover written: docs/handover.md" {
		t.Fatalf("the same note: %+v", a)
	}
}

// C02 error 4: on the default branch the note is written and stays uncommitted, with a warning.
func TestHandoverOnTheDefaultBranch(t *testing.T) {
	x, tree, g := project(t, "main")
	a := Handover(x)
	if a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "main is the default branch") {
		t.Fatalf("%+v", a)
	}
	if _, err := tree.Read(handoverPath); err != nil {
		t.Fatal(err)
	}
	if log, _ := g.Log("HEAD"); len(log) != 1 {
		t.Fatalf("committed: %+v", log[0])
	}
}

// F6: the session start passes the last handover on, without its front matter; a note in another format is a
// warning, and the start goes on.
func TestStartPassesTheHandoverOn(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(handoverPath, []byte("---\nformat: handover/1\n---\n\nOpen step: none.\nNext: 6.1.\n"))
	a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude"})
	if a.Kind != cli.Done || !strings.Contains(a.Result, "\nlast handover (docs/handover.md):\nOpen step: none.\nNext: 6.1.\n") {
		t.Fatalf("%+v", a)
	}
	_ = tree.Seed(handoverPath, []byte("Next: 6.1.\n"))
	a = Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude"})
	if a.Kind != cli.Done || strings.Contains(a.Result, "Next: 6.1") || !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool {
		return strings.Contains(n.Cause, "cannot read the last handover") && strings.Contains(n.Cause, "no format line")
	}) {
		t.Fatalf("no format line: %+v", a)
	}
}

// Finding 54 of the prose review: a note that says only what the state line says is left out of the session start.
func TestStartLeavesOutAHandoverThatRepeatsTheState(t *testing.T) {
	x, tree, _ := project(t, "work")
	st, err := ReadStatus(x)
	if err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed(handoverPath, []byte(handoverText(st)))
	a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude"})
	if a.Kind != cli.Done || strings.Contains(a.Result, "last handover") || !strings.Contains(a.Result, "next: kickoff") {
		t.Fatalf("%+v", a)
	}
}

// C42 use 2: the gates are the steps with gate = true, in model order.
func TestGates(t *testing.T) {
	model := []Step{{ID: "G1", Gate: true}, {ID: "S1"}, {ID: "G2", Gate: true}}
	if got := Gates(model); !slices.Equal(got, []string{"G1", "G2"}) {
		t.Fatalf("%v", got)
	}
	if got := Gates(nil); got == nil || len(got) != 0 {
		t.Fatalf("no gates: %#v", got)
	}
}

// C26: the checkpoint of a gate is pushed when a remote exists; a refused push leaves it local with a warning, and
// se state says "not pushed". The checkpoint of a step that is no gate is not pushed.
func TestGateCheckpointPushes(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed(modelPath, []byte("format = \"process/1\"\n[[step]]\nid = \"S1\"\nowns = [\"s/\"]\n[[step]]\nid = \"G1\"\nowns = [\"g/\"]\ngate = true\n"))
	if _, err := g.CommitAll("model", false); err != nil {
		t.Fatal(err)
	}
	bare := g.InitBare("/remote.git")
	if err := g.AddRemote("origin", "/remote.git"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("s/a.md", []byte("a\n"))
	if a := Checkpoint(x, []string{"--step", "S1"}); a.Kind != cli.Done || strings.Contains(a.Result, "pushed") || len(bare.Refs) != 0 {
		t.Fatalf("no gate: %+v %v", a, bare.Refs)
	}
	_ = tree.Seed("g/a.md", []byte("a\n"))
	if a := Checkpoint(x, []string{"--step", "G1"}); a.Kind != cli.Done || !strings.HasSuffix(a.Result, "; pushed to origin") || bare.Refs["work"] == "" {
		t.Fatalf("gate: %+v %v", a, bare.Refs)
	}
	if st, _ := ReadStatus(x); st.Local != "" {
		t.Fatalf("pushed, yet %q", st.Local)
	}
	bare.Refuse("no pushes today")
	_ = tree.Seed("g/b.md", []byte("b\n"))
	a := Checkpoint(x, []string{"--step", "G1"})
	if a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "not pushed: the checkpoint stays local (remote: no pushes today)") {
		t.Fatalf("refused: %+v", a)
	}
	if st, _ := ReadStatus(x); !strings.HasPrefix(st.Local, "not pushed") {
		t.Fatalf("refused, yet %q", st.Local)
	}
}
