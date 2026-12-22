package land

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/vcs"
)

// messages is a repository that keeps the messages of its tags.
type messages struct {
	*vcs.Fake
	tags []string
}

func (m *messages) Tag(name, message string) error {
	m.tags = append(m.tags, message)
	return m.Fake.Tag(name, message)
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
	noted(t, g, "Merge B", "se next names what broke (BB1.1)")
	noted(t, g, "Merge C", "The hooks wait no more (CC1.1)")
	a, out := release(x, "y\n")
	if len(m.tags) != 2 {
		t.Fatalf("got %+v, tags %q", a, m.tags)
	}
	for i, want := range []string{"release 0.1.0\n\n- A page opens at once (AA1.1)\n\n0.1.0 (first release) on release: ",
		"release 0.1.1\n\n- se next names what broke (BB1.1)\n- The hooks wait no more (CC1.1)\n\n0.1.1 (patch) on release: "} {
		if !strings.HasPrefix(m.tags[i], want) {
			t.Errorf("tag %d says %q; want %q first", i, m.tags[i], want)
		}
	}
	if len(a.Warnings) != 0 || strings.Contains(out, "se next names") {
		t.Errorf("got %+v\n%q", a, out)
	}
	if b, err := g.Show("v0.1.1", ".se/releases/0.1.1.yaml"); err != nil || strings.Contains(string(b), "se next names") {
		t.Errorf("the record %q, %v", b, err)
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
		if got := notes(log); got != c.want {
			t.Errorf("%s: %q; want %q", name, got, c.want)
		}
	}
}
