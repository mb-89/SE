package app

import (
	"se/internal/help"
	sio "se/internal/io"
)

// serveHelp starts the answer to help/ask (EX1.1) on the hub of x: se help, /se:help and the agent's se_help ask it.
// Help keeps no state, so the process of the call answers. It gives the stop. With no hub, it answers none.
func serveHelp(x sio.IO) (stop func(), err error) {
	if x.Hub == nil {
		return func() {}, nil
	}
	p, err := x.Hub.Port(help.ModuleName)
	if err != nil {
		return nil, err
	}
	return help.Serve(p)
}
