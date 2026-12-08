// Package state is E2 Session and state.
package state

import (
	"se/internal/cli"
	sio "se/internal/io"
)

// Mode is the project mode (C13): "SE" when the marker file se.toml is in the repository root, else "foreign".
func Mode(f sio.Files) string {
	if _, err := f.Read("se.toml"); err != nil {
		return "foreign"
	}
	return "SE"
}

// State is `se state` (C03). Built so far: SE's own failures (E6's open critical findings, such as "op-log not
// written since <time>", C06 error 1) as warnings. Not built yet: the done, open and next steps (C03, C25).
func State(failures []cli.Note) cli.Answer {
	a := cli.Stub
	for _, n := range failures {
		a = a.Warn(n.Cause, n.Remedy)
	}
	return a
}
