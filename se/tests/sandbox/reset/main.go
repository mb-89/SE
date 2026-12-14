// Command reset resets the sandbox repository to its seed (SB1): run `go run ./tests/sandbox/reset -url <url>` in
// SE's se/ folder, with -dir the clone of the sandbox (default: the current folder), or the URL in SE_SANDBOX_URL.
// It refuses a clone whose origin is another repository.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"se/tests/sandbox"
)

func main() { os.Exit(run(os.Args[1:], os.Getenv("SE_SANDBOX_URL"), os.Stdout, os.Stderr)) }

func run(args []string, env string, out, errs io.Writer) int {
	fs := flag.NewFlagSet("reset", flag.ContinueOnError)
	fs.SetOutput(errs)
	url := fs.String("url", env, "the sandbox repository (default: SE_SANDBOX_URL)")
	dir := fs.String("dir", ".", "the clone of the sandbox")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	// No hub runs here (S9): the line goes to the output, not to log/append.
	r, err := sandbox.Reset(sandbox.Real(*dir, *url))
	if err != nil {
		fmt.Fprintln(errs, "reset:", err)
		return 1
	}
	fmt.Fprintln(out, r.Line)
	return 0
}
