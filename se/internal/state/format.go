package state

import (
	"errors"

	"se/internal/api"
	"se/internal/cli"
)

// Newer is a stored file in a newer major format than this SE reads (C41).
type Newer = api.Newer

// CheckFormat checks the format a reader met against the one it reads (api.CheckFormat).
func CheckFormat(got, want string) error { return api.CheckFormat(got, want) }

// unreadable answers a stored file that cannot be read: a newer major is a refusal (C41 use 2), anything else SE's
// failure with the remedy.
func unreadable(err error, remedy string) cli.Answer {
	var nw Newer
	if errors.As(err, &nw) {
		return cli.Refuse(nw.Refusal())
	}
	return cli.Fail(err.Error(), remedy)
}
