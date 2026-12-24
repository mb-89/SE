package toolfile

import (
	"encoding/json"
	"io"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/doorset"
)

// Call is the call (doorset.Calls) that gives the command line the tool files of the project: a Shell, or nil for none. The
// command line imports no code of this module: the program se hands the call in.
const Call = "toolfile.shell"

// Of answers Call. has says whether SE has a tool of its own with the name.
func Of(has func(name string) bool) func(x doorset.IO, _ json.RawMessage) (any, error) {
	return func(x doorset.IO, _ json.RawMessage) (any, error) {
		if x.Files == nil || x.Programs == nil {
			return nil, nil
		}
		l := Load(x.Files, has)
		if len(l.Tools)+len(l.Refused) == 0 {
			return nil, nil
		}
		return Shell{Loaded: l, Programs: x.Programs, Agent: func() bool {
			if x.Harness == nil {
				return false
			}
			c := x.Harness.Caller(x.Env)
			return c.By == "agent" || c.Within
		}}, nil
	}
}

// Shell runs tool files for se tool: the tool itself, in the folder and the terminal of the caller.
type Shell struct {
	Loaded
	Programs sio.Programs
	// Agent says whether an agent makes the call; nil: a person does.
	Agent func() bool
}

// Launch runs a tool with the words args, and gives its exit code.
type Launch = func(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error)

// Or gives the launch of the tool files, with other for a tool that is none; nil: there is no other.
func (s Shell) Or(other Launch) Launch {
	return func(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
		return s.run(other, name, args, stdin, stdout, stderr)
	}
}

func (s Shell) run(other Launch, name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	t, why := s.Get(name)
	switch {
	case t == nil && why != nil && (other == nil || why.ID != errid.ToolfileName):
		return 0, why
	case t == nil && other == nil:
		return 0, sio.ErrNotImplemented
	case t == nil:
		return other(name, args, stdin, stdout, stderr)
	}
	if len(args) > 0 && s.Agent != nil && s.Agent() {
		if c, ok := t.Command(args[0]); ok && !c.ForAgent() {
			return 0, t.NotForAgents(c)
		}
	}
	code, err := s.Programs.Script(t.Source, args, stdin, stdout, stderr)
	return code, noNode(t.Name, err)
}
