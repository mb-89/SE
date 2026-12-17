package state

import (
	"errors"
	"strings"

	sio "se/internal/io"
	"se/internal/learn"
)

// inputsTrailer is the trailer of a checkpoint that holds the hash of its step's inputs (C02 use 4, C42 use 5).
const inputsTrailer = "SE-Inputs"

// Inputs gives the inputs of step s, the owned paths of its input steps, and the hash of their names and contents
// (C42): the sha256 of one line per file, "<path> sha256=<hex>" (a folder: each file below it) or "<path> missing".
// the step's commit (CommitStep) records it as SE-Inputs; the step target compares it (E4).
func Inputs(f sio.Files, model []Step, s Step) (paths []string, hash string, err error) {
	for _, in := range s.Inputs {
		for _, m := range model {
			if m.ID == in {
				paths = append(paths, m.Owns...)
			}
		}
	}
	var lines []string
	for _, p := range paths {
		got, err := walk(f, strings.TrimSuffix(p, "/"))
		if err != nil {
			return nil, "", err
		}
		lines = append(lines, got...)
	}
	return paths, learn.SHA256([]byte(strings.Join(lines, "\n"))), nil
}

// walk gives the lines of the files at p (a folder: each file below it).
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
