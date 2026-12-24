package app

import (
	"errors"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/state/session"
)

// newName is the request that se new and the agent's tool se_new send (F4).
const newName = "project/new"

// newProject makes a new SE project or the repository of a module (PS6.1), or, with no name, the files that an SE project lacks in this repository. The status
// bar then shows its counts, not ?.
func newProject(x sio.IO, args map[string]any, t cli.Term) cli.Answer {
	var words []string
	if name, _ := args["name"].(string); name != "" {
		words = []string{name}
	}
	var starters []session.Starter
	if args["kind"] == "module" {
		s, err := process.Module(strings.Join(words, ""))
		var r *msg.Refusal
		if errors.As(err, &r) {
			return cli.Refuse(r.ID, r.Cause+": it takes "+r.Expectation, r.Remedy)
		}
		starters = append(starters, s)
	}
	yes, _ := args["yes"].(bool)
	a := session.New(x, t, yes, words, starters...)
	if len(starters) > 0 { // the writer knows projects only: the answer names what was made
		a.Result = strings.Replace(a.Result, "new SE project ", "new module repository ", 1)
	}
	if a.Kind == cli.Done {
		_ = checks.First(WithCalls(x), false)
		derived(x)
	}
	return a
}

// serveNew answers project/new in the daemon for /se:new, which the person types in a session: no process of theirs runs
// then. A shell and the agent's tool make the project themselves (here).
func serveNew(p sio.HubPort, x sio.IO) (stop func(), err error) {
	if x.Files == nil || x.VCS == nil {
		return func() {}, nil
	}
	return p.Answer(newName, func(ask msg.Message) ([]msg.Message, error) {
		var args map[string]any
		if r, ok := ask.(*msg.Request); ok {
			args = r.Args
		}
		a := newProject(x, args, cli.Term{}) // nobody is at a terminal
		if a.Kind != cli.Done {
			return nil, msg.Refuse(a.Note.ID, a.Note.Cause, "a name for a new folder, or a Git repository",
				a.Note.Remedy)
		}
		return []msg.Message{&msg.Answer{Type: "answer", V: msg.Version("answer"), Text: a.Result}}, nil
	})
}
