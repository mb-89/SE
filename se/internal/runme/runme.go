// Package runme is the program behind the RUNME script (E1, C21): `RUNME setup` is E1's own program; every other
// RUNME command routes to `se` (`RUNME state` runs `se state`).
package runme

import (
	"io"
	"slices"
	"strings"

	"se/internal/app"
	"se/internal/cli"
	"se/internal/install"
	sio "se/internal/io"
)

// Run runs one RUNME command and answers its exit code. ts are the tests, for a command of se.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, x sio.IO, ts app.Tests) int {
	// The first line of a person who has nothing yet (story 1). A question for its help installs nothing (F8.g).
	if len(args) > 0 && args[0] == "showcase" && !slices.ContainsFunc(args[1:], cli.HelpWord) {
		a := install.Ready(x, cli.Term{In: stdin, Out: stdout}, stderr, app.Editable())
		if code := a.Write("RUNME setup install", stdout, stderr); code != 0 {
			return code
		}
	}
	if len(args) == 0 || args[0] != "setup" {
		return app.Run(args, stdin, stdout, stderr, x, ts)
	}
	a := install.Setup(x, args[1:], cli.Term{In: stdin, Out: stdout}, stderr, app.Editable())
	return a.Write("RUNME "+strings.Join(args, " "), stdout, stderr)
}
