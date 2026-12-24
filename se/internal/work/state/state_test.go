package state

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// rig is a work branch with the steps a, b (reads a) and c (reads b), each owning <id>.md.
type rig struct {
	t     *testing.T
	tree  *fakefiles.Fake
	g     *vcs.Fake
	steps []Step
}

func newRig(t *testing.T) *rig {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("README.md", []byte("# rig\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	return &rig{t, tree, g, []Step{
		{ID: "a", Owns: []string{"a.md"}, DefHash: "d-a"},
		{ID: "b", Inputs: []string{"a"}, Owns: []string{"b.md"}, DefHash: "d-b"},
		{ID: "c", Inputs: []string{"b"}, Owns: []string{"c.md"}, DefHash: "d-c"},
	}}
}

func (r *rig) step(id string) Step {
	i := slices.IndexFunc(r.steps, func(s Step) bool { return s.ID == id })
	return r.steps[i]
}

// checkpoint writes the step's output and commits it with the trailers of today's se checkpoint.
func (r *rig) checkpoint(id, text string) {
	r.t.Helper()
	_ = r.tree.Seed(id+".md", []byte(text))
	_, hash, err := InputHash(r.steps, r.step(id), r.tree)
	if err != nil {
		r.t.Fatal(err)
	}
	tr := sio.Trailers{{Key: "SE-Step", Value: id}, {Key: "SE-Version", Value: "0.0.0"}, {Key: "SE-Inputs", Value: hash}}
	if _, err := r.g.Commit("step "+id, tr, []string{id + ".md"}); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig) read() States {
	r.t.Helper()
	st, err := Read(r.steps, r.g, r.tree)
	if err != nil {
		r.t.Fatal(err)
	}
	return st
}

// want checks the green, out-of-date and unknown steps and the next step.
func want(t *testing.T, st States, green, out, unknown, next string) {
	t.Helper()
	got := strings.Join([]string{strings.Join(st.Green, " "), strings.Join(st.OutOfDate, " "),
		strings.Join(st.Unknown, " "), st.Next}, "|")
	if w := green + "|" + out + "|" + unknown + "|" + next; got != w {
		t.Fatalf("green|out of date|unknown|next = %q, want %q", got, w)
	}
}

// S-1 (the card): a changed step turns out of date, the step that reads it unknown, the rest stays green.
func TestChangedStepAndItsReaders(t *testing.T) {
	r := newRig(t)
	want(t, r.read(), "", "a b c", "", "a")
	for _, id := range []string{"a", "b", "c"} {
		r.checkpoint(id, "# "+id+"\n")
	}
	want(t, r.read(), "a b c", "", "", "")
	r.checkpoint("b", "# b changed\n") // b redone: c reads a new b
	want(t, r.read(), "a b", "c", "", "c")
	r.checkpoint("c", "# c redone\n")
	_ = r.tree.Seed("b.md", []byte("# b again\n")) // b's output changed after its checkpoint: c's input hash too
	st := r.read()
	want(t, st, "a", "b c", "", "b")
	if !reflect.DeepEqual(st.Changed["b"], []string{"b.md"}) || !slices.Equal(st.Open, []string{"b"}) {
		t.Fatalf("open %v, changed %v", st.Open, st.Changed)
	}
	if st.Of["a"] != Green || st.Of["b"] != OutOfDate || st.Of["c"] != OutOfDate {
		t.Fatalf("of = %v", st.Of)
	}
	r.steps[0].DefHash = "d-a2" // b back as committed, a's definition changed: a out of date, its readers unknown
	_ = r.tree.Seed("b.md", []byte("# b changed\n"))
	st = r.read()
	want(t, st, "", "a", "b c", "a")
	if st.Of["b"] != Unknown || st.Of["c"] != Unknown {
		t.Fatalf("of = %v", st.Of)
	}
}

