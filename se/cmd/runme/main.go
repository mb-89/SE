// Command runme is the program behind the RUNME script (E1, C21): `RUNME setup` installs, upgrades, lists,
// repairs and removes SE; every other RUNME command routes to se. The work is in internal/runme.
package main

import (
	"os"

	"se/cmd/internal/start"
	"se/internal/io/vcs"
	"se/internal/runme"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	var opened []*vcs.Real // the git modules: each keeps a git process for its reads, closed when SE stops (VC1.1)
	code := runme.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, start.Modules(dir, start.Environ(), &opened, nil))
	for _, g := range opened {
		_ = g.Close()
	}
	os.Exit(code)
}
