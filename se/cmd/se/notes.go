package main

import (
	"sync"
	"time"

	"se/internal/agent/bridgehead"
	"se/internal/agent/statusbar"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/releases"
	"se/internal/learn"
	"se/internal/settings"
	"se/internal/testsel/part"
)

// notesEvery is how long the band's notes of a workspace stay: an upgrade and a due retro change rarely, and the
// band beats every 5 s.
const notesEvery = time.Minute

// bandNotes gives, for the workspace at top, the band's notes (AB5.7): an upgrade on offer and a due retro. They are
// read at most once per notesEvery and kept between; one workspace does not wait for the disk of another. A foreign
// project has none.
func bandNotes(mem *files.Memory, env map[string]string, c sio.Clock) func(top string) func() statusbar.Notes {
	return func(top string) func() statusbar.Notes {
		var mu sync.Mutex
		var at time.Time
		var n statusbar.Notes
		var pushes learn.Pushes
		return func() statusbar.Notes {
			mu.Lock()
			defer mu.Unlock()
			if at.IsZero() || c.Now().Sub(at) >= notesEvery {
				n, at = readNotes(mem, env, top, &pushes), c.Now()
			}
			return n
		}
	}
}

// readNotes reads the notes of the workspace at top; pushes is what its last call kept.
func readNotes(mem *files.Memory, env map[string]string, top string, pushes *learn.Pushes) statusbar.Notes {
	x, ok := part.WorkspaceIO(mem, env, top)
	if !ok {
		return statusbar.Notes{}
	}
	home := bridgehead.Home(env)
	x.Releases, x.Home, x.Install = releases.Real{}, home, home+"/.se"
	every := 20
	if d, ok := learn.Settings()["learn.retro_every"].(int); ok {
		every = d
	}
	if b, err := x.Files.Read(settings.ProjectFile); err == nil {
		if p, _ := settings.ParseProject(b); p != nil {
			switch v := p["learn.retro_every"].Value.(type) {
			case int:
				every = v
			case float64:
				every = int(v)
			}
		}
	}
	due, _ := pushes.RetroDue(x, every)
	return statusbar.Notes{Update: len(install.Upgrades(x)) > 0, RetroDue: due}
}
