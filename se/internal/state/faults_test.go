package state

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/testkit/faults"
	wstate "se/internal/work/state"
)

// Whatever call of a door fails during a command that writes, the person reads it, and the same command again does the
// whole job (or says that it is done).
func TestCommandsWithAFault(t *testing.T) {
	// headAdds says whether the last commit is the message with these files alone, and nothing is left to commit.
	headAdds := func(g *vcs.Fake, message string, ps ...string) error {
		l, err := g.Log("HEAD")
		if err != nil || len(l) < 2 || !strings.HasPrefix(l[0].Message, message) || !slices.Equal(l[0].Files, ps) || len(ps) > 0 && strings.HasPrefix(l[1].Message, message) {
			return fmt.Errorf("the commits: %+v %v", l, err)
		}
		left, err := g.Changed("HEAD")
		if err != nil || len(left) != 0 {
			return fmt.Errorf("not committed: %v %v", left, err)
		}
		return nil
	}
	holds := func(x sio.IO, p, text string) error {
		if b, err := x.Files.Read(p); err != nil || !strings.Contains(string(b), text) {
			return fmt.Errorf("%s is %q %v; want %q in it", p, b, err, text)
		}
		return nil
	}
	// output is a project with a process of its own, and the output of its step s3, which has an input.
	output := func(tree *files.Fake, g *vcs.Fake) {
		_ = tree.Seed(stepsFile, []byte(changeModel))
		_ = tree.Seed("ch2/s.md", []byte("# Story\n"))
		if _, err := g.CommitAll("the input", false); err != nil {
			t.Fatal(err)
		}
		_ = tree.Seed("ch3/f.md", []byte("# Function\n"))
	}
	for name, c := range map[string]struct {
		given   func(tree *files.Fake, g *vcs.Fake)
		command func(x sio.IO) cli.Answer
		check   func(x sio.IO, g *vcs.Fake) error
		done    string // the refusal of a second run after a whole first one
		half    string // the refusal of a second run after a first one that left something, and said what to do
	}{
		"a step": {
			given:   output,
			command: func(x sio.IO) cli.Answer { return CommitStep(x, "s3") },
			check:   func(_ sio.IO, g *vcs.Fake) error { return headAdds(g, "step s3", "ch3/f.md") },
			done:    "committed already"},
		"step done": {
			given: func(tree *files.Fake, g *vcs.Fake) { output(tree, g); _, _ = g.CommitAll("squashed", false) },
			command: func(x sio.IO) cli.Answer {
				return StepCmd(x, []string{"done", "s3", "--reason", "squashed"})
			},
			check: func(_ sio.IO, g *vcs.Fake) error { return headAdds(g, "step s3 (marked done)") }},
		"a new project": {
			given:   func(tree *files.Fake, _ *vcs.Fake) { tree.Delete("se.yaml") }, // the folder of the call is none
			command: func(x sio.IO) cli.Answer { return New(x, cli.Term{}, false, []string{"demo"}) },
			check: func(x sio.IO, _ *vcs.Fake) error {
				return errors.Join(holds(x, "demo/.gitignore", ".se/"), holds(x, "demo/se.yaml", "project:"))
			},
			half: "demo exists"}, // the first answer says: remove it
		"the missing files": {
			given:   func(tree *files.Fake, _ *vcs.Fake) { _ = tree.Seed(".gitignore", []byte("mine")) },
			command: func(x sio.IO) cli.Answer { return New(x, cli.Term{}, false, nil) },
			check: func(x sio.IO, _ *vcs.Fake) error {
				return errors.Join(holds(x, ".gitignore", "mine\n# files SE"), holds(x, "se.yaml", "rule.chk-031.level: warning"))
			}},
		"a change request": {
			given: func(tree *files.Fake, _ *vcs.Fake) { _ = tree.Seed("docs/changes/CR-4.md", []byte("theirs\n")) },
			command: func(x sio.IO) cli.Answer {
				return Change(x, []string{"add", "an idea", "--enters", "kickoff"}, items)
			},
			check: func(x sio.IO, _ *vcs.Fake) error {
				return errors.Join(holds(x, "docs/changes/CR-4.md", "theirs"), holds(x, "docs/changes/CR-5.md", "an idea"))
			}},
		"a change request that is dropped": {
			given: func(tree *files.Fake, _ *vcs.Fake) {
				_ = tree.Seed("docs/changes/CR-4.md", wstate.Request{ID: "CR-4", Enters: "kickoff", State: "open", Idea: "an idea"}.Text())
			},
			command: func(x sio.IO) cli.Answer {
				return Change(x, []string{"drop", "CR-4", "--reason", "too late"}, items)
			},
			check: func(x sio.IO, _ *vcs.Fake) error {
				return errors.Join(holds(x, "docs/changes/CR-4.md", "too late"), holds(x, "docs/changes/CR-4.md", "an idea"))
			},
			done: "closed already"},
		"the handover": {
			command: func(x sio.IO) cli.Answer { return Handover(x) },
			check:   func(x sio.IO, _ *vcs.Fake) error { return holds(x, ".se/handover.md", "Next: kickoff") }},
	} {
		t.Run(name, func(t *testing.T) {
			faults.Command(t, func(t *testing.T) (sio.IO, func(cli.Answer) error) {
				x, tree, g := project(t, "work")
				if c.given != nil {
					c.given(tree, g)
				}
				return x, func(a cli.Answer) error {
					if c.half != "" && strings.Contains(a.Note.Cause, c.half) {
						return nil
					}
					if a.Kind != cli.Done && (c.done == "" || !strings.Contains(a.Note.Cause, c.done)) {
						return errors.New("the next try did not go through")
					}
					return c.check(x, g)
				}
			}, c.command)
		})
	}
}

