package app

import (
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/state"
)

// newName is the request that se new and the agent's tool se_new send (F4).
const newName = "project/new"

// serveNew answers project/new on the hub of x: a new SE project in a folder of its own, or, with no name, the files
// that an SE project lacks in this repository. It gives the requests it answers and the stop. With no hub, it answers
// none.
func serveNew(x sio.IO) (answered []string, stop func(), err error) {
	if x.Hub == nil || x.Files == nil || x.VCS == nil {
		return nil, func() {}, nil
	}
	p, err := x.Hub.Port(process.ModuleName)
	if err != nil {
		return nil, nil, err
	}
	s, err := p.Answer(newName, func(ask msg.Message) ([]msg.Message, error) {
		var args []string
		if r, ok := ask.(*msg.Request); ok {
			if name, _ := r.Args["name"].(string); name != "" {
				args = []string{name}
			}
		}
		a := state.New(x, args)
		if a.Kind != cli.Done {
			return nil, &msg.Refusal{Cause: a.Note.Cause, Expectation: "a name for a new folder, or a Git repository",
				Remedy: a.Note.Remedy}
		}
		return []msg.Message{&msg.Answer{Type: "answer", V: msg.Version("answer"), Text: a.Result}}, nil
	})
	if err != nil {
		return nil, nil, err
	}
	return []string{newName}, s, nil
}
