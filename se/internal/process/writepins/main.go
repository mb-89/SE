// Command writepins prints the pins of SE's own guidance (PS1.2 G6), after a change of a note or of the tags of a step.
// In se/: `go run ./internal/process/writepins > pins.new`, then move pins.new to process/pins.cue.
package main

import (
	"fmt"
	"os"

	"se/internal/process"
)

func main() {
	r, fs := process.InstalledGuidance(process.Full)
	for _, f := range fs { // a drift is what the new pins repair
		if f.Severity == "error" {
			fmt.Fprintln(os.Stderr, f.Path, f.Line, f.Cause)
		}
	}
	fmt.Print(string(r.Pins()))
}
