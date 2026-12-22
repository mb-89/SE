package app

import (
	"se/internal/cli"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/state"
)

// renew is `se renew`, which the start of a cloud session runs in the background.
func renew(x sio.IO, args []string, _ cli.Term) cli.Answer {
	if len(args) > 0 {
		return cli.Refuse("se renew takes no arguments", "se renew")
	}
	return install.Renew(x)
}

// startRenewal starts the renewal of SE for a session that begins, and holds nothing up. A session that goes on after a
// clear or a compaction asks nothing.
func startRenewal(x sio.IO, ev sio.Event) error {
	if src := state.Source(ev); src != "startup" && src != "resume" || !install.Renews(x) {
		return nil
	}
	return x.Programs.Detach([]string{install.RenewCommand})
}
