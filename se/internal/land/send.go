package land

import (
	"errors"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/io/doorset"
	"se/internal/io/vcs/gitwords"
	"se/internal/learn"
	"se/internal/msg"
	"se/internal/private"
)

// kept gives the refusal of a push of ref to the remote in which the private check finds something, or nil (WQ4.4, F54.d).
// more are the texts that go out beside the commits. What cannot be read is not sent. again is the command to run then.
func kept(x doorset.IO, remote, ref, again string, more ...private.Text) *cli.Answer {
	list, err := learn.PrivateList(x)
	if err == nil {
		err = private.Outgoing(x.VCS, list, remote, ref, 0, more...)
	}
	return refused(err, again)
}

// refused gives the answer to an error of the private check; nil for none.
func refused(err error, again string) *cli.Answer {
	if err == nil {
		return nil
	}
	a := cli.Fail(errid.VcGit, "cannot read what goes out ("+gitwords.Line(err)+")", again+" again")
	if r := (*msg.Refusal)(nil); errors.As(err, &r) {
		a = cli.Refuse(r.ID, r.Cause, r.Remedy+"; then "+again)
	}
	return &a
}
