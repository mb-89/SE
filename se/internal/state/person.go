package state

import (
	"errors"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/process"
	"se/internal/vc"
)

// This file says who acts, and which yes the person gave here. All programs of a machine run as one user, so neither is a proof:
// they stop a slip and a short cut. Only a yes on GitHub is one, for GitHub asks who signs in.

// Caller gives who made the call, by its own variables and those of each program above it: an agent that takes the marks of its session out
// of a command still stands below its own shell. A session that runs beside, in the same editor, is above nothing.
func Caller(x sio.IO) sio.Caller {
	c := x.Harness.Caller(x.Env)
	if c.By == "person" && !c.Within && x.Programs != nil {
		c.Within = slices.ContainsFunc(x.Programs.Above(), func(env map[string]string) bool {
			a := x.Harness.Caller(env)
			return a.By != "person" || a.Within
		})
	}
	return c
}

// ByPerson says whether the person started the command, outside every session.
func ByPerson(x sio.IO) bool { c := Caller(x); return c.By == "person" && !c.Within }

// yesPath is the list of what the person blessed in a terminal of this project, one line each. It is of this machine alone.
const yesPath = ".se/blessed.local"

// yesOf gives the line of a yes: who and when, and the step with the marks of what they blessed. The ID of the commit is not in it, for a
// rebase changes that, and the yes holds for the same content.
func yesOf(ts sio.Trailers) string {
	return strings.Join([]string{ts.Get(vc.TrailerBlessed), ts.Get(vc.TrailerStep), ts.Get(vc.TrailerInputs), ts.Get(vc.TrailerOutput)}, " | ")
}

// KeepYes adds the yes with the trailers ts to the list, before its commit is made.
func KeepYes(x sio.IO, ts sio.Trailers) error {
	b, err := x.Files.Read(yesPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return err
	}
	return x.Files.Write(yesPath, append(b, yesOf(ts)+"\n"...), process.ModuleName)
}

// Unproven gives the commits of cs with a yes that no prompt of SE took here.
func Unproven(x sio.IO, cs []sio.Commit) ([]sio.Commit, error) {
	b, err := x.Files.Read(yesPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	given := strings.Split(string(b), "\n")
	return slices.DeleteFunc(slices.Clone(cs), func(c sio.Commit) bool { return slices.Contains(given, yesOf(c.Trailers)) }), nil
}
