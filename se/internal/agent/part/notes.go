package part

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"se/internal/agent"
	"se/internal/agent/statusbar"
	"se/internal/gate"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/learn"
	"se/internal/module/world"
	"se/internal/settings"
	"se/internal/state"
)

// notesEvery is how long the band's notes of a workspace stay: a due retro changes rarely. It is shorter
// than Look, so each slow look of the band reads them.
const notesEvery = Look / 2

// bandNotes gives, for the workspace at top, the band's notes (AB5.7): a due retro, a due release, and the port
// that door gives. The first is read at most once per notesEvery and kept between; one workspace does not wait for
// the disk of another. A foreign project has none of them. Who asks for the same workspace shares one answer: the feed and the hooks
// ask at the same moment when a session starts.
func (c Commands) bandNotes(mem *files.Memory, env map[string]string, now sio.Clock, door func() int, told func(error)) func(top string) func() statusbar.Notes {
	var tops sync.Map
	return func(top string) func() statusbar.Notes {
		n, _ := tops.LoadOrStore(top, sync.OnceValue(func() func() statusbar.Notes {
			return c.notesOf(now, door, func() (sio.IO, bool) {
				x, ok := world.IO(mem, env, top)
				home := sio.Home(env)
				x.Home, x.Install, x.Refused = home, home+"/.se", told
				return gate.For(agent.ModuleName, x), ok
			})
		}))
		return n.(func() func() statusbar.Notes)()
	}
}

// notesOf gives the band's notes of the workspace that open gives (bandNotes); open says false for a foreign project.
func (c Commands) notesOf(now sio.Clock, door func() int, open func() (sio.IO, bool)) func() statusbar.Notes {
	var mu sync.Mutex
	var at time.Time
	var n statusbar.Notes
	var pushes learn.Pushes
	release := c.ReleaseDue()
	var x sio.IO // one for all reads: its git module knows the repository
	var known bool
	return func() statusbar.Notes {
		mu.Lock()
		defer mu.Unlock()
		if at.IsZero() || now.Now().Sub(at) >= notesEvery && !(known && (&state.Merges{Files: x.Files, Git: x.VCS}).Now()) {
			if !known {
				x, known = open()
			}
			n, at = readNotes(x, &pushes, release), now.Now()
		}
		out := n
		out.Door = door()
		return out
	}
}

// readNotes reads the notes of the workspace of x. pushes and release keep what their last call read: the history is read after a new
// commit only.
func readNotes(x sio.IO, pushes *learn.Pushes, release func(x sio.IO) (bool, error)) statusbar.Notes {
	if x.Files == nil {
		return statusbar.Notes{}
	}
	b, err := x.Files.Read(settings.ProjectFile)
	if err != nil {
		return statusbar.Notes{}
	}
	every := 20 // the default of the manifest of learn
	p, _ := settings.ParseProject(b)
	if e := p["learn.retro_every"]; e.Module == learn.ModuleName { // at the top of the file it does not apply
		if n, err := strconv.Atoi(fmt.Sprint(e.Value)); err == nil {
			every = n
		}
	}
	retro, _ := pushes.RetroDue(x, every)
	due, _ := release(x)
	return statusbar.Notes{RetroDue: retro, ReleaseDue: due, Date: install.Date(x)}
}
