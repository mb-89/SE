// Package runme is the stand-in of `RUNME setup` (E1, C21): SE's life cycle outside `se`. Before the build every
// RUNME command answers "not implemented", exit 3 (C43 use 7).
package runme

import (
	"io"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
)

// Run runs one RUNME command and answers its exit code.
func Run(args []string, _ io.Reader, stdout, stderr io.Writer, _ sio.IO) int {
	return cli.Stub().Write("RUNME "+strings.Join(args, " "), stdout, stderr)
}
