package land

import (
	"errors"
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
			a := Push(x, schema(), "", verify)
			if (a.Kind == cli.Done) != c.goes || (at.Refs["main"] != before) != c.goes {
				t.Errorf("%+v; want it to go: %v", a, c.goes)
			}
			if !c.goes && (!strings.Contains(a.Note.Cause, "no prompt of SE took that yes") || !strings.Contains(a.Note.Remedy, "terminal of their own")) {
				t.Errorf("the refusal: %+v", a.Note)
			}
		})
	}
}

// The y of an agent releases nothing, also in a terminal that it made itself, with the marks of its session or without them. That of the person
// does.
//
// serves: F15.e, F64.a
func TestAnAgentReleasesNothing(t *testing.T) {
	mark := map[string]string{"CLAUDE_CODE_SESSION_ID": "s"}
	for name, c := range map[string]struct {
		own    map[string]string
		above  []sio.Running
		person bool
	}{"the marks": {mark, nil, false}, "the marks taken away": {nil, []sio.Running{{Name: "script"}, {Name: "sh", Env: mark}}, false}, "the person": {nil, []sio.Running{{Name: "sh"}}, true}} {
		x, tree, g, p := releaseWorld(t)
		commit(t, tree, g, "notes/a.txt", "feat: a")
		x.Env, p.Over = c.own, c.above
		a, said := release(x, "y\n")
		tags, err := g.Tags()
		if err != nil || (len(tags) == 1) != c.person || strings.Contains(said, "Push and tag?") != c.person {
			t.Errorf("%s: %+v, tags %v, asked %q; want a release: %v", name, a, tags, said, c.person)
		}
	}
}
