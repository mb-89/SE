package vc

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcport"
	"se/internal/io/vcs"
	"se/internal/msg/kit"
	"se/internal/resolve"
)

// repo is a fake repository with one commit on main and the work branch wp-3 checked out.
func repo(t *testing.T) (*vcs.Fake, *fakefiles.Fake) {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	f := vcs.NewFake(tree)
	f.Init("main")
	if _, err := f.CommitAll("start", true); err != nil {
		t.Fatal(err)
	}
	if err := f.CheckoutNew("wp-3"); err != nil {
		t.Fatal(err)
	}
	return f, tree
}

func seed(t *testing.T, tree *fakefiles.Fake, p, s string) {
	t.Helper()
	if err := tree.Seed(p, []byte(s)); err != nil {
		t.Fatal(err)
	}
}

// owners is the owner rule of the story: docs/notes.md is step 3.4's.
func owners(p string) string {
	if p == "docs/notes.md" {
		return "step 3.4"
	}
	return "no step"
}

// step32 is the checkpoint of the story: step 3.2 owns docs/requirements/.
func step32() Checkpoint {
	return Checkpoint{Step: "3.2", Title: "3.2 requirements", Owns: []string{"docs/requirements/"}, Inputs: "9f2c4e1a",
		Version: "0.9.0", Handover: Handover{Done: "1.1, 1.2, 2.1, 2.2, 3.1, 3.2", Next: "3.3 qualities"}}
}

func changed(t *testing.T, f *vcs.Fake) []string {
	t.Helper()
	ch, err := f.Changed("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return ch
}

// K-1 (card): other changes in the tree stay out of the checkpoint, and the answer lists each with its owner.
func TestOtherChangesStayOut(t *testing.T) {
	f, tree := repo(t)
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	seed(t, tree, "docs/notes.md", "half a note")
	seed(t, tree, "scratch.txt", "x")
	r, err := Commit(f, step32(), owners)
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}
	l, _ := f.Log("HEAD")
	if l[0].ID != r.ID || strings.Join(l[0].Files, " ") != "docs/requirements/F1.md" ||
		strings.Join(r.Committed, " ") != "docs/requirements/F1.md" {
		t.Errorf("committed %v (answer %+v); want docs/requirements/F1.md only", l[0].Files, r)
	}
	if got := changed(t, f); strings.Join(got, " ") != "docs/notes.md scratch.txt" {
		t.Errorf("left in the tree: %v; want docs/notes.md and scratch.txt", got)
	}
	want := []Left{{"docs/notes.md", "step 3.4"}, {"scratch.txt", "no step"}}
	if !slices.Equal(r.Left, want) {
		t.Errorf("the answer lists %+v; want %+v", r.Left, want)
	}
}

// K-2: the message is the title, the handover and the trailers; Read gives the checkpoint back.
func TestMessageHoldsHandoverAndTrailers(t *testing.T) {
	f, tree := repo(t)
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	c := step32()
	if _, err := Commit(f, c, owners); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	l, _ := f.Log("HEAD")
	want := "3.2 requirements\n\nopen: none\ndone: 1.1, 1.2, 2.1, 2.2, 3.1, 3.2\nnext: 3.3 qualities\n\n" +
		"SE-Step: 3.2\nSE-Inputs: 9f2c4e1a\nSE-Version: 0.9.0"
	if l[0].Message != want {
		t.Errorf("the message:\n%s\nwant:\n%s", l[0].Message, want)
	}
	tr := sio.Trailers{{Key: "SE-Step", Value: "3.2"}, {Key: "SE-Inputs", Value: "9f2c4e1a"}, {Key: "SE-Version", Value: "0.9.0"}}
	if !slices.Equal(l[0].Trailers, tr) {
		t.Errorf("the trailers: %+v", l[0].Trailers)
	}
	got, ok := Read(l[0])
	c.Owns = nil // the commit does not record the owned paths
	if !ok || got.Step != c.Step || got.Title != c.Title || got.Inputs != c.Inputs || got.Version != c.Version ||
		got.Handover != (Handover{Open: "none", Done: c.Handover.Done, Next: c.Handover.Next}) {
		t.Errorf("Read: %+v %v; want %+v", got, ok, c)
	}
}

