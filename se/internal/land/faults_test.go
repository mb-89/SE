package land

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/state/githook"
	"se/internal/testkit/faults"
)

// inLand has the fault tests fail a call below each line of this package, not one of each kind alone.
const inLand = "se/internal/land"

// inTests is the package that asks the tests for a push and a release.
const inTests = "se/internal/testsel/part"

// lines is inLand for a push and a release, which fail at each call with SE_REAL=1.
func lines() []string {
	if os.Getenv("SE_REAL") == "1" {
		return nil
	}
	return []string{inLand, inTests}
}

// Whatever call fails during a push, the person reads it, has every change, and the next push does the whole job.
func TestPushWithAFault(t *testing.T) {
	for _, remote := range []bool{true, false} {
		faults.Command(t, func(t *testing.T) (sio.IO, func(cli.Answer) error) {
			x, tree, g := world(t)
			if remote {
				far(t, g)
			}
			_, empty := func() (string, error) {
				_ = g.Checkout("main")
				return g.CommitEmpty("push old to dev", sio.Trailers{{Key: "SE-Push-Dev", Value: "4"}})
			}()
			if err := errors.Join(empty, g.Checkout("work")); err != nil {
				t.Fatal(err)
			}
			_ = tree.Seed("a.md", []byte("changed\n"))
			return x, func(a cli.Answer) error { return pushed(x, g, a, remote) }
		}, func(x sio.IO) cli.Answer { return Push(x, schema(), "", verify) }, lines()...)
	}
}

// stops are the worlds in which a push must stop, by what stops it. Each changes the world that world made, on the branch work.
func stops(t *testing.T) map[string]func(x sio.IO, g *vcs.Fake) sio.IO {
	seed := func(x sio.IO, p, s string) { _ = x.Files.(*files.Fake).Seed(p, []byte(s)) }
	commit := func(x sio.IO, g *vcs.Fake, p, s string) {
		seed(x, p, s)
		if _, err := g.Commit(p, nil, []string{p}); err != nil {
			t.Fatal(err)
		}
	}
	return map[string]func(x sio.IO, g *vcs.Fake) sio.IO{
		"an error of the checks": func(x sio.IO, g *vcs.Fake) sio.IO {
			commit(x, g, "ch6/contracts.json", noUsers)
			return x
		},
		"an open critical finding": func(x sio.IO, _ *vcs.Fake) sio.IO {
			given(t, x, api.Finding{Rule: "chk-039", Path: ".se/op.log", Severity: "critical", Cause: "it does not read", Remedy: "repair it"})
			return x
		},
		"a handover file": func(x sio.IO, g *vcs.Fake) sio.IO {
			commit(x, g, "docs/handover.md", "# Handover\n")
			return x
		},
		"a compiled program": func(x sio.IO, g *vcs.Fake) sio.IO {
			commit(x, g, "bin/tool", "\x7fELF\x00\x01")
			return x
		},
		"a test that fails": func(x sio.IO, g *vcs.Fake) sio.IO {
			result := "FAILED"
			return pyWorld(t, x, func(p, s string) { commit(x, g, p, s) }, &result)
		},
		"a test command that fails": func(x sio.IO, g *vcs.Fake) sio.IO {
			x.Programs, x.Clock = redCommand(), clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
			commit(x, g, "se.yaml", "components: {se: {config: {sentinel: {tests.command: make test}}}}\n")
			return x
		},
		"a test command of the process that fails": func(x sio.IO, g *vcs.Fake) sio.IO {
			x.Programs, x.Clock = redCommand(), clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
			commit(x, g, "se.yaml", "project: {name: a}\n")
			commit(x, g, "docs/shape.md", "# Shape\n\nTest command: make check\n")
			commit(x, g, "src/a.txt", "the code\n")
			return x
		},
		"a rule that the project made an error": func(x sio.IO, g *vcs.Fake) sio.IO {
			commit(x, g, "se.yaml", "rule.chk-011.level: error\n")
			commit(x, g, "notes/a.md", "We leverage a note.\n")
			return x
		},
		"a join that lost an item": func(x sio.IO, g *vcs.Fake) sio.IO {
			lostJoin(t, x, g)
			x.Hub = indexHub(t, x.Files, g) // the join brings an item: without an index the push stops for that alone
			return x
		},
	}
}

// redCommand is a shell in which every command fails.
func redCommand() *programs.Fake {
	p := programs.NewFake()
	p.TeachProgram("sh", func([]string, string) sio.Result { return sio.Result{Exit: 1, Stdout: "1 failed\n"} })
	return p
}

