// Package runme is the program behind the RUNME script (E1, C21): `RUNME setup` is E1's own program; every other
// RUNME command routes to `se` (`RUNME state` runs `se state`).
//
// serves: C21
package runme

import (
	"io"
	"strings"

	"se/installer/install"
	"se/internal/app"
	"se/internal/cli"
	sio "se/internal/io"
)

// Run runs one RUNME command and answers its exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, x sio.IO) int {
	if len(args) == 0 || args[0] != "setup" {
		return app.Run(args, stdin, stdout, stderr, x)
	}
	a := install.Setup(x, args[1:], cli.Term{In: stdin, Out: stdout}, stderr)
	return a.Write("RUNME "+strings.Join(args, " "), stdout, stderr)
}
