package app

import (
	"se/internal/help"
	sio "se/internal/io"
)

// serveHelp starts the answer to help/ask (EX1.1) on the hub of x: se help, /se:help and the agent's se_help ask it.
// Help keeps no state, so the process of the call answers. It gives the requests it answers and the stop. With no hub,
// it answers none.
func serveHelp(x sio.IO) (answered []string, stop func(), err error) {
	if x.Hub == nil {
		return nil, func() {}, nil
	}
	p, err := x.Hub.Port(help.ModuleName)
	if err != nil {
		return nil, nil, err
	}
	s, err := help.Serve(p)
	if err != nil {
		return nil, nil, err
	}
	return []string{help.Name}, s, nil
}
