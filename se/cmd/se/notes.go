package main

import (
	"sync"
	"time"

	"se/internal/agent/statusbar"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/releases"
	"se/internal/learn"
	"se/internal/settings"
	"se/internal/state"
	"se/internal/testsel/part"
)

// notesEvery is how long the band's notes of a workspace stay: an upgrade and a due retro change rarely. It is shorter
// than Look, so each slow look of the band reads them.
const notesEvery = Look / 2

// bandNotes gives, for the workspace at top, the band's notes (AB5.7): an upgrade on offer, a due retro, and the port
// that door gives. The first two are read at most once per notesEvery and kept between; one workspace does not wait for
// the disk of another. A foreign project has none of them.
func bandNotes(mem *files.Memory, env map[string]string, c sio.Clock, door func() int) func(top string) func() statusbar.Notes {
	return func(top string) func() statusbar.Notes {
		var mu sync.Mutex
		var at time.Time
		var n statusbar.Notes
		var pushes learn.Pushes
		var x sio.IO // one for all reads: its git module knows the repository
		var known bool
		return func() statusbar.Notes {
			mu.Lock()
			defer mu.Unlock()
			if at.IsZero() || c.Now().Sub(at) >= notesEvery && !(known && (&state.Merges{Files: x.Files, Git: x.VCS}).Now()) {
				if !known {
					x, known = notesIO(mem, env, top)
				}
				n, at = readNotes(x, &pushes), c.Now()
			}
			now := n
			now.Door = door()
			return now
		}
	}
}

// notesIO gives the I/O modules that readNotes needs of the workspace at top; false for a foreign project.
func notesIO(mem *files.Memory, env map[string]string, top string) (sio.IO, bool) {
	x, ok := part.WorkspaceIO(mem, env, top)
	home := sio.Home(env)
	x.Releases, x.Home, x.Install = releases.Real{}, home, home+"/.se"
	return x, ok
}

// readNotes reads the notes of the workspace of x; pushes is what its last call kept.
func readNotes(x sio.IO, pushes *learn.Pushes) statusbar.Notes {
	if x.Files == nil {
		return statusbar.Notes{}
	}
	b, err := x.Files.Read(settings.ProjectFile)
	if err != nil {
		return statusbar.Notes{}
	}
	every := 20
	if d, ok := learn.Settings()["learn.retro_every"].(int); ok {
		every = d
	}
	if p, _ := settings.ParseProject(b); p != nil {
		switch v := p["learn.retro_every"].Value.(type) {
		case int:
			every = v
		case float64:
			every = int(v)
		}
	}
	due, _ := pushes.RetroDue(x, every)
	return statusbar.Notes{Update: len(install.Upgrades(x)) > 0, RetroDue: due}
}
