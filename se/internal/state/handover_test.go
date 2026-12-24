package state

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files/fakefiles"
	"se/internal/keep"
)

// E2 behaviour 13 (F5), HND1 (the person's decision of 20 Dec): a clear writes the handover note (handover/1) to the
// local, git-ignored .se/handover.md and commits nothing: the head stays, the open step's files stay uncommitted. It
// names the commit it was written at. Another end of a session writes nothing.
func TestClearWritesTheHandoverLocally(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	before, _ := g.Head("HEAD")
	if a := End(x, sio.Event{Kind: "session-end", Args: "logout"}); a.Kind != cli.Done || a.Result != "" {
		t.Fatalf("logout: %+v", a)
	}
	if _, err := tree.Read(handoverPath); err == nil {
		t.Fatal("logout wrote a handover")
	}
	a := End(x, sio.Event{Kind: "session-end", Args: "clear"})
	if a.Kind != cli.Done || a.Result != "handover written: .se/handover.md (local, not committed)" {
		t.Fatalf("clear: %+v", a)
	}
	b, _ := tree.Read(handoverPath)
	want := "---\nformat: handover/1\nhead: " + before.ID + "\n---\n\nOpen step: kickoff (changed: ch6/goals.md).\nDone: none.\nNext: kickoff.\n"
	sum := sumOf("Open step: kickoff (changed: ch6/goals.md).\nDone: none.\nNext: kickoff.")
	want = strings.Replace(want, "\n---\n\n", "\nsum: "+sum+"\nstate: "+sum+"\n---\n\n", 1)
	if string(b) != want {
		t.Fatalf("note %q", b)
	}
	if _, err := tree.Read("docs/handover.md"); err == nil {
		t.Fatal("docs/handover.md written")
	}
	if after, _ := g.Head("HEAD"); after.ID != before.ID {
		t.Fatalf("committed: %+v", after)
	}
	if ch, _ := g.Changed("HEAD"); slices.Contains(ch, handoverPath) {
		t.Fatalf("the local note is not ignored: %v", ch)
	}
	if st, _ := ReadStatus(x); !slices.Equal(st.Open, []string{"kickoff"}) {
		t.Fatalf("the open step after the handover: %+v", st)
	}
}

// HND1: on the default branch the note is written the same way, with no warning: it is never committed anywhere.
func TestHandoverOnTheDefaultBranch(t *testing.T) {
	x, tree, g := project(t, "main")
	a := Handover(x)
	if a.Kind != cli.Done || len(a.Warnings) != 0 {
		t.Fatalf("%+v", a)
	}
	if _, err := tree.Read(handoverPath); err != nil {
		t.Fatal(err)
	}
	if log, _ := g.Log("HEAD"); len(log) != 1 {
		t.Fatalf("committed: %+v", log[0])
	}
}

// HND1: a handover file is docs/handover.md, HANDOVER.md or handover.md in any folder, in any case; SE's local note
// in .se/ is none, as it is never committed.
func TestIsHandoverFile(t *testing.T) {
	for p, want := range map[string]bool{"docs/handover.md": true, "HANDOVER.md": true, "handover.md": true,
		"a/b/Handover.md": true, ".se/handover.md": false, "docs/handover.txt": false, "handovers.md": false} {
		if got := IsHandoverFile(p); got != want {
			t.Errorf("%s: %v, want %v", p, got, want)
		}
	}
}

// F6: after a compaction, when the agent lost its context, the session start passes the last handover on, without
// its front matter; a note in another format is a warning, and the start goes on. A new start gives no handover:
// se next names it (AB5.7).
func TestStartPassesTheHandoverOn(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(handoverPath, []byte("---\nformat: handover/1\n---\n\nOpen step: none.\nNext: 6.1.\n"))
	if a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude"}); strings.Contains(a.Result, "handover") {
		t.Fatalf("a new start: %+v", a)
	}
	compact := sio.Event{Chat: "c1", Dialect: "claude", Raw: []byte(`{"source": "compact"}`)}
	a := Start(x, schema, compact)
	if a.Kind != cli.Done || !strings.Contains(a.Result, "last handover (.se/handover.md):\nOpen step: none.\nNext: 6.1.") {
		t.Fatalf("%+v", a)
	}
	_ = tree.Seed(handoverPath, []byte("Next: 6.1.\n"))
	a = Start(x, schema, compact)
	if a.Kind != cli.Done || strings.Contains(a.Result, "Next: 6.1") || !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool {
		return strings.Contains(n.Cause, "cannot read the last handover") && strings.Contains(n.Cause, "no format line")
	}) {
		t.Fatalf("no format line: %+v", a)
	}
}

