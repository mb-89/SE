package state

import (
	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
)

// Newer is a stored file in a newer major format than this SE reads (C41).
type Newer = api.Newer

// CheckFormat checks the format a reader met against the one it reads (api.CheckFormat).
func CheckFormat(got, want string) error { return api.CheckFormat(got, want) }

// unreadable answers a stored file that cannot be read: a newer major or content SE cannot read is a refusal (C41
// use 2, C43 use 2), anything else SE's failure with the remedy.
func unreadable(err error, remedy string) cli.Answer {
	if id, cause, r, ok := api.AsRefusal(err); ok {
		return cli.Refuse(id, cause, r)
	}
	return cli.Fail(errid.StateRead, err.Error(), remedy)
}
