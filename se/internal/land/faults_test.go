package land

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/testkit/faults"
)

// Whatever call fails during a push, the person reads it, has every change, and the next push does the whole job.
func TestPushWithAFault(t *testing.T) {
	for _, remote := range []bool{true, false} {
		faults.Command(t, func() (sio.IO, func(cli.Answer) error) {
			x, tree, g := world(t)
			if remote {
				far(t, g)
			}
			_ = tree.Seed("a.md", []byte("changed\n"))
			return x, func(a cli.Answer) error { return pushed(x, g, a, remote) }
		}, func(x sio.IO) cli.Answer { return Push(x, schema()) })
	}
}

// No fault opens the gate: a push that a finding stops is stopped too when a door fails, in each call. The finding is
// one of the checks of this push, or an open critical one of another file. So it is with a handover file in the work, and
// with a test that fails.
func TestNoFaultLetsAStoppedPushThrough(t *testing.T) {
	for name, stop := range map[string]func(x sio.IO, g *vcs.Fake) sio.IO{
		"an error of the checks": func(x sio.IO, g *vcs.Fake) sio.IO {
			_ = x.Files.(*files.Fake).Seed("ch6/contracts.json", []byte(noUsers))
			if _, err := g.CommitAll("contracts", false); err != nil {
				t.Fatal(err)
			}
			return x
		},
		"an open critical finding": func(x sio.IO, _ *vcs.Fake) sio.IO {
			given(t, x, api.Finding{Rule: "se-003", Path: ".se/op.log", Severity: "critical", Cause: "it does not read", Remedy: "repair it"})
			return x
		},
		"a handover file": func(x sio.IO, g *vcs.Fake) sio.IO {
			_ = x.Files.(*files.Fake).Seed("docs/handover.md", []byte("# Handover\n"))
			if _, err := g.Commit("handover", nil, []string{"docs/handover.md"}); err != nil {
				t.Fatal(err)
			}
			return x
		},
		"a test that fails": func(x sio.IO, g *vcs.Fake) sio.IO {
			result := "FAILED"
			return pyWorld(t, x, func(p, s string) {
				_ = x.Files.(*files.Fake).Seed(p, []byte(s))
				if _, err := g.Commit(p, nil, []string{p}); err != nil {
					t.Fatal(err)
				}
			}, &result)
		},
	} {
		x, _, g := world(t)
		x = stop(x, g)
		if a := Push(x, schema()); a.Kind != cli.Refusal {
			t.Fatalf("%s, with no fault: %+v", name, a)
		}
		faults.Each(t, func(d *faults.Doors) {
			x, _, g := world(t)
			b := far(t, g)
			x = stop(x, g)
			was := b.Refs["main"]
			a := Push(d.Wrap(x), schema())
			if len(a.Warnings) > 0 && strings.Contains(a.Warnings[0].Cause, "python tests not run: pytest stopped") {
				return // SE's rule se-007: tests that cannot run are a warning, which stops the release and not the push
			}
			if a.Kind == cli.Done || b.Refs["main"] != was {
				t.Errorf("%s: %s fails, and the push goes through: %+v", name, d.Last, a)
			}
		})
	}
}

func TestReleaseWithAFault(t *testing.T) {
	faults.Command(t, func() (sio.IO, func(cli.Answer) error) {
		x, tree, g, _ := releaseWorld(t)
		commit(t, tree, g, "notes/a.txt", "feat: a")
		far(t, g)
		return x, func(a cli.Answer) error { return released(x, g, a) }
	}, func(x sio.IO) cli.Answer {
		a, _ := release(x, "y\n")
		return a
	})
}

// pushed says what is wrong after a push of the world of these tests.
func pushed(x sio.IO, g *vcs.Fake, a cli.Answer, remote bool) error {
	if a.Kind != cli.Done && !strings.Contains(a.Note.Cause, "nothing to push") {
		return errors.New("the next push did not go through")
	}
	if b, err := x.Files.Read("a.md"); string(b) != "changed\n" {
		return fmt.Errorf("a.md is %q %v", b, err)
	}
	if b, err := g.Branch(); b != "work" {
		return fmt.Errorf("on %q %v", b, err)
	}
	if b, err := g.Show("main", "notes/a.md"); string(b) != "A note.\n" {
		return fmt.Errorf("main holds the note %q %v", b, err)
	}
	if main, _ := g.Head("main"); remote && g.Bare("/far").Refs["main"] != main.ID {
		return errors.New("the remote has another main")
	}
	if _, ok, err := state.ReadUnderWay(x.Files); ok || err != nil {
		return errors.New("the record stays")
	}
	if err := g.Stash(); err != nil {
		return err
	}
	if err := errors.Join(g.Unstash(), g.Unstash()); !errors.Is(err, sio.ErrNotFound) {
		return errors.New("something is still put aside")
	}
	return nil
}

// released says what is wrong after a release of the world of these tests.
func released(_ sio.IO, g *vcs.Fake, a cli.Answer) error {
	if a.Kind != cli.Done && !strings.Contains(a.Note.Remedy, "git push origin v0.1.0") {
		return errors.New("the next release did not go through")
	}
	if b, err := g.Branch(); b != "main" {
		return fmt.Errorf("on %q %v", b, err)
	}
	tip, _ := g.Head("release")
	if tags, _ := g.Tags(); len(tags) != 1 || tags[0].ID != tip.ID || g.Bare("/far").Refs["release"] != tip.ID {
		return fmt.Errorf("tags %v, release at %s, the remote's at %s", tags, tip.ID, g.Bare("/far").Refs["release"])
	}
	if g.Bare("/far").Tags["v0.1.0"] == "" && a.Kind == cli.Done && len(a.Warnings) == 0 {
		return errors.New("the remote has no tag, and the answer does not say it")
	}
	return nil
}
