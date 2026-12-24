package session

import (
	"errors"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings/settingsfile"
)

// askDocs sends a request to the documents' part, the one writer of documents, and gives the lines of its answers.
func askDocs(x sio.IO, name string, args map[string]any) ([]string, error) {
	if x.Hub == nil {
		return nil, errors.New("SE's hub does not run")
	}
	p, err := x.Hub.Port(settingsfile.ModuleName)
	if err != nil {
		return nil, err
	}
	by := "person"
	if x.Harness != nil {
		by = x.Harness.Caller(x.Env).Said()
	}
	ms, err := p.Call(name, &msg.Request{Kind: name, Actor: by, Args: args})
	if err != nil {
		return nil, err
	}
	var out []string
	for _, m := range ms {
		a, ok := m.(*msg.Answer)
		if !ok {
			return nil, errors.New("the documents' part gave no answer")
		}
		out = append(out, a.Lines...)
	}
	return out, nil
}