// Q5: a handover that does not say what is open, done or next still reaches the next session, with a warning that names what
// is missing and how to add it. A handover that SE writes says all three.
func TestAHandoverWithAMissingPart(t *testing.T) {
	x, tree, _ := project(t, "work")
	for body, want := range map[string]string{
		"Open step: none.\nDone: 1 to 5.\nNext: 6.1.\nThe pump test waits for a part.": "",
		"Open step: none.\nNext: 6.1.":          "no Done",
		"Done:\nNext: 6.1.":                     "no Open step, no Done",
		"I was in the middle of the pump test.": "no Open step, no Done, no Next",
	} {
		_ = tree.Seed(handoverPath, []byte("---\nformat: handover/1\n---\n\n"+body+"\n"))
		a := Start(x, schema, startEvent("compact"))
		var got []cli.Note
		for _, n := range a.Warnings {
			if strings.Contains(n.Cause, "the last handover") {
				got = append(got, n)
			}
		}
		if !strings.Contains(a.Result, body) {
			t.Errorf("%q does not reach the session: %q", body, a.Result)
		}
		switch {
		case want == "" && len(got) != 0:
			t.Errorf("%q: %+v; want no warning", body, got)
		case want != "" && (len(got) != 1 || !strings.HasSuffix(got[0].Cause, ": "+want) || !strings.Contains(got[0].Remedy, handoverPath)):
			t.Errorf("%q: %+v; want %q", body, got, want)
		}
	}
	st, err := ReadStatus(x)
	if no := handoverLacks(handoverText(st, "4f2a1c", "")); err != nil || len(no) != 0 {
		t.Errorf("SE's own handover lacks %v (%v)", no, err)
	}
}

// A note that a person or an agent wrote reaches the next session, though SE writes its own at a clear and at a compaction. It
// is kept once: a note that SE wrote and nobody changed brings nothing over.
func TestANoteByHandOutlivesTheClear(t *testing.T) {
	for _, note := range []string{"I was in the middle of the pump test.\n", "---\r\nformat: handover/1\r\n---\r\n\r\nI was in the middle of the pump test.\r\n"} {
		x, tree, _ := project(t, "work")
		_ = tree.Seed(handoverPath, []byte(note))
		if a := Handover(x); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		if a := Start(x, schema, startEvent("compact")); !strings.Contains(a.Result, before+"\n\nI was in the middle of the pump test.") || !strings.Contains(a.Result, "Next: kickoff") || len(a.Warnings) != 0 {
			t.Errorf("after the first clear: %q %+v", a.Result, a.Warnings)
		}
		if a := Handover(x); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		if b, _ := tree.Read(handoverPath); strings.Contains(string(b), "pump") {
			t.Errorf("after the second clear: %q", b)
		}
	}
}

// Finding 54 of the prose review: a note that says only what the state line says is left out of the session start.
func TestStartLeavesOutAHandoverThatRepeatsTheState(t *testing.T) {
	x, tree, _ := project(t, "work")
	st, err := ReadStatus(x)
	if err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed(handoverPath, []byte(handoverText(st, "", "")))
	a := Start(x, schema, startEvent("compact"))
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

// DEC-U82 (VC2.3): a step commits and never pushes, a gate step neither: the gate's bless pushes (vc.PushGate).
// se state then says "not pushed". se step done of a gate pushes nothing either.
func TestStepsNeverPush(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed(stepsFile, []byte("package model\n\nuses: {\n\tS1: #Step & {owns: [\"s/\"]}\n\tG1: #Step & {kind: \"gate\", owns: [\"g/\"]}\n}\n"))
	if _, err := g.CommitAll("model", false); err != nil {
		t.Fatal(err)
	}
	bare := g.InitBare("/remote.git")
	if err := g.AddRemote("origin", "/remote.git"); err != nil {
		t.Fatal(err)
	}
	for _, s := range []struct{ id, path string }{{"S1", "s/a.md"}, {"G1", "g/a.md"}} {
		_ = tree.Seed(s.path, []byte("a\n"))
		if a := CommitStep(x, s.id); a.Kind != cli.Done || strings.Contains(a.Result, "pushed") || len(a.Warnings) != 0 || len(bare.Refs) != 0 {
			t.Fatalf("%s: %+v %v", s.id, a, bare.Refs)
		}
	}
	if a := StepCmd(x, []string{"done", "G1", "--reason", "squashed"}); a.Kind != cli.Done || len(bare.Refs) != 0 {
		t.Fatalf("step done G1: %+v %v", a, bare.Refs)
	}
	if st, _ := ReadStatus(x); !strings.HasPrefix(st.Local, "not pushed") {
		t.Fatalf("not pushed, yet %q", st.Local)
	}
}

// Words added to a note that already keeps another stay with it, and so does a key of the front matter.
func TestWordsAddedToAKeptNoteStay(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(handoverPath, []byte("First words.\n"))
	Handover(x)
	b, _ := tree.Read(handoverPath)
	_ = tree.Seed(handoverPath, []byte(strings.Replace(string(b), "format:", "mine: a key\nformat:", 1)+"\nAdded words.\n"))
	Handover(x)
	b, _ = tree.Read(handoverPath)
	for _, want := range []string{"First words.", "Added words.", "mine: a key"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("%q is gone:\n%s", want, b)
		}
	}
}

