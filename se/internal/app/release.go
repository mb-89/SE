package app

import (
	"errors"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/release"
)

// releaseRun is `se release-run` (CK5.1 R2): the release merge that release/start starts in the background with
// Programs.Detach. It writes its result into release/status on the machine's hub.
func releaseRun(x sio.IO, args []string, _ cli.Term) cli.Answer {
	if len(args) > 0 {
		return cli.Refuse(errid.CliUsage, "se release-run takes no arguments", "se release starts it")
	}
	if x.Hub == nil || x.VCS == nil {
		return cli.Refuse(errid.AppReleasePlace, "no hub or no repository in this run", "run se release in the project")
	}
	p, err := x.Hub.Port(release.Instance)
	if err != nil {
		return cli.Fail(errid.LandReleaseFailed, err.Error(), "run se release again")
	}
	if err := release.Run(p, x.VCS); err != nil {
		var r *msg.Refusal
		if errors.As(err, &r) {
			return cli.Refuse(r.ID, r.Cause, r.Remedy)
		}
		return cli.Fail(errid.LandReleaseFailed, err.Error(), "run se release again")
	}
	main, _, _ := x.VCS.DefaultBranch()
	return cli.Result(strings.Join([]string{"merged", main, "into", release.Branch(p)}, " "))
}
