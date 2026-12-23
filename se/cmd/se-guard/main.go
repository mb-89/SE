// Command se-guard is the guard of SE (MOD2): the hub starts it first and keeps it alive. It judges each tool call of an agent and
// does nothing else, so no fault of another module leaves a call unchecked.
package main

import (
	"os"

	"se/internal/guard/program"
	"se/internal/io/programs"
	"se/internal/io/statedir"
)

func main() {
	self, err := programs.Process{}.Exe()
	if err != nil {
		self = os.Args[0]
	}
	os.Exit(program.Main(os.Args[1:], statedir.Start(programs.SEBeside(self))))
}
