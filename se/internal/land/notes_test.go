package land

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/state"
)

// messages is a repository that keeps the messages of its tags.
type messages struct {
	*vcs.Fake
	tags []string
}

func (m *messages) Tag(name, at, message string) error {
	m.tags = append(m.tags, message)
	return m.Fake.Tag(name, at, message)
}

// noted commits with a line of the release notes.
func noted(t *testing.T, g *vcs.Fake, message, note string) string {
	t.Helper()
	id, err := g.CommitEmpty(message, sio.Trailers{{Key: NoteLine, Value: note}, {Key: "Co-Authored-By", Value: "A <a@example.com>"}})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// CK5.5 (F15.g): the tag of a release says in its message what changed since the last tag: one line for each commit with the
// trailer, the oldest first, and nothing of the other commits. The person's report and the record are as before.
func TestNotesSinceLastTag(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	m := &messages{Fake: g}
	x.VCS = m
	noted(t, g, "Merge A", "A page opens at once (AA1.1)")
	if a, _ := release(x, "y\n"); a.Result != "tagged v0.1.0 on release; not pushed: no remote" {
		t.Fatalf("got %+v", a)
	}
	commit(t, tree, g, "notes/a.txt", "work that no person notices")
	release(x, "y\n")
	if last := m.tags[len(m.tags)-1]; !strings.HasPrefix(last, "release 0.1.1\n\n0.1.1 (patch) on release: ") {
		t.Errorf("with no note, the tag says %q; want nothing of notes", last)
	}
	noted(t, g, "Merge B", "se next names what broke (BB1.1)")
	noted(t, g, "Merge C", "The hooks wait no more (CC1.1)")
	a, out := release(x, "y\n")
	if len(m.tags) != 3 {
		t.Fatalf("got %+v, tags %q", a, m.tags)
	}
	for i, want := range map[int]string{0: "release 0.1.0\n\n- A page opens at once (AA1.1)\n\n0.1.0 (first release) on release: ",
		2: "release 0.1.2\n\n- se next names what broke (BB1.1)\n- The hooks wait no more (CC1.1)\n\n0.1.2 (patch) on release: "} {
		if !strings.HasPrefix(m.tags[i], want) {
			t.Errorf("tag %d says %q; want %q first", i, m.tags[i], want)
		}
	}
	if len(a.Warnings) != 0 || strings.Contains(out, "se next names") {
		t.Errorf("got %+v\n%q", a, out)
	}
	if b, err := g.Show("v0.1.2", ".se/releases/0.1.2.yaml"); err != nil || strings.Contains(string(b), "se next names") {
		t.Errorf("the record %q, %v", b, err)
	}
}

// Story 2: the notes of a small project say which requirements are new, changed or gone since the last release. Git has them.
func TestTheNotesSayWhatTheProjectDoesNow(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	changed := func(last string) []string {
		t.Helper()
		out, err := asChanged(g, model, last)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	need := func(lines string) {
		t.Helper()
		_ = tree.Seed("docs/need.md", []byte("# Need\n\n"+lines))
		if _, err := g.Commit("step need", nil, []string{"docs/need.md"}); err != nil {
			t.Fatal(err)
		}
	}
	need("- R1: It counts pumps. Check: run it and see `2 pumps`.\n- R2: It counts valves. Check: see `3`.\n")
	if got, want := notes(nil, changed("")), "- New: It counts pumps. (R1)\n- New: It counts valves. (R2)\n\n"; got != want {
		t.Errorf("the first release: %q, want %q", got, want)
	}
	if err := g.Tag("v0.1.0", "HEAD", "x"); err != nil {
		t.Fatal(err)
	}
	need("- R1: It counts each pump. Check: run it and see `4 pumps`.\n- R3: It prints a table. Check: run it with `-t` and see `2 | pumps`.\n")
	if got, want := notes(nil, changed("v0.1.0")), "- Changed: It counts each pump. (R1)\n- New: It prints a table. (R3)\n- Gone: It counts valves. (R2)\n\n"; got != want {
		t.Errorf("the next release: %q, want %q", got, want)
	}
}

// A release promises nothing that nobody built: while a step is not done, the notes name no requirement, and the report names
// the steps.
func TestTheNotesPromiseNothingUnbuilt(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	m := &messages{Fake: g}
	x.VCS = m
	_ = tree.Seed("docs/need.md", []byte("# Need\n\n- R1: It counts pumps. Check: run it and see `2 pumps`.\n"))
	if _, err := g.Commit("step need", sio.Trailers{{Key: "SE-Step", Value: "need"}}, []string{"docs/need.md"}); err != nil {
		t.Fatal(err)
	}
	a, out := release(x, "y\n")
	if len(m.tags) != 1 || strings.Contains(m.tags[0]+out, "It counts pumps") || !strings.Contains(m.tags[0], "steps not done: ") || !strings.Contains(out, "build") {
		t.Errorf("got %+v\n%s\ntags %q", a, out, m.tags)
	}
}

// An issue has one line, its newest; a commit that was taken back has none, and has it again when the revert is taken back.
func TestOneNoteForAnIssue(t *testing.T) {
	a, b, r := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)
	note := func(id, value string) sio.Commit {
		return sio.Commit{ID: id, Message: "Merge", Trailers: sio.Trailers{{Key: NoteLine, Value: value}}}
	}
	revert := func(id, of string) sio.Commit {
		return sio.Commit{ID: id, Message: "Revert \"Merge\"\n\nThis reverts commit " + of + ", reversing\nchanges made to " + r + "."}
	}
	for name, c := range map[string]struct {
		log  []sio.Commit // the oldest first
		want string
	}{
		"none":                  {[]sio.Commit{{ID: a, Message: "fix"}}, ""},
		"an empty line":         {[]sio.Commit{note(a, "")}, ""},
		"twice":                 {[]sio.Commit{note(a, "One (AA1.1)"), note(b, "Two (AA1.1)")}, "- Two (AA1.1)\n\n"},
		"with no issue":         {[]sio.Commit{note(a, "One (see it)"), note(b, "Two (see it)")}, "- One (see it)\n- Two (see it)\n\n"},
		"taken back":            {[]sio.Commit{note(a, "One (AA1.1)"), note(b, "Two (BB1.1)"), revert(r, a)}, "- Two (BB1.1)\n\n"},
		"taken back, and again": {[]sio.Commit{note(a, "One (AA1.1)"), revert(r, a), revert(b, r)}, "- One (AA1.1)\n\n"},
	} {
		log := slices.Clone(c.log)
		slices.Reverse(log)
		if got := notes(log, nil); got != c.want {
			t.Errorf("%s: %q; want %q", name, got, c.want)
		}
	}
}

// Git itself reads the line from the messages of the merges as they are written: the one of se-flow (its merge job: a title,
// one sentence, then the line), and the one of a session, with its other trailers. The message of a tag comes back whole.
func TestGitReadsTheNotes(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=SE Test", "-c", "user.email=se@example.com"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	git("init", "-q", "-b", "main")
	git("commit", "-q", "--allow-empty", "-m", "start")
	merge := func(branch, message string) {
		git("checkout", "-q", "-b", branch)
		git("commit", "-q", "--allow-empty", "-m", "work on "+branch)
		git("checkout", "-q", "main")
		git("merge", "-q", "--no-ff", "-m", message, branch)
	}
	merge("work/AA1.1", "Merge work/AA1.1: AA1.1 A page\n\nThe output of the card 12, blessed by the person.\n\nRelease-Note: A page opens at once (AA1.1)")
	merge("work/BB1.1", "Merge the hooks (BB1.1)\n\nThe daemon does their work: one memory for all.\n\nRelease-Note: The hooks wait no more (BB1.1)\n"+
		"Co-Authored-By: Claude <noreply@anthropic.com>\nClaude-Session: https://claude.ai/code/session_1")
	merge("work/CC1.1", "Merge work/CC1.1: CC1.1 Inside\n\nThe output of the card 14, accepted by the rule: nothing visible changed.")
	g := &vcs.Real{Dir: dir}
	defer func() { _ = g.Close() }()
	log, err := g.Log("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	want := "- A page opens at once (AA1.1)\n- The hooks wait no more (BB1.1)\n\n"
	if got := notes(log, nil); got != want {
		t.Errorf("the notes %q; want %q", got, want)
	}
	git("config", "user.name", "SE Test")
	git("config", "user.email", "se@example.com")
	if err := g.Tag("v0.1.0", "HEAD", "release 0.1.0\n\n"+want+"high risks: none\n"); err != nil {
		t.Fatal(err)
	}
	if got := git("tag", "-l", "--format=%(contents)", "v0.1.0"); !strings.HasPrefix(got, "release 0.1.0\n\n"+want+"high risks: none\n") {
		t.Errorf("the tag says %q", got)
	}
}
