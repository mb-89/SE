package app

import (
	"errors"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/state"
)

// inputsDetail names the hash of a step target's inputs in the op-log line of its run (C06).
const inputsDetail = "inputs="

// target is `se <step>`, the step target generated from the process model (C42; E4 keeps no copy of the step
// graph). Its inputs are the owned paths of its input steps. It runs only when the hash of their names and contents
// changed since its last run that worked; else it answers "up to date". The hash rides in the op-log line of the
// run (C06): a step has no checkpoint before its first run, so no trailer can hold it. Running the step lets the
// integrator do it (C2): the answer names the step's outputs and its checkpoint.
func target(x sio.IO, s state.Step, model []state.Step, args []string) cli.Answer {
	if len(args) > 0 {
		return cli.Refuse("se "+s.ID+" takes no arguments", "se "+s.ID)
	}
	var paths []string
	for _, in := range s.Inputs {
		for _, m := range model {
			if m.ID == in {
				paths = append(paths, m.Owns...)
			}
		}
	}
	var lines []string
	for _, p := range paths {
		got, err := walk(x.Files, strings.TrimSuffix(p, "/"))
		if err != nil {
			return cli.Fail("cannot read the input "+p+" of step "+s.ID+" ("+err.Error()+")", "check "+p+", then se "+s.ID)
		}
		lines = append(lines, got...)
	}
	hash := learn.SHA256([]byte(strings.Join(lines, "\n")))
	last, err := learn.Last(x, "se "+s.ID, inputsDetail)
	if err != nil {
		return cli.Fail("cannot read the op log ("+err.Error()+")", "repair .se/op.log, then se "+s.ID)
	}
	if last == hash {
		return cli.Result(s.ID + " " + s.Name + ": up to date (inputs unchanged since its last run)")
	}
	from := "no inputs"
	if len(paths) > 0 {
		from = "inputs " + strings.Join(paths, ", ")
	}
	return cli.Result(s.ID + " " + s.Name + ": run (" + from + "): write " + strings.Join(s.Owns, ", ") +
		", then se checkpoint --step " + s.ID).Log(inputsDetail + hash)
}

// walk gives one line per file at p, "<path> sha256=<hex>" (a folder: each file below it), or "<path> missing".
func walk(f sio.Files, p string) ([]string, error) {
	b, err := f.Read(p)
	if err == nil {
		return []string{learn.Hash(p, b)}, nil
	}
	names, lerr := f.List(p)
	switch {
	case errors.Is(lerr, sio.ErrNotFound) && errors.Is(err, sio.ErrNotFound):
		return []string{p + " missing"}, nil
	case lerr != nil:
		return nil, err
	}
	var out []string
	for _, n := range names {
		got, err := walk(f, p+"/"+n)
		if err != nil {
			return nil, err
		}
		out = append(out, got...)
	}
	return out, nil
}
