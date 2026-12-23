package part

import (
	"io/fs"
	"sync"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/lsp"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/templates"
)

// catalog gives the standard names and the modules that the hub judges a connect value with: those of se, and those in the
// folder installed.
func catalog(installed fs.FS) (msg.Names, []*resolve.Manifest, error) {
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
func languageServer(h module.Host) *lsp.Server {
	set := sync.OnceValue(func() *templates.Set { s, _ := templates.Load(templates.Default()); return s })
	return lsp.New(lsp.Options{Version: releases.This(), Clock: clock.Real{}, Pause: readPause, Catalog: func() (msg.Names, []*resolve.Manifest, error) { return catalog(world.Modules(h.Env)) },
		Templates: func(string) *templates.Set { return set() },
		At: func(dir string) (lsp.Place, bool, bool) {
			at := vcs.At(dir)
			if !at.Known() { // git did not say in time
				return lsp.Place{}, false, true
			}
			if at.Dir == "" {
				return lsp.Place{}, false, false
			}
			fs := world.Disk(h.Memory, h.Env, at.Dir)
			if !sio.IsProject(fs) { // SE keeps no findings there (C13)
				return lsp.Place{}, false, false
			}
			hb, ok := h.Workspace(at.Dir)
			return lsp.Place{Top: at.Dir, Hub: hb, Files: fs}, ok, true
		}})
}
