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
			tops[top] = c.notesOf(now, door, date, func() (sio.IO, bool) { return notesIO(mem, env, top, told) })
		}
		return tops[top]
	}
}

// notesOf gives the band's notes of the workspace that open gives (bandNotes); open says false for a foreign project.
func (c Commands) notesOf(now sio.Clock, door func() int, date func(x sio.IO) string, open func() (sio.IO, bool)) func() statusbar.Notes {
	var mu sync.Mutex
	var at time.Time
	var n statusbar.Notes
	kept := keptNotes{release: c.ReleaseDue()}
	var x sio.IO // one for all reads: its git module knows the repository
	var known bool
	return func() statusbar.Notes {
		mu.Lock()
		defer mu.Unlock()
		if at.IsZero() || now.Now().Sub(at) >= notesEvery && !(known && (&state.Merges{Files: x.Files, Git: x.VCS}).Now()) {
			if !known {
				x, known = open()
			}
			n, at = readNotes(x, &kept, date), now.Now()
		}
		out := n
		out.Door = door()
		return out
	}
}

// notesIO gives the I/O modules that readNotes needs of the workspace at top; false for a foreign project.
func notesIO(mem *files.Memory, env map[string]string, top string, told func(error)) (sio.IO, bool) {
	x, ok := world.IO(mem, env, top)
	home := sio.Home(env)
	x.Home, x.Install, x.Refused = home, home+"/.se", told
	return gate.For(agent.ModuleName, x), ok
}

// keptNotes is what the last read of the notes keeps for the next one: the history is read after a new commit only.
type keptNotes struct {
	pushes  learn.Pushes
	release func(x sio.IO) (bool, error)
}

// readNotes reads the notes of the workspace of x; kept is what its last call kept, and date gives the day of the installed SE.
func readNotes(x sio.IO, kept *keptNotes, date func(x sio.IO) string) statusbar.Notes {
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
	due, _ := kept.pushes.RetroDue(x, every)
	release, _ := kept.release(x)
	return statusbar.Notes{RetroDue: due, ReleaseDue: release, Date: date(x)}
}
