package state

import (
	"fmt"

	"se/internal/cli"
	sio "se/internal/io"
)

// This file says who acts. All programs of a machine run as one user, so it is no proof: it stops a slip and a short cut. A yes on
// GitHub is stronger, but an agent that uses the sign-in of the person writes there as the person.

// sessionProgram is the name of Claude Code as the system lists it. A shell that replaced itself (exec) takes its marks along, and Claude
// Code itself has none.
const sessionProgram = "claude"

// Caller gives who made the call, by its own variables and by the programs above it: an agent that takes the marks of its session out
// of a command still stands below its own shell. A session that runs beside, in the same editor, is above nothing.
func Caller(x sio.IO) sio.Caller {
	c := x.Harness.Caller(x.Env)
	if c.By != "person" || x.Programs == nil {
		return c
	}
	for _, p := range x.Programs.Above() {
		if a := x.Harness.Caller(p.Env); p.Name == sessionProgram || a.By != "person" || a.Within { // the last one is where it began
			c.Within, c.Above = true, fmt.Sprintf("%s (PID %d)", p.Name, p.PID)
		}
	}
	return c
}

// ByPerson says whether the person started the command, outside every session.
func ByPerson(x sio.IO) bool { c := Caller(x); return c.By == "person" && !c.Within }

// OwnTerminal says whether a person typed the command in a terminal of their own.
func OwnTerminal(x sio.IO, t cli.Term) bool {
	return t.In != nil && x.Programs != nil && x.Programs.Terminal(t.In) && ByPerson(x)
}
