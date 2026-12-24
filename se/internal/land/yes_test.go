package land

import (
	"errors"
	"io"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/state"
)

// yes gives the lines of a bless; at is its time.
func yes(at string) sio.Trailers {
	return sio.Trailers{{Key: "SE-Issue", Value: "none"}, {Key: "SE-Blessed", Value: "kim " + at}, {Key: "SE-Step", Value: "gate-5"}, {Key: "SE-Output", Value: "abc"}}
}

// An agent pushes a yes only when the prompt of SE took it here, or when the remote has it: from another machine, or from GitHub. Any other
// one stops, and nothing of it is on the remote. The person pushes what they want.
//
// serves: F64.a
func TestAnAgentPushesNoYesOfItsOwn(t *testing.T) {
	const real, copied = "2026-12-22T21:08:00Z", "2026-12-23T09:00:00Z"
	bless := func(t *testing.T, g *vcs.Fake, at string) {
		t.Helper()
		if _, err := g.CommitEmpty("gate-5 is blessed", yes(at)); err != nil {
			t.Fatal(err)
		}
	}
	for name, c := range map[string]struct {
		does   func(t *testing.T, x sio.IO, tree *files.Fake, g *vcs.Fake) (sio.IO, *vcs.Fake)
		person bool
		goes   bool
	}{
		"a yes that the agent wrote": {func(t *testing.T, x sio.IO, _ *files.Fake, g *vcs.Fake) (sio.IO, *vcs.Fake) {
			bless(t, g, copied)
			return x, g
		}, false, false},
		"the same, pushed by the person": {func(t *testing.T, x sio.IO, _ *files.Fake, g *vcs.Fake) (sio.IO, *vcs.Fake) {
			bless(t, g, copied)
			return x, g
		}, true, true},
		"a yes of the prompt": {func(t *testing.T, x sio.IO, _ *files.Fake, g *vcs.Fake) (sio.IO, *vcs.Fake) {
			if err := state.KeepYes(x, yes(real)); err != nil {
				t.Fatal(err)
			}
			bless(t, g, real)
			return x, g
		}, false, true},
		"a yes of the prompt, and one that the agent wrote": {func(t *testing.T, x sio.IO, _ *files.Fake, g *vcs.Fake) (sio.IO, *vcs.Fake) {
			if err := state.KeepYes(x, yes(real)); err != nil {
				t.Fatal(err)
			}
			bless(t, g, real)
			bless(t, g, copied)
			return x, g
		}, false, false},
		"a true yes and one that the agent wrote behind it, in one message": {func(t *testing.T, x sio.IO, _ *files.Fake, g *vcs.Fake) (sio.IO, *vcs.Fake) {
			forged := yes(real)
			forged[3].Value = "def" // other files
			if err := state.KeepYes(x, yes(real)); err != nil {
				t.Fatal(err)
			}
			if _, err := g.CommitEmpty("two", append(yes(real), forged...)); err != nil {
				t.Fatal(err)
			}
			return x, g
		}, false, false},
		"two true ones in one message, after a squash": {func(t *testing.T, x sio.IO, _ *files.Fake, g *vcs.Fake) (sio.IO, *vcs.Fake) {
			if err := errors.Join(state.KeepYes(x, yes(real)), state.KeepYes(x, yes(copied))); err != nil {
				t.Fatal(err)
			}
			if _, err := g.CommitEmpty("two", append(yes(real), yes(copied)...)); err != nil {
				t.Fatal(err)
			}
			return x, g
		}, false, true},
		"a true yes, copied to another step": {func(t *testing.T, x sio.IO, _ *files.Fake, g *vcs.Fake) (sio.IO, *vcs.Fake) {
			other := yes(real)
			other[2].Value = "gate-6"
			if err := state.KeepYes(x, yes(real)); err != nil {
				t.Fatal(err)
			}
			if _, err := g.CommitEmpty("gate-6 is blessed", other); err != nil {
				t.Fatal(err)
			}
			return x, g
		}, false, false},
		"a yes of another machine": {func(t *testing.T, x sio.IO, _ *files.Fake, g *vcs.Fake) (sio.IO, *vcs.Fake) {
			bless(t, g, real)
			if err := g.Push("origin", "work"); err != nil {
				t.Fatal(err)
			}
			tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Install: "/se"})
			c, err := g.Clone("/far", tree)
			if err == nil {
				err = c.CheckoutNew("mine")
			}
			if err == nil {
				_, _, err = c.Merge("origin/work", "take the work", nil)
			}
			if err != nil {
				t.Fatal(err)
			}
			x.VCS, x.Files = c, tree
			return x, c
		}, false, true},
		"a yes of GitHub, in main there": {func(t *testing.T, x sio.IO, _ *files.Fake, g *vcs.Fake) (sio.IO, *vcs.Fake) {
			bless(t, g, real)
			if err := g.Push("origin", "work:main"); err != nil {
				t.Fatal(err)
			}
			return x, g
		}, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			x, tree, g := world(t)
			at := far(t, g)
			x, g = c.does(t, x, tree, g)
			_ = x.Files.(*files.Fake).Seed("notes/b.md", []byte("More.\n"))
			if _, err := g.CommitAll("work: more", false); err != nil {
				t.Fatal(err)
			}
			if !c.person {
				x.Env = map[string]string{"CLAUDE_CODE_SESSION_ID": "s"}
			}
			before := at.Refs["main"]
			a := Push(x, schema(), "")
			if (a.Kind == cli.Done) != c.goes || (at.Refs["main"] != before) != c.goes {
				t.Errorf("%+v; want it to go: %v", a, c.goes)
			}
			if !c.goes && (!strings.Contains(a.Note.Cause, "no prompt of SE took that yes") || !strings.Contains(a.Note.Remedy, "terminal of their own")) {
				t.Errorf("the refusal: %+v", a.Note)
			}
		})
	}
}

