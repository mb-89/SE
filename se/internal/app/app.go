// Package app is SE's main function. `se` main (cmd/se) builds the real I/O modules and calls Run; a test hands in
// the fakes and calls Run in memory, so it meets the code at the command line without a spawned binary (E10).
//
// Chapter 7: a stand-in. Every command answers "not implemented" with exit code 3, so every test is red for the
// right reason before the build (7.4). Chapter 8 replaces it, element by element.
package app

import (
	"fmt"
	"io"
	"strings"

	sio "se/internal/io"
)

// Run runs one `se` command and answers its exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, x sio.IO) int {
	fmt.Fprintln(stderr, "se: not implemented:", strings.Join(args, " "))
	return 3
}
