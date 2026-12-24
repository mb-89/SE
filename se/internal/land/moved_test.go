package land

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// meanwhile is an answer to the question of a release that does something before it says yes.
type meanwhile struct {
	do   func()
	said io.Reader
}

func (m *meanwhile) Read(b []byte) (int, error) {
	if m.do != nil {
		m.do()
		m.do = nil
	}
	return m.said.Read(b)
}

// What came while the release ran, after the checks saw the tree, goes into no release: a commit, and an edit. The commit stands on no branch
// after it, so the answer names it.
//
// serves: F15.e
func TestWhatComesWhileAReleaseRunsIsNotInIt(t *testing.T) {
	for name, c := range map[string]struct {
		do   func(t *testing.T, tree *files.Fake, g *vcs.Fake)
		says string
	}{
		"a commit": {func(t *testing.T, tree *files.Fake, g *vcs.Fake) { commit(t, tree, g, "notes/b.txt", "feat: b") }, "HEAD moved while the release ran"},
		"an edit":  {func(_ *testing.T, tree *files.Fake, _ *vcs.Fake) { _ = tree.Seed("notes/a.txt", []byte("other")) }, "notes/a.txt changed while the release ran"},
		"nothing":  {func(*testing.T, *files.Fake, *vcs.Fake) {}, ""},
	} {
		for _, when := range []string{"at the question", "in the tests"} {
			x, tree, g, p := releaseWorld(t)
			commit(t, tree, g, "notes/a.txt", "feat: a")
			var term cli.Term
			var said bytes.Buffer
			term.Out = &said
			once := func() { c.do(t, tree, g) }
			if term.In = (&meanwhile{once, strings.NewReader("y\n")}); when == "in the tests" {
				term.In = strings.NewReader("y\n")
				commit(t, tree, g, "se.yaml", "components: {se: {config: {checks: {tests.command: \"make check\"}}}}")
				p.TeachProgram("sh", func([]string, string) sio.Result { once(); return sio.Result{} })
			}
			a := Release(x, schema(), term)
			tags, err := g.Tags()
			if err != nil || (c.says == "") != (len(tags) == 1) || !strings.Contains(a.Note.Cause, c.says) {
				t.Errorf("%s %s: %+v, tags %v; want %q", name, when, a, tags, c.says)
			}
			if when == "in the tests" && c.says != "" && strings.Contains(said.String(), "Push and tag?") {
				t.Errorf("%s %s: a release that must stop still asks", name, when)
			}
			if name == "a commit" && !strings.Contains(a.Note.Remedy, "git branch <name> ") {
				t.Errorf("%s %s: the way on is %q", name, when, a.Note.Remedy)
			}
		}
	}
}

// slips is a repository into which somebody commits after the last look of a release: before its record, or before its tag.
type slips struct {
	*vcs.Fake
	before string
	do     func()
}

func (l *slips) Commit(message string, ts sio.Trailers, paths []string) (string, error) {
	if l.before == "the record" {
		l.do()
	}
	return l.Fake.Commit(message, ts, paths)
}

func (l *slips) Tag(name, at, message string) error {
	if l.before == "the tag" {
		l.do()
	}
	return l.Fake.Tag(name, at, message)
}

// Between the last look and the tag nothing gets in either: the record must stand on the commit that was checked, and the tag names it.
//
// serves: F15.e
func TestNoCommitSlipsUnderTheTag(t *testing.T) {
	for _, before := range []string{"the record", "the tag"} {
		x, tree, g, _ := releaseWorld(t)
		commit(t, tree, g, "notes/a.txt", "feat: a")
		x.VCS = &slips{g, before, func() { commit(t, tree, g, "notes/b.txt", "feat: b") }}
		a, _ := release(x, "y\n")
		_, err := g.Show("v0.1.0", "notes/b.txt")
		if tags, _ := g.Tags(); err == nil || (before == "the tag") != (len(tags) == 1) || before == "the record" && !strings.Contains(a.Note.Cause, "HEAD moved while the release ran") {
			t.Errorf("before %s: %+v, tags %v; the commit that nobody checked is in it: %v", before, a, tags, err == nil)
		}
	}
}

// tagless is a remote that takes the branch and refuses the tag.
type tagless struct{ *vcs.Fake }

func (g tagless) Push(remote, ref string) error {
	if strings.HasPrefix(ref, "v") {
		return &sio.Refused{Msg: "remote: no tags here"}
	}
	return g.Fake.Push(remote, ref)
}

// A release whose tag the remote does not take did not go out: it does not end as done, and says how the tag gets there.
//
// serves: F15.e
func TestAReleaseWithNoTagAtTheRemoteIsNotDone(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	far(t, g)
	commit(t, tree, g, "notes/a.txt", "feat: a")
	x.VCS = tagless{g}
	a, _ := release(x, "y\n")
	if a.Kind != cli.Refusal || a.Note.Cause != "the release is not out: release is pushed, and its tag v0.1.0 is only here: remote: no tags here" || a.Note.Remedy != "a person runs git push origin v0.1.0" {
		t.Errorf("%+v", a)
	}
}