// faulty runs the command with each fault, once and for good.
func faulty(t *testing.T, run func(t *testing.T, d *faults.Doors)) {
	faults.Each(t, run, inLand, inTests)
	faults.Lasting(t, run)
}

// some are the stops of these names. The other ways to push share their checks with se push, so these are enough for them.
func some(t *testing.T, names ...string) map[string]func(x sio.IO, g *vcs.Fake) sio.IO {
	out := stops(t)
	maps.DeleteFunc(out, func(n string, _ func(x sio.IO, g *vcs.Fake) sio.IO) bool { return !slices.Contains(names, n) })
	if len(out) != len(names) {
		t.Fatal("one of these is no stop: ", names)
	}
	return out
}

// No fault opens the gate: a push that something stops is stopped too when a door fails, in each call.
func TestNoFaultLetsAStoppedPushThrough(t *testing.T) {
	for name, stop := range stops(t) {
		x, _, g := world(t)
		x = stop(x, g)
		if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal {
			t.Fatalf("%s, with no fault: %+v", name, a)
		}
		faulty(t, func(t *testing.T, d *faults.Doors) {
			x, _, g := world(t)
			b := far(t, g)
			x = stop(x, g)
			was := b.Refs["main"]
			a := Push(d.Wrap(x), schema(), "", verify)
			if a.Kind == cli.Done || b.Refs["main"] != was {
				t.Errorf("%s: %s fails, and the push goes through: %+v", name, d.Last, a)
			}
		})
	}
}

// So it is with the push of the default branch itself, and with that of a card: nothing goes, and no other branch moves.
func TestNoFaultLetsTheOtherPushesThrough(t *testing.T) {
	for name, stop := range some(t, "a rule that the project made an error", "a join that lost an item") {
		faults.Lasting(t, func(t *testing.T, d *faults.Doors) {
			x, _, g := world(t)
			b := far(t, g)
			x = stop(x, g)
			tip, err := g.Head("work")
			if err = errors.Join(err, g.Checkout("main"), g.FastForward("work", tip.ID)); err == nil {
				_, _, err = g.Merge("work", "all of it", nil)
			}
			if err != nil {
				t.Fatal(name, err)
			}
			was := b.Refs["main"]
			if a := PushWork(d.Wrap(x), schema(), "", verify); a.Kind == cli.Done || b.Refs["main"] != was {
				t.Errorf("%s, on main: %s fails, and the push goes through: %+v", name, d.Last, a)
			}
		})
	}
	const good = "nothing" // stops this card, and its push writes no other branch all the same
	cards := some(t, "a test command of the process that fails", "a join that lost an item")
	cards[good] = func(x sio.IO, _ *vcs.Fake) sio.IO { return x }
	for name, stop := range cards {
		faults.Lasting(t, func(t *testing.T, d *faults.Doors) {
			x, tree, g := world(t)
			_ = tree.Seed(state.FlowTool, []byte("the flow tool\n"))
			if _, err := g.Commit("the flow", nil, []string{state.FlowTool}); err != nil {
				t.Fatal(err)
			}
			b := far(t, g)
			x = stop(x, g)
			if err := g.CheckoutNew("work/12"); err != nil {
				t.Fatal(err)
			}
			was := b.Refs["main"]
			if a := PushWork(d.Wrap(x), schema(), "", verify); a.Kind == cli.Done && name != good || b.Refs["main"] != was || b.Refs["work/12"] != "" && name != good {
				t.Errorf("%s, of a card: %s fails, and the push goes through: %+v", name, d.Last, a)
			}
		})
	}
}

// A push by hand goes when SE has no verdict, for a broken SE keeps nobody from it. It never goes without a word.
func TestAPushByHandSaysWhatWasNotChecked(t *testing.T) {
	for name, stop := range some(t, "a rule that the project made an error", "an open critical finding", "a join that lost an item") {
		for _, branch := range []string{"main", "work"} {
			if branch == "work" && !strings.Contains(name, "join") {
				continue // the checks are for the default branch and the release branch
			}
			faults.Lasting(t, func(t *testing.T, d *faults.Doors) {
				x, _, g := world(t)
				far(t, g)
				x = stop(x, g)
				line := lineTo(t, x, branch, none)
				if main, err := g.Head("main"); err == nil && branch == "main" {
					line = lineTo(t, x, branch, main.ID)
				}
				if a := asked(d.Wrap(x), line); a.Kind == cli.Done && len(a.Warnings) == 0 {
					t.Errorf("%s, to %s: %s fails, and the push goes without a word", name, branch, d.Last)
				}
				if branch == "main" {
					if a := PrePush(d.Wrap(x), schema(), nil, nil, githook.StartHooks, verify); a.Kind == cli.Done && len(a.Warnings) == 0 {
						t.Errorf("%s, asked by a person: %s fails, and the push may go", name, d.Last)
					} else if a.Kind == cli.Done && d.Last != "" {
						unknown := regexp.MustCompile("(DefaultBranch|Head HEAD|Head refs/remotes/origin/main)$").MatchString(d.Last) // what goes, and to which branch
						if says := a.Result == "a push of this commit to main may go"; says == unknown || !says && a.Result != "" {
							t.Errorf("%s, asked by a person: %s fails, and it says %q", name, d.Last, a.Result)
						}
					}
				}
			})
		}
	}
}

