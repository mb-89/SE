package main

import (
	"fmt"
	"os"
	"slices"
	"sync"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/localdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/lsp"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/templates"
)

// isLSP says whether args start the language server. Some clients add --stdio to each server that they start. Any other
// word goes to the command of the app, which refuses it.
func isLSP(args []string) bool {
	return slices.Equal(args, []string{"lsp"}) || slices.Equal(args, []string{"lsp", "--stdio"})
}

// serveLSP is `se lsp` (CK6.1): the language server for an editor on its standard input and output. It is a thin forwarder
// to the daemon, and opens no hub, no index and no git. The editor starts it, so it is no tool of the registry.
func serveLSP(env map[string]string) int {
	start := self()
	err := localdoor.ForwardLSP(localdoor.RealLSPWorld(env, func() error {
		return programs.Process{}.Detached(start, []string{"hub"}, os.Environ())
	}), os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "the language server of SE ends:", err)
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

// readPause is the time between two reads of the findings for the editors.
const readPause = 250 * time.Millisecond

// languageServer is the server of the route lsp in the daemon of the host h.
func languageServer(h module.Host, env map[string]string) *lsp.Server {
	set := sync.OnceValue(func() *templates.Set { s, _ := templates.Load(templates.Default()); return s })
	return lsp.New(lsp.Options{Version: releases.This(), Clock: clock.Real{}, Pause: readPause, Catalog: catalog,
		Templates: func(string) *templates.Set { return set() },
		At: func(dir string) (lsp.Place, bool, bool) {
			at := vcs.At(dir)
			if !at.Known() { // git did not say in time
				return lsp.Place{}, false, true
			}
			if at.Dir == "" {
				return lsp.Place{}, false, false
			}
			fs := disk(h.Memory, env, at.Dir)
			if !sio.IsProject(fs) { // SE keeps no findings there (C13)
				return lsp.Place{}, false, false
			}
			hb, ok := h.Workspace(at.Dir)
			return lsp.Place{Top: at.Dir, Hub: hb, Files: fs}, ok, true
		}})
}
