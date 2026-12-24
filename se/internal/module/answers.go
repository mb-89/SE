package module

import (
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// Answers makes p the responder of each request in fns, by its name, and gives the stop. What is no request is refused.
func Answers(p sio.HubPort, fns map[string]func(*msg.Request) ([]msg.Message, error)) (func(), error) {
	var stops []func()
	stop := func() {
		for _, s := range stops {
			s()
		}
	}
	for name, fn := range fns {
		answer := func(ask msg.Message) ([]msg.Message, error) {
			r, ok := ask.(*msg.Request)
			if !ok {
				return nil, msg.Refuse(errid.MsgType, name+" got a "+msg.NameOf(ask), "a request message", "send a request")
			}
			return fn(r)
		}
		s, err := p.Answer(name, answer) // the name alone: the check that each name is given reads it from the callers
		if err != nil {
			stop()
			return nil, err
		}
		stops = append(stops, s)
	}
	return stop, nil
}