// K-3: a step with no change of its own is refused with Q5, and nothing is committed.
func TestNoOwnChangeIsRefused(t *testing.T) {
	f, tree := repo(t)
	seed(t, tree, "docs/notes.md", "half a note")
	_, err := Commit(f, step32(), owners)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "3.2") {
		t.Errorf("the cause: %q; want it to name the step", r.Cause)
	}
	if l, _ := f.Log("HEAD"); len(l) != 1 {
		t.Errorf("a commit was made: %+v", l[0])
	}
	if got := changed(t, f); strings.Join(got, " ") != "docs/notes.md" {
		t.Errorf("the tree: %v", got)
	}
}

// K-4: a handover-only checkpoint is a commit with no file and no SE-Step; the open step's file stays changed.
func TestHandoverOnly(t *testing.T) {
	f, tree := repo(t)
	seed(t, tree, "docs/requirements/F1.md", "half of F1")
	r, err := Commit(f, Checkpoint{Title: "handover", Version: "0.9.0",
		Handover: Handover{Open: "3.2 (changed: docs/requirements/F1.md)", Done: "3.1", Next: "3.2 requirements"}}, owners)
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}
	l, _ := f.Log("HEAD")
	if l[0].ID != r.ID || len(l[0].Files) != 0 || len(r.Committed) != 0 || l[0].Trailers.Get("SE-Step") != "" ||
		l[0].Trailers.Get("SE-Version") != "0.9.0" || !strings.Contains(l[0].Message, "open: 3.2 (changed: docs/requirements/F1.md)") {
		t.Errorf("the handover commit: %+v", l[0])
	}
	if got := changed(t, f); strings.Join(got, " ") != "docs/requirements/F1.md" {
		t.Errorf("the tree: %v; want the open step's file still changed", got)
	}
	if !slices.Equal(r.Left, []Left{{"docs/requirements/F1.md", "no step"}}) {
		t.Errorf("the answer lists %+v", r.Left)
	}
}

// K-5: no checkpoint on the default branch or with no branch; a repository with no commit takes the first one.
func TestDefaultBranchIsRefused(t *testing.T) {
	f, tree := repo(t)
	if err := f.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	_, err := Commit(f, step32(), owners)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "main") {
		t.Errorf("the cause: %q; want it to name main", r.Cause)
	}
	l, _ := f.Log("HEAD")
	if err := f.Checkout(l[0].ID); err != nil {
		t.Fatal(err)
	}
	_, err = Commit(f, step32(), owners)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "no branch") {
		t.Errorf("the cause on a detached HEAD: %q; want no branch", r.Cause)
	}

	tree = fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	f = vcs.NewFake(tree)
	f.Init("main")
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	if _, err := Commit(f, step32(), owners); err != nil {
		t.Errorf("the first commit of a new project: %v", err)
	}
}

// While Git does not say what is checked out, no checkpoint is made: it can be the default branch.
func TestNoCheckpointWhileGitIsSilent(t *testing.T) {
	f, tree := repo(t)
	if err := f.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	was, _ := f.Tip("main")
	_, err := Commit(silent{f}, step32(), owners)
	if now, _ := f.Tip("main"); err == nil || now != was {
		t.Errorf("%v, and main is at %s; want a refusal, and main at %s", err, now, was)
	}
}

