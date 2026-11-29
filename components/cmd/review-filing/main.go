// Command review-filing answers one review-filing request (components/review-due filing.go): the
// request's JSON on stdin, the answer's JSON on stdout, as the `se` binary's verb `se
// review-filing` does. It needs only the standard library, so scripts/review_door.py builds it in
// a moment where the session's binary is older than the verb.
package main

import (
	"fmt"
	"os"

	reviewdue "se/components/review-due"
)

func main() {
	if err := reviewdue.ServeFiling(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "review-filing: %v\n", err)
		os.Exit(1)
	}
}
