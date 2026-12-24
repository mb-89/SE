package module

import (
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// Responder answers requests on Port by their names. After the first name that Port refuses it takes no more.
type Responder struct {
	Port  sio.HubPort
	stops []func()
	err   error
}

// Answer answers the request name with fn. What is no request is refused.
func (o *Responder) Answer(name string, fn func(*msg.Request) ([]msg.Message, error)) {
	if o.err != nil {
		return
	}
	answer := func(ask msg.Message) ([]msg.Message, error) {
		r, ok := ask.(*msg.Request)
		if !ok {
			return nil, msg.Refuse(errid.MsgType, name+" got a "+msg.NameOf(ask), "a request message", "send a request")
		}
		return fn(r)
	}
	stop, err := o.Port.Answer(name, answer) // the check that each name is given reads the names from the callers
	if o.err = err; err == nil {
		o.stops = append(o.stops, stop)
	}
}

// Done gives the stop of all that it answers. When a name was refused, it stops at once and gives why.
func (o *Responder) Done() (func(), error) {
	stop := func() {
		for _, s := range o.stops {
			s()
		}
	}
	if o.err != nil {
		stop()
		return nil, o.err
	}
	return stop, nil
}
