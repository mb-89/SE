package main

import (
	"fmt"
	"os"
	"slices"

	"se/internal/io/localdoor"
	"se/internal/io/programs"
)

// isLSP says whether args start the language server. Some clients add --stdio to each server that they start. Any other
// word goes to the command of the app, which refuses it.
func isLSP(args []string) bool {
	return slices.Equal(args, []string{"lsp"}) || slices.Equal(args, []string{"lsp", "--stdio"})
}

// serveLSP is `se lsp` (CK6.1): the language server for an editor on its standard input and output. It is a thin forwarder
// to the module host, and opens no hub, no index and no git. The editor starts it, so it is no tool of the registry.
func serveLSP(env map[string]string) int {
	start := self()
	err := localdoor.ForwardLSP(localdoor.RealLSPWorld(env, func() error {
		exe, args := programs.HubOf(start)
		return programs.Process{}.Detached(exe, args, os.Environ())
	}), os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "the language server of SE ends:", err)
		return 1
	}
	return 0
}
