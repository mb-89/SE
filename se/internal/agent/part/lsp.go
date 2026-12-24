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
			if !at.Known() { // git did not say in time
				return lsp.Place{}, false, true
			}
			if at.Dir == "" {
				return lsp.Place{}, false, false
			}
			fs := gate.Files(agent.ModuleName, h.Env, world.Disk(files.Of(files.Of(h.Memory)), h.Env, at.Dir), h.Refused)
			if !sio.IsProject(fs) { // SE keeps no findings there (C13)
				return lsp.Place{}, false, false
			}
			hb, ok := h.Workspace(at.Dir)
			return lsp.Place{Top: at.Dir, Hub: hb, Files: fs}, ok, true
		}})
}