// S-2 (F43): a new definition hash makes the step out of date and its readers unknown; no file changed.
// serves: F43
func TestDefinitionChangeMakesUsesOutOfDate(t *testing.T) {
	r := newRig(t)
	for _, id := range []string{"a", "b", "c"} {
		r.checkpoint(id, "# "+id+"\n")
	}
	r.steps[1].DefHash = "d-b2"
	want(t, r.read(), "a", "b", "c", "b")
	r.steps[1].DefHash = "d-b" // back: green again (early cutoff)
	want(t, r.read(), "a b c", "", "", "")
	r.steps[0].DefHash = "d-a2" // a step with no inputs: its definition counts too
	want(t, r.read(), "", "a", "b c", "a")
	r.steps[0].DefHash = "d-a"
	if _, err := r.g.CommitEmpty("a by hand", sio.Trailers{{Key: "SE-Step", Value: "a"}}); err != nil {
		t.Fatal(err)
	}
	r.steps[0].DefHash = "d-a2" // a checkpoint made by hand has no SE-Inputs: nothing to compare
	want(t, r.read(), "a b c", "", "", "")
}

// S-3 (W4, GN5-4): an edit not committed is a changed input.
func TestUncommittedEditCounts(t *testing.T) {
	r := newRig(t)
	for _, id := range []string{"a", "b"} {
		r.checkpoint(id, "# "+id+"\n")
	}
	_ = r.tree.Seed("a.md", []byte("# a edited, not committed\n"))
	want(t, r.read(), "", "a b c", "", "a")
}

// S-4 (F4.f): two reads with nothing kept between them give the same states; a read writes no file and no commit.
func TestSameStatesAfterRestart(t *testing.T) {
	r := newRig(t)
	r.checkpoint("a", "# a\n")
	r.checkpoint("b", "# b\n")
	_ = r.tree.Seed("a.md", []byte("# a changed\n"))
	before, _ := r.tree.List("")
	log, _ := r.g.Log("HEAD")
	first := r.read()
	again, err := Read(slices.Clone(r.steps), r.g, r.tree)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, again) {
		t.Fatalf("first %+v\nagain %+v", first, again)
	}
	after, _ := r.tree.List("")
	log2, _ := r.g.Log("HEAD")
	if !slices.Equal(before, after) || len(log) != len(log2) {
		t.Fatalf("a read wrote: files %v -> %v, commits %d -> %d", before, after, len(log), len(log2))
	}
	if len(first.OutOfDate) == 0 {
		t.Fatalf("no out-of-date step: %+v", first)
	}
}

// S-5: a repeatable step never blocks the order and is never proposed.
func TestRepeatableNeverBlocks(t *testing.T) {
	r := newRig(t)
	r.steps = []Step{
		{ID: "a", Owns: []string{"a.md"}},
		{ID: "n", Owns: []string{"n.md"}, Repeatable: true},
		{ID: "b", Inputs: []string{"a", "n"}, Owns: []string{"b.md"}},
	}
	want(t, r.read(), "", "a b", "", "a")
	r.checkpoint("a", "# a\n")
	r.checkpoint("b", "# b\n")
	want(t, r.read(), "a b", "", "", "")
	_ = r.tree.Seed("n.md", []byte("# notes\n")) // b reads the notes: out of date
	want(t, r.read(), "a", "b", "", "b")
}

