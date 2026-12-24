package state

import (
	"slices"

	sio "se/internal/io"
)

// This file says who acts. All programs of a machine run as one user, so it is no proof: it stops a slip and a short cut.

// Caller gives who made the call, by its own variables and those of each program above it: an agent that takes the marks of its session out
// of a command still stands below its own shell. A session that runs beside, in the same editor, is above nothing.
func Caller(x sio.IO) sio.Caller {
	c := x.Harness.Caller(x.Env)
	if c.By == "person" && !c.Within && x.Programs != nil {
		c.Within = slices.ContainsFunc(x.Programs.Above(), func(env map[string]string) bool {
			a := x.Harness.Caller(env)
			return a.By != "person" || a.Within
		})
	}
	return c
}

// ByPerson says whether the person started the command, outside every session.
func ByPerson(x sio.IO) bool { c := Caller(x); return c.By == "person" && !c.Within }