// K-6 (Q19.a): a worker stops in the middle of a package; a new session finds the last checkpoint, the next step and
// the half-written file. A worker that stops before any checkpoint loses no file either.
// serves: Q19.a
func TestStopAndResume(t *testing.T) {
	f, tree := repo(t)
	seed(t, tree, "docs/requirements/F1.md", "F1\n")
	worker := func() { // the first session: a checkpoint, then half a file of the next step, then a stop
		if _, err := Commit(f, step32(), owners); err != nil {
			t.Fatalf("Commit: %v", err)
		}
		seed(t, tree, "docs/qualities/Q1.md", "half of Q1")
	}
	worker()

	var g vcport.VersionControl = f // the new session: the same machine, a new port value
	r, err := Resume(g, true)
	if err != nil {
		t.Fatal(err)
	}
	last := r.Last
	if !r.Found || last.Step != "3.2" || last.Handover.Next != "3.3 qualities" || last.Inputs != "9f2c4e1a" {
		t.Errorf("the new session reads %+v; want step 3.2 done, 3.3 next", r)
	}
	if got := r.Short(); got != "3.2 done, next 3.3; after it: 1 file" {
		t.Errorf("status bar: %q", got)
	}
	if b, err := tree.Read("docs/qualities/Q1.md"); err != nil || string(b) != "half of Q1" {
		t.Errorf("the half-written file: %q %v", b, err)
	}

	f2, tree2 := repo(t) // a worker that stops before any checkpoint
	seed(t, tree2, "docs/requirements/F1.md", "F1\n")
	if l, _ := f2.Log("HEAD"); len(l) != 1 {
		t.Fatal("a commit before the checkpoint")
	}
	if b, _ := tree2.Read("docs/requirements/F1.md"); string(b) != "F1\n" {
		t.Errorf("the file is lost")
	}
}

// K-7: a commit with no SE-Version is no checkpoint.
func TestReadSkipsOtherCommits(t *testing.T) {
	if _, ok := Read(sio.Commit{Message: "fix a typo"}); ok {
		t.Error("a plain commit read as a checkpoint")
	}
	if _, ok := Read(sio.Commit{Message: "x\n\nSE-Step: 3.2", Trailers: sio.Trailers{{Key: "SE-Step", Value: "3.2"}}}); ok {
		t.Error("a commit with no SE-Version read as a checkpoint")
	}
}

// The message of a squash has the checkpoints of its branch, oldest first, and the bless last: each is a mark of its own.
func TestMarksOfASquash(t *testing.T) {
	ts := func(kv ...string) (out sio.Trailers) {
		for i := 0; i < len(kv); i += 2 {
			out = append(out, sio.Trailer{Key: kv[i], Value: kv[i+1]})
		}
		return out
	}
	for _, c := range []struct {
		name string
		have sio.Trailers
		want []sio.Trailers
	}{
		{"a checkpoint", ts("SE-Step", "1", "SE-Version", "9", "SE-Inputs", "a"), []sio.Trailers{ts("SE-Step", "1", "SE-Version", "9", "SE-Inputs", "a")}},
		{"a squash with a blessed step", ts("Release-Note", "x", "SE-Step", "1", "SE-Output", "a", "SE-Step", "2", "SE-Issue", "o/r#1", "SE-Blessed", "kim", "SE-Step", "3", "SE-Output", "c"),
			[]sio.Trailers{ts("SE-Issue", "o/r#1", "SE-Blessed", "kim", "SE-Step", "3", "SE-Output", "c"), ts("SE-Step", "2"), ts("SE-Step", "1", "SE-Output", "a")}},
		{"a squash of a card", ts("SE-Step", "1", "SE-Issue", "o/r#1", "SE-Blessed", "kim"), []sio.Trailers{ts("SE-Step", "1")}},
		{"no step", ts("SE-Issue", "o/r#1", "SE-Blessed", "kim"), nil},
	} {
		var got []sio.Trailers
		for _, m := range Marks([]sio.Commit{{ID: "c1", Trailers: c.have}}) {
			if m.ID != "c1" {
				t.Errorf("%s: the ID is %q", c.name, m.ID)
			}
			got = append(got, m.Trailers)
		}
		if !slices.EqualFunc(got, c.want, slices.Equal) {
			t.Errorf("%s:\n%v, want\n%v", c.name, got, c.want)
		}
	}
}