// S-6: a trailer of an old id counts through renamed_from; an id no step knows is named (newest first), not counted.
func TestRenamedAndStrangeTrailers(t *testing.T) {
	r := newRig(t)
	r.steps = []Step{{ID: "a", Owns: []string{"a.md"}}}
	_ = r.tree.Seed("a.md", []byte("# a\n"))
	if _, err := r.g.Commit("old a", sio.Trailers{{Key: "SE-Step", Value: "old-a"}}, []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.g.CommitEmpty("gone", sio.Trailers{{Key: "SE-Step", Value: "gone"}}); err != nil {
		t.Fatal(err)
	}
	st := r.read()
	if len(st.Done) != 0 || !slices.Equal(st.Strange, []string{"gone", "old-a"}) {
		t.Fatalf("done %v, strange %v", st.Done, st.Strange)
	}
	r.steps[0].RenamedFrom = []string{"old-a"}
	st = r.read()
	want(t, st, "a", "", "", "")
	if !slices.Equal(st.Strange, []string{"gone"}) {
		t.Fatalf("strange %v", st.Strange)
	}
}

// S-7: the hash InputHash gives at a checkpoint is what the next read compares; it starts with the definition.
func TestCheckpointHashGivesGreen(t *testing.T) {
	r := newRig(t)
	r.checkpoint("a", "# a\n")
	r.checkpoint("b", "# b\n")
	st := r.read()
	_, hash, _ := InputHash(r.steps, r.step("b"), r.tree)
	if st.Inputs["b"] != hash || len(hash) != 64 || st.Of["b"] != Green {
		t.Fatalf("inputs %q, hash %q, state %q", st.Inputs["b"], hash, st.Of["b"])
	}
	paths, _, _ := InputHash(r.steps, r.step("b"), r.tree)
	if !slices.Equal(paths, []string{"a.md"}) {
		t.Fatalf("paths %v", paths)
	}
	plain := Step{ID: "b", Inputs: []string{"a"}}
	_, h2, _ := InputHash(r.steps, plain, r.tree)
	if h2 == hash {
		t.Fatal("the definition hash is not in the input hash")
	}
}

// Git may write a text with CRLF: a file has the same hash on each machine. The bytes of another file are its own.
func TestLineEndsKeepTheHash(t *testing.T) {
	hash := func(text string) string {
		t.Helper()
		r := newRig(t)
		_ = r.tree.Seed("a.md", []byte(text))
		_, h, err := InputHash(r.steps, r.step("b"), r.tree)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	if hash("one\r\ntwo\r\n") != hash("one\ntwo\n") {
		t.Error("CRLF gives another hash than LF")
	}
	if hash("one\rtwo") == hash("one\ntwo") || hash("\x00one\r\n") == hash("\x00one\n") {
		t.Error("a CR alone, or a file that is no text, has the hash of another content")
	}
}

// failing is a Git whose op fails, as a slow or broken version control does.
type failing struct {
	Git
	op string
}

var errBroken = errors.New("no answer")

func (f failing) Head(ref string) (sio.Commit, error) {
	if f.op == "head" {
		return sio.Commit{}, errBroken
	}
	return f.Git.Head(ref)
}

func (f failing) Trailed(ref, key string) ([]sio.Commit, []string, error) {
	if f.op == "trailed" {
		return nil, nil, errBroken
	}
	return f.Git.Trailed(ref, key)
}

func (f failing) Files(ref string) ([]string, error) {
	if f.op == "files" {
		return nil, errBroken
	}
	return f.Git.Files(ref)
}

func (f failing) Changed(base string) ([]string, error) {
	if f.op == "changed" {
		return nil, errBroken
	}
	return f.Git.Changed(base)
}

// A read that fails is not "nothing changed" and not "no checkpoint": Read gives the error, and no step is green.
func TestAFailedReadGivesNoStates(t *testing.T) {
	r := newRig(t)
	for _, s := range r.steps {
		r.checkpoint(s.ID, "# "+s.ID+"\n")
	}
	for _, op := range []string{"head", "trailed", "files", "changed"} {
		st, err := Read(r.steps, failing{r.g, op}, r.tree)
		if !errors.Is(err, errBroken) || len(st.Green) > 0 {
			t.Errorf("%s fails: green %v, error %v; want no green step and the error", op, st.Green, err)
		}
	}
}

// A repository with no commit is no failed read: no step is done.
func TestNoCommitIsNoFailure(t *testing.T) {
	r := newRig(t)
	g := vcs.NewFake(r.tree)
	g.Init("main")
	st, err := Read(r.steps, g, r.tree)
	if err != nil || st.Next != "a" {
		t.Errorf("next %q, error %v; want the step a", st.Next, err)
	}
}

// A file that was committed after the checkpoint and is edited again may be as in the checkpoint: then it did not change.
func TestAFileAsInItsCheckpointIsNotChanged(t *testing.T) {
	r := newRig(t)
	for _, s := range r.steps {
		r.checkpoint(s.ID, "# "+s.ID+"\n")
	}
	_ = r.tree.Seed("c.md", []byte("# other\n"))
	if _, err := r.g.CommitAll("other", false); err != nil {
		t.Fatal(err)
	}
	want(t, r.read(), "a b", "c", "", "c")
	_ = r.tree.Seed("c.md", []byte("# c\n"))
	want(t, r.read(), "a b c", "", "", "")
	_ = r.tree.Seed("c.md", []byte("# more\n"))
	want(t, r.read(), "a b", "c", "", "c")
}

// Git says whether a file is as in its checkpoint: the line ends of this machine, an old encoding and the right to run a
// file are not the bytes that the commit holds.
func TestAFileAsInItsCheckpointOnTheRealGit(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	for name, texts := range map[string][3]string{ // the setting core.autocrlf, the text of the checkpoint, another text
		"CRLF":    {"true", "# goals\r\n", "# more\r\n"},
		"Latin-1": {"false", "# go\xe4ls\n", "# go\xe4l\n"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": filepath.Join(dir, "none"), "GIT_CONFIG_NOSYSTEM": "1", "GIT_AUTHOR_NAME": "a",
				"GIT_AUTHOR_EMAIL": "a@example.invalid", "GIT_COMMITTER_NAME": "a", "GIT_COMMITTER_EMAIL": "a@example.invalid",
				"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "core.autocrlf", "GIT_CONFIG_VALUE_0": texts[0]} {
				t.Setenv(k, v)
			}
			g, err := (&vcs.Real{Dir: dir}).New("p")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = g.(*vcs.Real).Close() })
			p := filepath.Join(dir, "p", "a.md")
			steps := []Step{{ID: "a", Owns: []string{"a.md"}}}
			write := func(text string) {
				t.Helper()
				if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			commit := func(ts sio.Trailers) {
				t.Helper()
				if _, err := g.Commit("c", ts, []string{"a.md"}); err != nil {
					t.Fatal(err)
				}
			}
			done := func(what string, want bool) {
				t.Helper()
				st, err := Read(steps, g, files.Real{Root: filepath.Join(dir, "p")})
				if err != nil || (len(st.Done) == 1) != want {
					t.Errorf("%s: done %v, changed %v, %v; want done: %v", what, st.Done, st.Changed, err, want)
				}
			}
			write(texts[1])
			commit(sio.Trailers{{Key: "SE-Step", Value: "a"}})
			write(texts[2])
			commit(nil)
			done("a later commit", false)
			write(texts[1])
			done("the text of the checkpoint again, not committed", true)
			if err := os.Chmod(p, 0o700); err != nil {
				t.Fatal(err)
			}
			if fi, err := os.Stat(p); err == nil && fi.Mode()&0o100 != 0 { // Windows has no such mode
				done("the same text in a file that runs now", false)
			}
		})
	}
}

