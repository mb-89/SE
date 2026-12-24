package part

import (
	"sync"
	"time"

	"se/internal/agent"
	"se/internal/agent/statusbar"
	"se/internal/gate"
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
func (c Commands) bandNotes(mem *files.Memory, env map[string]string, now sio.Clock, door func() int, date func(x sio.IO) string, told func(error)) func(top string) func() statusbar.Notes {
	var one sync.Mutex
	tops := map[string]func() statusbar.Notes{}
	return func(top string) func() statusbar.Notes {
		one.Lock()
		defer one.Unlock()
		if tops[top] == nil {
			tops[top] = c.notesOf(now, door, date, func() (sio.IO, bool) {
				x, ok := world.IO(mem, env, top, c.Git)
				x.Home = sio.Home(env)
				x.Install, x.Refused = x.Home+"/.se", told
				return gate.For(agent.ModuleName, x), ok
			})
		}
		return tops[top]
	}
}

// notesOf gives the band's notes of the workspace that open gives (bandNotes); open says false for a foreign project.
func (c Commands) notesOf(now sio.Clock, door func() int, date func(x sio.IO) string, open func() (sio.IO, bool)) func() statusbar.Notes {
	var mu sync.Mutex
	var at time.Time
	var n statusbar.Notes
	var pushes learn.Pushes // the history is read after a new commit only
	releaseDue := c.ReleaseDue()
	var x sio.IO // one for all reads: its git module knows the repository
	var known bool
	return func() statusbar.Notes {
		mu.Lock()
		defer mu.Unlock()
		if at.IsZero() || now.Now().Sub(at) >= notesEvery && !(known && (&state.Merges{Files: x.Files, Git: x.VCS}).Now()) {
			if !known {
				x, known = open()
			}
			n, at = readNotes(x, &pushes, releaseDue, date), now.Now()
		}
		out := n
		out.Door = door()
		return out
	}
}

// readNotes reads the notes of the workspace of x. pushes and releaseDue keep what they read for the next time, and date gives the day of the installed SE.
func readNotes(x sio.IO, pushes *learn.Pushes, releaseDue func(x sio.IO) (bool, error), date func(x sio.IO) string) statusbar.Notes {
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
		switch v := e.Value.(type) {
		case int:
			every = v
		case float64:
			every = int(v)
		}
	}
	due, _ := pushes.RetroDue(x, every)
	release, _ := releaseDue(x)
	return statusbar.Notes{RetroDue: due, ReleaseDue: release, Date: date(x)}
}
