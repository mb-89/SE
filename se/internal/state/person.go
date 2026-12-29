package state

import (
	"se/internal/cli"
	sio "se/internal/io"
)

// This file says who acts. All programs of a machine run as one user, so it is no proof: it stops a slip and a short cut. A yes on
// GitHub is stronger, but an agent that uses the sign-in of the person writes there as the person.

// Caller gives who made the call (sio.IO.Caller).
func Caller(x sio.IO) sio.Caller { return x.Caller() }

// ByPerson says whether the person started the command, outside every session.
func ByPerson(x sio.IO) bool { return x.Caller().Said() == "person" }

// OwnTerminal says whether a person typed the command in a terminal of their own.
func OwnTerminal(x sio.IO, t cli.Term) bool {
	return t.In != nil && x.Programs != nil && x.Programs.Terminal(t.In) && ByPerson(x)
}