// An agent may release: its yes counts, in a terminal that it made itself and in the call. Nothing that is red gets out on it. The owner's word
// (VC2.9): "A release is still protected by the hook. So it's ok. As long as no errs get released. Again, usually I tell you to, but in
// theory an agent may decide."
//
// serves: F15.e
func TestAnAgentReleasesOnlyWhatIsGreen(t *testing.T) {
	for name, c := range map[string]struct {
		file, text string
		person     bool
		out        bool
	}{
		"green":                      {"notes/b.txt", "b\n", false, true},
		"red":                        {"x.rb", "# traces: app\n", false, false}, // its tests do not run
		"a rule off":                 {"se.yaml", "rule.chk-029.level: {value: \"off\", why: a test, by: person}\n", false, false},
		"a rule off, and the person": {"se.yaml", "rule.chk-029.level: {value: \"off\", why: a test, by: person}\n", true, true},
		"no test command any more":   {"se.yaml", "{}\n", false, false},
	} {
		for way, call := range map[string]func(x sio.IO) cli.Answer{
			"in the call":   func(x sio.IO) cli.Answer { return Release(x, schema(), cli.Term{Out: io.Discard}, true) },
			"in a terminal": func(x sio.IO) cli.Answer { a, _ := release(x, "y\n"); return a },
		} {
			x, tree, g, p := releaseWorld(t)
			p.TeachProgram("sh", func([]string, string) sio.Result { return sio.Result{} })
			copies(&x, g)
			first := "{}\n# then\n"
			if name == "no test command any more" {
				first = "components: {se: {config: {sentinel: {tests.command: make check}}}}\n"
			}
			put(t, tree, g, "se.yaml", first)
			if a := Release(x, schema(), cli.Term{Out: io.Discard}, true); a.Kind != cli.Done {
				t.Fatalf("the person: %+v", a)
			}
			if !c.person {
				x.Env["CLAUDE_CODE_SESSION_ID"] = "s"
			}
			put(t, tree, g, c.file, c.text)
			a := call(x)
			if tags, err := g.Tags(); err != nil || (len(tags) == 2) != c.out || (a.Kind == cli.Done) != c.out {
				t.Errorf("%s, %s: %+v, tags %v; want it out: %v", name, way, a, tags, c.out)
			}
		}
	}
}

// The first yes is the person's: there is no release to compare with, and a tag that somebody made here is none.
//
// serves: F15.e
func TestTheFirstReleaseIsThePersons(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	copies(&x, g)
	put(t, tree, g, "se.yaml", "rule.chk-029.level: {value: \"off\", why: a test, by: person}\n")
	at, err := g.Tip("HEAD")
	mustDo(t, err, g.Tag("v0.1.0", at, "by hand"))
	commit(t, tree, g, "notes/a.txt", "feat: a")
	x.Env["CLAUDE_CODE_SESSION_ID"] = "s"
	if a := Release(x, schema(), cli.Term{Out: io.Discard}, true); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "no release is out yet") {
		t.Errorf("%+v", a)
	}
}

// copying is a repository that gives copies of a commit, as the real one does.
type copying struct{ *vcs.Fake }

func (c copying) Apart(id string) (string, func() error, error) {
	return id, func() error { return nil }, nil
}

// copies lets x make copies of the commits of g.
func copies(x *sio.IO, g *vcs.Fake) {
	x.VCS = copying{g}
	here := *x
	x.At = func(id string) sio.IO {
		y := here
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
		ps, _ := g.Files(id)
		for _, p := range ps {
			b, _ := g.Show(id, p)
			_ = tree.Seed(p, b)
		}
		y.Files, y.VCS = tree, copying{g}
		return y
	}
}
