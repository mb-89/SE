// Package session is what a session does with the steps of the process: it starts, reads the state, ends a step, hands over, and
// makes a new project. The parts of E2 that others only read stand in se/internal/state.
package session

import (
	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	"se/internal/state"
)

// owner is the module that the files of a session belong to: the one of the change requests.
const owner = "work"

// unreadable answers a stored file that cannot be read: a newer major or content SE cannot read is a refusal (C41
// use 2, C43 use 2), anything else SE's failure with the remedy.
func unreadable(err error, remedy string) cli.Answer {
	if id, cause, r, ok := api.AsRefusal(err); ok {
		return cli.Refuse(id, cause, r)
	}
	return cli.Fail(errid.StateRead, err.Error(), remedy)
}

// ids gives the ids of the steps.
func ids(model []state.Step) []string {
	out := make([]string, len(model))
	for i, s := range model {
		out[i] = s.ID
	}
	return out
}
