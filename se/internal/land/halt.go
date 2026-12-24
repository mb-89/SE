package land

import (
	"errors"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
)

// halted carries the answer of the step that ends a push, a release or a look at one, from that step up to answered. So no
// step between the two can overlook it, and none after it runs.
type halted struct{ cli.Answer }

// ender ends a command. answered makes the only one and hands it on, so a function that has none cannot halt where nobody takes the answer.
type ender struct{}

// halt ends the command with the answer a.
func (end ender) halt(a cli.Answer) { panic(halted{a}) }

// answered runs do and gives its answer, or the one that a step halted with. Every other panic goes on: it is a fault of SE.
func answered(do func(end ender) cli.Answer) (a cli.Answer) {
	defer func() {
		if r := recover(); r != nil {
			h, ok := r.(halted)
			if !ok {
				panic(r)
			}
			a = h.Answer
		}
	}()
	return do(ender{})
}

// when halts with the answer a where yes holds.
func (end ender) when(yes bool, a cli.Answer) {
	if yes {
		end.halt(a)
	}
}

// must halts at an error with the answer that as makes, cli.Refuse or cli.Fail: "<what> (<the error in one line>)". With no
// what the error says it alone.
func (end ender) must(err error, as func(id errid.ID, cause, remedy string) cli.Answer, id errid.ID, what, remedy string) {
	if err == nil {
		return
	}
	cause := gitwords.Line(err)
	if what != "" {
		cause = what + " (" + cause + ")"
	}
	end.halt(as(id, cause, remedy))
}

// git halts where Git could not do what. again is the command to run then.
func (end ender) git(err error, what, again string) {
	end.must(err, cli.Fail, errid.VcGit, "cannot "+what, again+" again")
}

// wrote halts where SE could not write the file p.
func (end ender) wrote(err error, p, again string) {
	end.must(err, cli.Fail, errid.StateWrite, "cannot write "+p, again+" again")
}

// silent halts where the branch of the remote, or of this repository, could not be read.
func (end ender) silent(err error, branch, of, again string) {
	end.must(err, cli.Refuse, errid.LandRemoteSilent, "cannot read "+branch+" of "+of, "make it answer, then "+again)
}

// found gives err, and nil where it only says that the thing is not there.
func found(err error) error {
	if errors.Is(err, sio.ErrNotFound) {
		return nil
	}
	return err
}