// Work that is not checkpointed yet is told: a step whose output was committed by hand, or lies in the tree, after the
// last checkpoint of any step is open and names its files. A step that is done before the step it reads from is early.
func TestOpenAndEarlySteps(t *testing.T) {
	r := newRig(t)
	r.checkpoint("b", "# b\n")
	st := r.read()
	want(t, st, "", "a c", "b", "a")
	if !reflect.DeepEqual(st.Early, []Early{{"b", "a"}}) || len(st.Open) != 0 || !slices.Equal(st.Done, []string{"b"}) {
		t.Errorf("early %v, open %v, done %v; want b before a, none open, b done", st.Early, st.Open, st.Done)
	}
	_ = r.tree.Seed("a.md", []byte("# a\n"))
	if _, err := r.g.Commit("by hand", nil, []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	_ = r.tree.Seed("c.md", []byte("# c\n"))
	_ = r.tree.Seed("README.md", []byte("no step owns it\n"))
	st = r.read()
	if want := map[string][]string{"a": {"a.md"}, "c": {"c.md"}}; !reflect.DeepEqual(st.Changed, want) || !slices.Equal(st.Open, []string{"a", "c"}) {
		t.Errorf("open %v, changed %v; want %v", st.Open, st.Changed, want)
	}
	r.checkpoint("a", "# a\n\nDone.\n")
	r.steps[0].Repeatable = true // a repeatable step is nobody's hurry
	r.steps = append(r.steps, Step{ID: "d", Inputs: []string{"a", "c"}, Owns: []string{"d.md"}})
	r.checkpoint("d", "# d\n")
	if st = r.read(); !reflect.DeepEqual(st.Early, []Early{{"d", "c"}}) {
		t.Errorf("early %v; want d before c alone", st.Early)
	}
}
