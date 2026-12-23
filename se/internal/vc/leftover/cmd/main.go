// Command leftover decides which branches the branch cleanup deletes and which ones hold work that nobody sees. The
// workflow .github/workflows/branch-cleanup.yml builds it and calls it. It is in no release of SE.
package main

import (
	"os"

	"se/internal/vc/leftover"
)

func main() { os.Exit(leftover.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
