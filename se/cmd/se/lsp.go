package main

import (
	"fmt"
	"io"

	"se/internal/hub"
	"se/internal/lsp"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/state"
)

// serveLSP is `se lsp`: the language server of one editor on in and out (MOD1.14). An editor starts it, so it is no tool
// of the registry. It starts no hub.
func serveLSP(in io.Reader, out, errs io.Writer) int {
	s := lsp.Server{Version: state.Version, Catalog: catalog}
	if err := s.Serve(in, out); err != nil {
		fmt.Fprintln(errs, "the language server of SE:", err)
		return 1
	}
	return 0
}

// catalog gives the standard names and the modules built into se.
func catalog() (msg.Names, []*resolve.Manifest, error) {
	c, err := hub.Embedded()
	if err != nil {
		return nil, nil, err
	}
	names, err := c.Checker.Names()
	if err != nil {
		return nil, nil, err
	}
	ms, err := resolve.Load(resolve.Builtin())
	return names, ms, err
}
