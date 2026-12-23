package toolfile

import (
	"io"

	"se/internal/errid"
	sio "se/internal/io"
)

// Shell runs tool files for se tool: the tool itself, in the folder and the terminal of the caller.
type Shell struct {
	Loaded
	Programs sio.Programs
	// Agent says whether an agent makes the call; nil: a person does.
	Agent func() bool
	// Else runs a tool that is no tool file; nil: there is none.
	Else func(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error)
}

// Run runs the tool name with the words args, and gives its exit code.
func (s Shell) Run(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	t, why := s.Get(name)
	switch {
	case t == nil && why != nil && (s.Else == nil || why.ID != errid.ToolfileName):
		return 0, why
	case t == nil && s.Else == nil:
		return 0, sio.ErrNotImplemented
	case t == nil:
		return s.Else(name, args, stdin, stdout, stderr)
	}
	if len(args) > 0 && s.Agent != nil && s.Agent() {
		if c, ok := t.Command(args[0]); ok && !c.ForAgent() {
			return 0, t.NotForAgents(c)
		}
	}
	code, err := s.Programs.Script(t.Source, args, stdin, stdout, stderr)
	return code, noNode(t.Name, err)
}
