package part

import (
	"io/fs"
	"time"

	"se/internal/agent"
	"se/internal/gate"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/lsp"
	"se/internal/module/host"
	"se/internal/module/world"
	"se/internal/msg/wiring"
	"se/internal/resolve"
)

// catalog gives the standard names and the modules that the hub judges a connect value with: those of se, and those in the
// folder installed.
func catalog(installed fs.FS) (wiring.Names, []*resolve.Manifest, error) {
	c, err := hub.With(resolve.ReadInstalled(installed))
	if err != nil {
		return nil, nil, err
	}
	names, err := c.Checker.Names()
	if err != nil {
		return nil, nil, err
	}
	ms, err := resolve.Load(resolve.Builtin())
	return names, append(ms, c.Installed.Modules...), err
}

// readPause is the time between two reads of the findings for the editors.
const readPause = 250 * time.Millisecond

// languageServer is the server of the route lsp of the host h.
func languageServer(h host.Host) *lsp.Server {
	return lsp.New(lsp.Options{Version: releases.This(), Clock: clock.Real{}, Pause: readPause, Catalog: func() (wiring.Names, []*resolve.Manifest, error) { return catalog(world.Modules(h.Env)) },
		At: func(dir string) (lsp.Place, bool, bool) {
			at := vcs.At(dir)
			return placeAt(h, at.Dir, at.Known())
		}})
}

// placeAt gives the workspace of a folder of the editor as lsp.Options.At does: top is what git says of it, and known whether git said it
// in time.
func placeAt(h host.Host, top string, known bool) (p lsp.Place, ok, again bool) {
	if !known || top == "" {
		return p, false, !known
	}
	fs := gate.Files(agent.ModuleName, h.Env, world.Disk(files.Of(h.Memory), h.Env, top), h.Refused)
	if !sio.IsProject(fs) { // SE keeps no findings there (C13)
		return p, false, false
	}
	hb, ok := h.Workspace(top)
	return lsp.Place{Top: top, Hub: hb, Files: fs}, ok, true
}
