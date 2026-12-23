package state

import (
	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
)

// Unreadable answers a stored file that cannot be read: a newer major or content SE cannot read is a refusal (C41
// use 2, C43 use 2), anything else SE's failure with the remedy.
func Unreadable(err error, remedy string) cli.Answer {
	if id, cause, r, ok := api.AsRefusal(err); ok {
		return cli.Refuse(id, cause, r)
	}
	return cli.Fail(errid.StateRead, err.Error(), remedy)
}