func TestReleaseWithAFault(t *testing.T) {
	faults.Command(t, func(t *testing.T) (sio.IO, func(cli.Answer) error) {
		x, tree, g, _ := releaseWorld(t)
		if err := g.Tag("v0.1.0", ""); err != nil {
			t.Fatal(err)
		}
		commit(t, tree, g, "notes/a.txt", "feat: a")
		far(t, g)
		return x, func(a cli.Answer) error { return released("v0.2.0")(x, g, a) }
	}, func(x sio.IO) cli.Answer {
		a, _ := release(x, "y\n")
		return a
	}, lines()...)
}

// No fault makes a release of a tree that is not good: an open warning, a failed test, and tests that did not run stop it.
func TestNoFaultLetsAStoppedReleaseThrough(t *testing.T) {
	for name, stop := range map[string]func(x sio.IO, g *vcs.Fake) sio.IO{
		"an open warning": func(x sio.IO, _ *vcs.Fake) sio.IO {
			given(t, x, api.Finding{Rule: "chk-031", Path: "se.yaml", Line: 1, Severity: "warning", Cause: "main point late", Remedy: "put it first"})
			return x
		},
		"a test that fails": func(x sio.IO, g *vcs.Fake) sio.IO {
			result := "FAILED"
			return pyWorld(t, x, func(p, s string) {
				_ = x.Files.(*files.Fake).Seed(p, []byte(s))
				if _, err := g.Commit("feat: "+p, nil, []string{p}); err != nil {
					t.Fatal(err)
				}
			}, &result)
		},
	} {
		faulty(t, func(t *testing.T, d *faults.Doors) {
			x, _, g, _ := releaseWorld(t)
			x = stop(x, g)
			b := far(t, g)
			a, said := release(d.Wrap(x), "y\n")
			if tags, _ := g.Tags(); a.Kind == cli.Done || len(tags) > 0 || b.Refs["release"] != "" || strings.Contains(said, "Push and tag?") {
				t.Errorf("%s: %s fails, and the release goes through: %+v", name, d.Last, a)
			}
		})
	}
}

// A settings file that does not read stops a push and a release: the defaults would count, and a rule that the person made an error
// would be none. A push by hand goes, and says it.
func TestSettingsThatDoNotReadStopThePush(t *testing.T) {
	y, _, h := world(t)
	_ = y.Files.(*files.Fake).Seed("se.yaml", []byte("rule.chk-028.level: eror\n")) // it reads, and is no level
	if _, err := h.Commit("settings", nil, []string{"se.yaml"}); err != nil {
		t.Fatal(err)
	}
	if a := Push(y, schema(), "", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "chk-028") {
		t.Errorf("a level that is none: %+v", a)
	}
	broken := func(x sio.IO, g *vcs.Fake) {
		t.Helper()
		_ = x.Files.(*files.Fake).Seed("se.yaml", []byte("rule.chk-011.level: error\nproject: [\n"))
		if _, err := g.Commit("settings", nil, []string{"se.yaml"}); err != nil {
			t.Fatal(err)
		}
	}
	x, _, g := world(t)
	broken(x, g)
	if a := asked(x, lineTo(t, x, "main", none)); a.Kind != cli.Done || len(a.Warnings) == 0 || !strings.Contains(a.Warnings[0].Cause, "checked with the defaults") {
		t.Errorf("by hand: %+v", a)
	}
	if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "cannot read the settings (") {
		t.Errorf("se push: %+v", a)
	}
	x, _, g, _ = releaseWorld(t)
	broken(x, g)
	if a, said := release(x, "y\n"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "cannot read the settings of the project (") || said != "" {
		t.Errorf("se release: %+v, said %q", a, said)
	}
}