// changing is a tree in which another hand writes the note just before SE does.
type changing struct{ *fakefiles.Fake }

func (c changing) Write(p string, b []byte, by string) error {
	_ = c.Seed(handoverPath, []byte("Second hand.\n"))
	return c.Fake.Write(p, b, by)
}

func (c changing) Update(p, by string, change func([]byte) ([]byte, error)) error {
	_ = c.Seed(handoverPath, []byte("Second hand.\n"))
	return c.Fake.Update(p, by, change)
}

func TestANoteWrittenMeanwhileStays(t *testing.T) {
	x, tree, _ := project(t, "work")
	x.Files = changing{tree}
	Handover(x)
	if b, _ := tree.Read(handoverPath); !strings.Contains(string(b), "Second hand.") {
		t.Errorf("the note is gone:\n%s", b)
	}
}

// A note by hand waits until a start has shown it: a second end, a compaction of another session or a new daemon in between takes
// nothing away.
func TestANoteByHandWaitsForAStart(t *testing.T) {
	const mine = "I was in the middle of the pump test."
	x, tree, _ := project(t, "work")
	_ = tree.Seed(handoverPath, []byte(mine+"\n"))
	for range 3 {
		if a := Handover(x); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
	}
	b, _ := tree.Read(handoverPath)
	if strings.Count(string(b), mine) != 1 || strings.Count(string(b), before) != 1 {
		t.Fatalf("after three notes with no start:\n%s", b)
	}
	if a := Start(x, schema, startEvent("startup")); strings.Contains(a.Result, mine) {
		t.Fatalf("a new session shows it: %+v", a)
	}
	Handover(x)
	if a := Start(x, schema, startEvent("clear")); !strings.Contains(a.Result, mine) {
		t.Errorf("the start after a clear: %q", a.Result)
	}
	Handover(x)
	if b, _ := tree.Read(handoverPath); strings.Contains(string(b), mine) {
		t.Errorf("after a start showed it:\n%s", b)
	}
}

// arriving is a tree in which another hand writes the note when a start has read it.
type arriving struct {
	*fakefiles.Fake
	note string
}

func (a *arriving) Read(p string) ([]byte, error) {
	b, err := a.Fake.Read(p)
	if p == handoverPath && a.note != "" {
		_ = a.Seed(p, []byte(a.note))
		a.note = ""
	}
	return b, err
}

// A start marks the note that it showed, and not one that came in between.
func TestAStartMarksOnlyWhatItShowed(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(handoverPath, []byte("First.\n"))
	Handover(x)
	first, _ := tree.Read(handoverPath)
	second := strings.Replace(string(first), "First.", "Second.", 1)
	x.Files = &arriving{tree, second}
	if a := Start(x, schema, startEvent("clear")); !strings.Contains(a.Result, "First.") {
		t.Fatalf("%q", a.Result)
	}
	if b, _ := tree.Read(handoverPath); string(b) != second {
		t.Errorf("the note that came in between is changed:\n%s", b)
	}
}

// A note that somebody adds to after each start keeps their words once, and does not pile up those of SE.
func TestANoteDoesNotGrowBySE(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(handoverPath, []byte("First.\n"))
	for i := range 4 {
		Handover(x)
		Start(x, schema, startEvent("clear"))
		b, _ := tree.Read(handoverPath)
		_ = tree.Seed(handoverPath, append(b, "\nWord "+string(rune('0'+i))+".\n"...))
	}
	Handover(x)
	b, _ := tree.Read(handoverPath)
	for _, w := range []string{"First.", "Word 0.", "Word 1.", "Word 2.", "Word 3.", "Next: ", before} {
		if n := strings.Count(string(b), w); n != 1 {
			t.Errorf("%q stands %d times in\n%s", w, n, b)
		}
	}
}

// Words in the form of SE are the person's when SE did not write them.
func TestANoteInTheFormOfSEStays(t *testing.T) {
	const mine = "Open step: the pump test, half done.\nDone: the valve; the report is in my mail.\nNext: kickoff. Call before you touch the pump."
	x, tree, _ := project(t, "work")
	Handover(x)
	b, _ := tree.Read(handoverPath)
	f, _ := keep.Cut(b)
	for name, note := range map[string]string{"alone": mine + "\n", "in a note of SE": f.Open + f.Head + f.Close + "\n" + mine + "\n"} {
		_ = tree.Seed(handoverPath, []byte(note))
		Handover(x)
		if b, _ := tree.Read(handoverPath); !strings.Contains(string(b), mine) {
			t.Errorf("%s:\n%s", name, b)
		}
	}
}