// gateModel is a process model of four steps and one gate.
const gateModel = `package model

uses: {
	s2: #Step & {owns: ["ch2/"]}
	s3: #Step & {inputs: ["s2"], owns: ["ch3/"]}
	G3: #Step & {kind: "gate", inputs: ["s3"], owns: ["g/"]}
	s6: #Step & {inputs: ["G3"], owns: ["ch6/"]}
}
`

// Only the merge writes the default branch. While Git does not answer, a step does not either: nobody knows then what is checked out.
func TestNoFaultLetsAStepWriteTheDefaultBranch(t *testing.T) {
	faults.Lasting(t, func(t *testing.T, d *faults.Doors) {
		x, tree, g := project(t, "main")
		g.InitBare("/far")
		if err := errors.Join(g.AddRemote("origin", "/far"), g.Push("origin", "main")); err != nil {
			t.Fatal(err)
		}
		was, _ := g.Head("main")
		_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
		a := CommitStep(d.Wrap(x), "kickoff")
		if now, _ := g.Head("main"); a.Kind == cli.Done || now.ID != was.ID {
			t.Errorf("%s fails, and the step is on the default branch: %+v", d.Last, a)
		}
	})
}

// Work that no remote has is never told as pushed: when Git does not say it, se state fails or says that nobody knows.
func TestNoFaultTellsThatAllIsPushed(t *testing.T) {
	faults.Lasting(t, func(t *testing.T, d *faults.Doors) {
		x, tree, g := project(t, "work")
		g.InitBare("/far")
		if err := errors.Join(g.AddRemote("origin", "/far"), g.Push("origin", "main")); err != nil {
			t.Fatal(err)
		}
		_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
		if _, err := g.CommitAll("work", false); err != nil {
			t.Fatal(err)
		}
		_ = tree.Seed(UnderWayPath, []byte("branch: work\n"))
		st, err := ReadStatus(d.Wrap(x))
		if _, _, broken := ReadUnderWay(d.Wrap(x).Files); err == nil && (st.Local == "" || broken != nil && !strings.Contains(st.Local, faults.Err.Error())) {
			t.Errorf("%s fails, and the state says %q of the push", d.Last, st.Local)
		}
		tree.Delete(UnderWayPath)
		if st, err := ReadStatus(d.Wrap(x)); err == nil && st.Local == "" && !strings.HasSuffix(d.Last, "Branch") {
			t.Errorf("%s fails, and the state says nothing of the push", d.Last)
		}
	})
}
