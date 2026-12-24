package land

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/learn/privacy"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/state"
	"se/internal/vc/trail"
)

// kept halts a push of ref to the remote in which the private check finds something (WQ4.4, F54.d).
// more are the texts that go out beside the commits. What cannot be read is not sent. again is the command to run then.
func kept(end ender, x sio.IO, remote, ref, again string, more ...private.Text) {
	unproven(end, x, remote, ref, again)
	list, err := privacy.PrivateList(x)
	if err == nil {
		err = private.Outgoing(x.VCS, list, remote, ref, 0, more...)
	}
	end.clean(err, again)
}

// unproven halts the push of an agent that sends a commit with a yes which no prompt of SE took from the person here. What the remote
// has in any branch came from there, so the yes of another machine, and of GitHub, passes. The person sends what they want.
func unproven(end ender, x sio.IO, remote, ref, again string) {
	if state.ByPerson(x) {
		return
	}
	from := ref
	if dev, _, err := x.VCS.DefaultBranch(); err == nil {
		if _, err := x.VCS.Tip(remote + "/" + dev); err == nil {
			from = remote + "/" + dev + ".." + ref
		}
	}
	cs, _, err := x.VCS.Trailed(from, trail.TrailerBlessed)
	if err == nil && len(cs) > 0 {
		cs, err = state.Unproven(x, cs)
	}
	var sent []sio.Sent
	if err == nil && len(cs) > 0 { // the usual push has none, and reads no more
		_, sent, err = x.VCS.Outgoing(remote, ref, 0, nil)
	}
	end.git(err, "read who blessed what goes out", again)
	for _, c := range cs {
		if slices.ContainsFunc(sent, func(s sio.Sent) bool { return s.ID == c.ID }) {
			end.halt(cli.Refuse(errid.LandPushBlocked, fmt.Sprintf("commit %.7s says that %s blessed %s, and no prompt of SE took that yes here", c.ID,
				cmp.Or(c.Trailers.Get(trail.TrailerBlessed), "somebody"), cmp.Or(c.Trailers.Get(trail.TrailerStep), "it")),
				"is the yes theirs, the person types "+again+" in a terminal of their own; else take the commit out, and ask them"+state.Caller(x).Below()))
		}
	}
}

// clean halts at an error of the private check.
func (end ender) clean(err error, again string) {
	if r := (*msg.Refusal)(nil); errors.As(err, &r) {
		end.halt(cli.Refuse(r.ID, r.Cause, r.Remedy+"; then "+again))
	}
	end.git(err, "read what goes out", again)
}
