// Command runme is the program behind the RUNME script (E1, C21): `RUNME setup` installs, upgrades, lists,
// repairs and removes SE. The work is in internal/runme.
package main

import (
	"os"

	sio "se/internal/io"
	"se/internal/runme"
)

func main() {
	os.Exit(runme.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, sio.IO{}))
}
