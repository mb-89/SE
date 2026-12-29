package land

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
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
			_, empty := func() (string, error) {
				_ = g.Checkout("main")
				return g.CommitEmpty("push old to dev", sio.Trailers{{Key: "SE-Push-Dev", Value: "4"}})
			}()
			if err := errors.Join(empty, g.Checkout("work")); err != nil {
				t.Fatal(err)
			}
			_ = tree.Seed("a.md", []byte("changed\n"))
			return x, func(a cli.Answer) error { return pushed(x, g, a, remote) }
		}, func(x sio.IO) cli.Answer { return Into(x, schema(), "main") })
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
			given(t, x, api.Finding{Rule: "chk-039", Path: ".se/op.log", Severity: "critical", Cause: "it does not read", Remedy: "repair it"})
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
		if a := Into(x, schema(), "main"); a.Kind != cli.Refusal {
			t.Fatalf("%s, with no fault: %+v", name, a)
		}
		faults.Each(t, func(d *faults.Doors) {
			x, _, g := world(t)
			b := far(t, g)
			x = stop(x, g)
			was := b.Refs["main"]
			a := Into(d.Wrap(x), schema(), "main")
			if a.Kind == cli.Done || b.Refs["main"] != was {
				t.Errorf("%s: %s fails, and the push goes through: %+v", name, d.Last, a)
			}
		})
	}
}

// A push whose change breaks a Go test does not go through, whatever call of a door fails: a choice of tests that a fault ends takes no
// repository for one with no Go. The change is code, or a file that a test of the module says it reads.
func TestNoFaultHidesABrokenGoTestFromAPush(t *testing.T) {
	for changed, each := range map[string]func(*testing.T, func(*faults.Doors)){"se/a/a.go": faults.Each, "se/docs/flow.yaml": faults.All} {
		each(t, func(d *faults.Doors) {
			x, tree, g := world(t)
			tree.Repo = "/r"
			commit := func(p, text string) {
				_ = tree.Seed(p, []byte(text))
				if _, err := g.Commit(p, nil, []string{p}); err != nil {
					t.Fatal(err)
				}
			}
			_ = g.Checkout("main")
			commit("se/go.mod", "module m\n\ngo 1.24\n")
			commit("se/a/a.go", "package a\n\nfunc F() int { return 1 }\n")
			commit("se/a/a_test.go", "package a\n\nimport \"testing\"\n\n// se: reads ../docs/flow.yaml\n\nfunc TestF(t *testing.T) { F() }\n")
			commit("se/docs/flow.yaml", "a: 1\n")
			b := far(t, g)
			_ = g.Checkout("work")
			if _, _, err := g.Merge("main", "join", nil); err != nil {
				t.Fatal(err)
			}
			commit(changed, map[string]string{"se/a/a.go": "package a\n\nfunc F() int { return 2 }\n", "se/docs/flow.yaml": "a: 2\n"}[changed])
			p := programs.NewFake()
			p.TeachProgram("go", func(args []string, _ string) sio.Result {
				if slices.Contains(args, "test") {
					return sio.Result{Exit: 1, Stdout: `{"Action":"fail","Package":"m/a","Test":"TestF"}`}
				}
				return sio.Result{Stdout: `{"ImportPath": "m/a", "Name": "a", "Dir": "/r/se/a", "GoFiles": ["a.go"], "TestGoFiles": ["a_test.go"], "TestImports": ["testing"]}
{"ImportPath": "m/a.test", "Dir": "/tmp/go-build", "Deps": ["m/a"]}`}
			})
			x.Programs = p
			was := b.Refs["main"]
			a := Into(d.Wrap(x), schema(), "main")
			said := fmt.Sprintf("%+v", a)
			if a.Kind == cli.Done || b.Refs["main"] != was || !strings.Contains(said, "TestF") && (d.At == 0 || !strings.Contains(said, faults.Err.Error())) {
				t.Errorf("%s: %s fails: %s", changed, d.Last, said)
			}
		})
	}
}

func TestReleaseWithAFault(t *testing.T) {
	faults.Command(t, func() (sio.IO, func(cli.Answer) error) {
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
	})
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
		faults.Each(t, func(d *faults.Doors) {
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
