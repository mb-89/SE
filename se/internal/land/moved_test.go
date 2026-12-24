package land

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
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
			term.Out = &bytes.Buffer{}
			once := func() { c.do(t, tree, g) }
			if term.In = (&meanwhile{once, strings.NewReader("y\n")}); when == "in the tests" {
				term.In = strings.NewReader("y\n")
				commit(t, tree, g, "se.yaml", "components: {se: {config: {sentinel: {tests.command: \"make check\"}}}}")
				p.TeachProgram("sh", func([]string, string) sio.Result { once(); return sio.Result{} })
			}
			a := Release(x, schema(), term)
			tags, err := g.Tags()
			if err != nil || (c.says == "") != (len(tags) == 1) || !strings.Contains(a.Note.Cause, c.says) {
				t.Errorf("%s %s: %+v, tags %v; want %q", name, when, a, tags, c.says)
			}
			if name == "a commit" && !strings.Contains(a.Note.Remedy, "git branch <name> ") {
				t.Errorf("%s %s: the way on is %q", name, when, a.Note.Remedy)
			}
		}
	}
}

// A file of code that Git does not know is there for the tests and not for who gets the release.
//
// serves: F15.b
func TestAReleaseLacksNoCodeThatTheTestsSee(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	commit(t, tree, g, "notes/a.txt", "feat: a")
	_ = tree.Seed("helper.go", []byte("package m\n"))
	if a, _ := release(x, "y\n"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "the release would lack 1 file of code that the tests see here (helper.go)") {
		t.Errorf("%+v", a)
	}
}

// A push sends its own commit, whatever comes meanwhile. An edit while its tests run, and a filter in the environment, are told: the tests may
// speak of other files, or of fewer.
//
// serves: F26.a
func TestAPushTellsWhatMakesItsTestsUnsure(t *testing.T) {
	x, tree, g := world(t)
	p := x.Programs.(*programs.Fake)
	p.TeachProgram("sh", func([]string, string) sio.Result {
		_ = tree.Seed("a.md", []byte("changed meanwhile\n"))
		return sio.Result{}
	})
	p.TeachProgram("pytest", func([]string, string) sio.Result {
		return sio.Result{Stdout: "PASSED tests/test_x.py::test_x\n1 passed in 0.01s\n"}
	})
	x.Env["PYTEST_ADDOPTS"] = "-k ok"
	_ = tree.Seed("se.yaml", []byte("components: {se: {config: {sentinel: {tests.command: make check}}}}\n"))
	_ = tree.Seed("tests/test_x.py", []byte("# traces: app\ndef test_x():\n    pass\n"))
	if _, err := g.CommitAll("a test", false); err != nil {
		t.Fatal(err)
	}
	a := Push(x, schema(), "")
	var said strings.Builder
	for _, w := range a.Warnings {
		said.WriteString(w.Cause + "\n")
	}
	if a.Kind != cli.Done || !strings.Contains(said.String(), "a.md can have changed while the push ran") || !strings.Contains(said.String(), "PYTEST_ADDOPTS=-k ok can leave tests out") {
		t.Errorf("%+v", a)
	}
	if b, err := g.Show("main", "a.md"); err != nil || string(b) != "a\n" {
		t.Errorf("main has %q, %v; want the text that was committed", b, err)
	}
}
