package state

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/vc/trail"
)

// This file says who acts, and which yes the person gave here. All programs of a machine run as one user, so neither is a proof:
// they stop a slip and a short cut. A yes on GitHub is
// stronger, but an agent that uses the sign-in of the person writes there as the person.

// sessionProgram is the name of Claude Code as the system lists it. A shell that replaced itself (exec) takes its marks along, and Claude
// Code itself has none.
const sessionProgram = "claude"

// Caller gives who made the call, by its own variables and by the programs above it: an agent that takes the marks of its session out
// of a command still stands below its own shell. A session that runs beside, in the same editor, is above nothing.
func Caller(x sio.IO) sio.Caller {
	c := x.Harness.Caller(x.Env)
	if c.By != "person" || x.Programs == nil {
		return c
	}
	for _, p := range x.Programs.Above() {
		if a := x.Harness.Caller(p.Env); p.Name == sessionProgram || a.By != "person" || a.Within { // the last one is where it began
			c.Within, c.Above = true, fmt.Sprintf("%s (PID %d)", p.Name, p.PID)
		}
	}
	return c
}

// ByPerson says whether the person started the command, outside every session.
func ByPerson(x sio.IO) bool { c := Caller(x); return c.By == "person" && !c.Within }

// OwnTerminal says whether a person typed the command in a terminal of their own.
func OwnTerminal(x sio.IO, t cli.Term) bool {
	return t.In != nil && x.Programs != nil && x.Programs.Terminal(t.In) && ByPerson(x)
}

// yesKey is the setting of Git, in this clone alone, that says who blessed what in a terminal here, and when. All working trees of the clone
// share it. The ID of the commit is not in it, for a rebase changes that, and the yes holds for the same content.
func yesKey(ts sio.Trailers) string {
	said := []string{ts.Get(trail.TrailerBlessed), ts.Get(trail.TrailerStep), ts.Get(trail.TrailerInputs), ts.Get(trail.TrailerOutput)}
	return fmt.Sprintf("%s%x.by", trail.YesSection, sha256.Sum256([]byte(strings.Join(said, "\x00"))))
}

// KeepYes keeps the yes with the trailers ts, before its commit is made.
func KeepYes(x sio.IO, ts sio.Trailers) error {
	return x.VCS.SetConfig(yesKey(ts), ts.Get(trail.TrailerBlessed)+" "+ts.Get(trail.TrailerStep))
}

// Unproven gives each yes of the commits cs that no prompt of SE took here, as a commit of its own (trail.Marks): one message can hold many.
func Unproven(x sio.IO, cs []sio.Commit) (out []sio.Commit, err error) {
	for _, c := range trail.Marks(cs) {
		if c.Trailers.Get(trail.TrailerBlessed) == "" {
			continue
		}
		if by, err := x.VCS.Setting(yesKey(c.Trailers)); err != nil {
			return nil, err
		} else if by == "" {
			out = append(out, c)
		}
	}
	return out, nil
}