// While the item index does not answer, the rules on the IDs check nothing: such a tree is not released, and the refusal names them.
func TestNoReleaseWhileTheIndexIsSilent(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	commit(t, tree, g, "docs/F1.md", "feat: an item")
	_ = tree.Seed("docs/F1.md", []byte("---\nid: F1\nkind: requirement\ntraces: [UC1]\n---\n\nIt works.\n"))
	if _, err := g.Commit("feat: its text", nil, []string{"docs/F1.md"}); err != nil {
		t.Fatal(err)
	}
	a, said := release(x, "y\n")
	if tags, _ := g.Tags(); a.Kind == cli.Done || !strings.Contains(a.Note.Cause, "needs the item index (") || len(tags) > 0 {
		t.Errorf("%+v, said %q, tags %v", a, said, tags)
	}
}

// A branch that raised the version, and whose push stopped, raises it no second time when Git does not answer.
func TestNoFaultRaisesTheVersionTwice(t *testing.T) {
	faults.Lasting(t, func(t *testing.T, d *faults.Doors) {
		x, tree, g := versionWorld(t)
		put(t, tree, g, "ch6/contracts.json", noUsers)
		if a := Push(x, versioned(), "patch", verify); a.Kind != cli.Refusal {
			t.Errorf("the first push: %+v", a)
		}
		put(t, tree, g, "ch6/contracts.json", `{"contracts": {}}`+"\n")
		if a := Push(d.Wrap(x), versioned(), "patch", verify); versionOn(g, "work") != "1.3.1\n" {
			t.Errorf("%s fails, and the version is %q: %+v", d.Last, versionOn(g, "work"), a)
		}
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
	log, _ := g.Log("main")
	numbers := map[string]bool{}
	for _, c := range log {
		n := c.Trailers.Get("SE-Push-Dev")
		if n != "" && numbers[n] {
			return errors.New("two pushes have the number " + n)
		}
		numbers[n] = true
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

// released gives the check of what is wrong after a release with this tag.
func released(tag string) func(x sio.IO, g *vcs.Fake, a cli.Answer) error {
	return func(_ sio.IO, g *vcs.Fake, a cli.Answer) error {
		if a.Kind != cli.Done && !strings.Contains(a.Note.Remedy, "git push origin "+tag) {
			return errors.New("the next release did not go through")
		}
		if b, err := g.Branch(); b != "main" {
			return fmt.Errorf("on %q %v", b, err)
		}
		tip, _ := g.Head("release")
		var here []string
		tags, _ := g.Tags()
		for _, v := range tags {
			if v.ID == tip.ID {
				here = append(here, v.Name)
			}
		}
		if len(here) != 1 || here[0] != tag || g.Bare("/far").Refs["release"] != tip.ID {
			return fmt.Errorf("tags %v, release at %s, the remote's at %s", tags, tip.ID, g.Bare("/far").Refs["release"])
		}
		if g.Bare("/far").Tags[tag] == "" && a.Kind == cli.Done && len(a.Warnings) == 0 {
			return errors.New("the remote has no tag, and the answer does not say it")
		}
		return nil
	}
}

// noFar is a Git that cannot say what the remote's default branch has: nobody knows then what the release leaves out.
type noFar struct {
	sio.VersionControl
	log bool // the commits do not read, else the branch
}

func (g noFar) Head(ref string) (sio.Commit, error) {
	if ref == "refs/remotes/origin/main" && !g.log {
		return sio.Commit{}, errors.New("a broken ref")
	}
	return g.VersionControl.Head(ref)
}

func (g noFar) Log(rng string) ([]sio.Commit, error) {
	if rng == "HEAD..refs/remotes/origin/main" && g.log {
		return nil, errors.New("a broken object")
	}
	return g.VersionControl.Log(rng)
}

// A release stops where Git cannot say what the remote's default branch has more, before the question and before any tag.
func TestAReleaseStopsWhereTheRemoteDoesNotRead(t *testing.T) {
	for _, draft := range []bool{false, true} {
		for _, log := range []bool{false, true} {
			x, tree, g, _ := releaseWorld(t)
			commit(t, tree, g, "notes/a.txt", "feat: a")
			far(t, g)
			if err := g.Push("origin", "main"); err != nil {
				t.Fatal(err)
			}
			if draft {
				_ = tree.Seed("docs/need.md", []byte("# Need\n"))
			}
			x.VCS = noFar{g, log}
			a, said := release(x, "y\n")
			if tags, _ := g.Tags(); a.Kind == cli.Done || !strings.Contains(a.Note.Cause, "a broken") || strings.Contains(said, "Push and tag?") || len(tags) > 0 {
				t.Errorf("draft %v, log %v: %+v, said %q, tags %v", draft, log, a, said, tags)
			}
		}
	}
}
