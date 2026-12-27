package process

import (
	"errors"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
)

// Word asks SE's server for the words with which the person ends the step: seen names the text and the inputs that they saw, and
// named the message that the agent means, "" for none (step/word).
func Word(x sio.IO, step, label, seen, named string) (*msg.Answer, error) {
	if x.Hub == nil {
		return nil, errors.New("SE's server does not run, so nobody heard the person")
	}
	p, err := x.Hub.Port(ModuleName)
	if err != nil {
		return nil, err
	}
	args := map[string]any{"step": step, "label": label, "seen": seen}
	if named != "" {
		args["words"] = named
	}
	got, err := p.Call(settings.WordName, &msg.Request{Kind: settings.WordName, Args: args, Actor: "agent", Session: x.Harness.Caller(x.Env).Chat})
	if err != nil {
		return nil, err
	}
	if len(got) == 1 {
		if a, ok := got[0].(*msg.Answer); ok {
			return a, nil
		}
	}
	return nil, errors.New("SE's server gave no answer")
}
