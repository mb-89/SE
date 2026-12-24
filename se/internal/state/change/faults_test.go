package change

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/testkit/faults"
	wstate "se/internal/work/state"
)

// Whatever call of a door fails while SE keeps or drops an idea, the person reads it, and the same command again does the whole job (or
// says that it is done).
func TestAnIdeaWithAFault(t *testing.T) {
	holds := func(x sio.IO, p, text string) error {
		if b, err := x.Files.Read(p); err != nil || !strings.Contains(string(b), text) {
			return fmt.Errorf("%s is %q %v; want %q in it", p, b, err, text)
		}
		return nil
	}
	for name, c := range map[string]struct {
		given   func(tree *files.Fake, g *vcs.Fake)
		command func(x sio.IO) cli.Answer
		check   func(x sio.IO, g *vcs.Fake) error
		done    string // the refusal of a second run after a whole first one
	}{
		"a change request": {
			given: func(tree *files.Fake, _ *vcs.Fake) { _ = tree.Seed("docs/changes/CR-4.md", []byte("theirs\n")) },
			command: func(x sio.IO) cli.Answer {
				return Run(x, []string{"add", "an idea", "--enters", "kickoff"}, items)
			},
			check: func(x sio.IO, _ *vcs.Fake) error {
				return errors.Join(holds(x, "docs/changes/CR-4.md", "theirs"), holds(x, "docs/changes/CR-5.md", "an idea"))
			}},
		"a change request that is dropped": {
			given: func(tree *files.Fake, _ *vcs.Fake) {
				_ = tree.Seed("docs/changes/CR-4.md", wstate.Request{ID: "CR-4", Enters: "kickoff", State: "open", Idea: "an idea"}.Text())
			},
			command: func(x sio.IO) cli.Answer {
				return Run(x, []string{"drop", "CR-4", "--reason", "too late"}, items)
			},
			check: func(x sio.IO, _ *vcs.Fake) error {
				return errors.Join(holds(x, "docs/changes/CR-4.md", "too late"), holds(x, "docs/changes/CR-4.md", "an idea"))
			},
			done: "closed already"},
	} {
		t.Run(name, func(t *testing.T) {
			faults.Command(t, func(t *testing.T) (sio.IO, func(cli.Answer) error) {
				x, tree, g := project(t, "work")
				c.given(tree, g)
				return x, func(a cli.Answer) error {
					if a.Kind != cli.Done && (c.done == "" || !strings.Contains(a.Note.Cause, c.done)) {
						return errors.New("the next try did not go through")
					}
					return c.check(x, g)
				}
			}, c.command)
		})
	}
}
