// Package part is the part of the Agent module (MOD1.12): SE's local door with the hook route, and the status
// band's beat. The module host runs it; it is a package of its own, as bridgehead uses the agent package.
package part

import (
	"sync"
	"time"

	"se/internal/agent/bridgehead"
	"se/internal/agent/statusbar"
	"se/internal/agent/typed"
	"se/internal/hub"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/localdoor"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/learn"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/settings"
)

// Run is the Agent module's part (MOD1.12 Q2): the band's beat in each workspace, and the local door.
func Run(h module.Host) (func(), error) {
	band(h, h.Env)
	return localDoor(h, h.Env)
}

// tempDir gives the folder of temporary files that env names, as the OS does: TMPDIR, TEMP or TMP, else /tmp.
func tempDir(env map[string]string) string {
	for _, k := range []string{"TMPDIR", "TEMP", "TMP"} {
		if d := env[k]; d != "" {
			return d
		}
	}
	return "/tmp"
}

// workspaceIO gives the I/O modules of the SE project at top that the band's notes read; false in a foreign
// project.
func workspaceIO(env map[string]string, top string) (sio.IO, bool) {
	fs := disk(env, top)
	if _, err := fs.Read(settings.ProjectFile); err != nil {
		return sio.IO{}, false
	}
	return sio.IO{Files: fs, VCS: &vcs.Real{Dir: top, Local: resolve.BuiltinTable().Local}, Clock: clock.Real{},
		Programs: programs.Real{Dir: top}, Harness: harness.NewReal(top, env), Env: env, Dir: top}, true
}

// localDoor runs SE's local door (AB1.5) with the agent's hook route, and gives its stop.
func localDoor(h module.Host, env map[string]string) (func(), error) {
	var mu sync.Mutex
	notes := bandNotes(env, clock.Real{})   // the band's notes, also when a hook writes the feed (AB5.7)
	places := map[string]bridgehead.Place{} // by cwd: git and the state folder are read once per folder
	tops := map[string]string{}             // by cwd, also for a folder of no workspace
	b := bridgehead.Bridge{Env: env, Session: h.Session, At: func(cwd string) (bridgehead.Place, bool) {
		if cwd == "" {
			return bridgehead.Place{}, false
		}
		mu.Lock()
		p, ok := places[cwd]
		top, seen := tops[cwd]
		mu.Unlock()
		if ok {
			return p, true
		}
		if !seen {
			top = vcs.Top(cwd)
			mu.Lock()
			tops[cwd] = top
			mu.Unlock()
		}
		hb, ok := h.Workspace(top)
		if !ok { // not cached: the workspace may register later
			return bridgehead.Place{}, false
		}
		fs := disk(env, top)
		p = bridgehead.Place{Hub: hb, Files: fs, Notes: stateNotes(top), Feed: &statusbar.Writer{Files: fs, Clock: clock.Real{}, Notes: notes(top)}}
		mu.Lock()
		places[cwd] = p
		mu.Unlock()
		return p, true
	}}
	return localdoor.OpenReal(env, map[string]localdoor.Route{"hook": b.Route}, h.Touch,
		func(r *msg.Refusal) { h.Finding(machineFinding(r)) })
}

// machineFinding gives the critical machine finding of the door's refusal r (HUB1.9 F7): a taken port or a broken
// hook.json. The person sees it in the C count and in se status C, with its remedy (ER1).
func machineFinding(r *msg.Refusal) msg.Finding {
	link := r.Link
	if link == "" {
		link = "se help " + r.ID
	}
	return msg.Finding{ID: r.ID, Rule: r.ID, Severity: "critical", Cause: r.Cause, Expectation: r.Expectation,
		Remedy: r.Remedy, Link: link}
}

// disk is the files port of the repository at top, with the home folder and the installed SE (~/.se); the route
// reads through it (AB1.3), and writes the status band's feed (AB5).
func disk(env map[string]string, top string) sio.Files {
	h := bridgehead.Home(env)
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	return files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local, Temp: tempDir(env), Install: h + "/.se", Home: h},
		Clock: clock.Real{}}
}

// stateNotes opens the state folder of the project at top for the agent's note (AB6 T5); nil when it cannot.
func stateNotes(top string) typed.Notes {
	root, err := statedir.Root(osdoor.Real{}, hub.Workspace(top))
	if err != nil {
		return nil
	}
	n, err := statedir.Open(root, top)
	if err != nil {
		return nil
	}
	return n
}

// Beat is how often the band part writes the feed of each open workspace (AB5.4). The band shows the hub as down
// when the feed's beat is three beats old.
const Beat = 5 * time.Second

// band keeps the status band's feed fresh in each workspace the hub opens (AB5.4): at once, then every Beat. Each
// write carries the host's time; the host ends with the hub, so the band sees when the hub stops.
func band(h module.Host, env map[string]string) {
	notes := bandNotes(env, clock.Real{})
	h.Each(beater(clock.Real{}, notes, func(top string) (statusbar.Files, bool) {
		fs := disk(env, top)
		_, err := fs.Read(settings.ProjectFile) // a foreign project gets no feed: SE keeps no file there (AB5 B2)
		return fs, err == nil
	}))
}

// beater gives the starter of the band part: for the workspace at top it writes the feed through files(top) on
// the clock c, until its stop. A tick where files says the folder is no SE project writes nothing.
func beater(c sio.Clock, notes func(top string) func() statusbar.Notes, files func(top string) (statusbar.Files, bool)) func(top string, h sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		var n func() statusbar.Notes
		if notes != nil {
			n = notes(top)
		}
		done := make(chan struct{})
		stopped := func() bool {
			select {
			case <-done:
				return true
			default:
				return false
			}
		}
		go func() {
			for !stopped() {
				next := c.After(Beat) // asked before the write: the next beat is due 5 s after this one
				if fs, ok := files(top); ok {
					// A failed write leaves the beat old: the band then shows the hub as down.
					_ = (&statusbar.Writer{Files: fs, Clock: c, Notes: n}).Refresh(h)
				}
				select {
				case <-done:
				case <-next:
				}
			}
		}()
		return func() { close(done) }
	}
}

// notesEvery is how long the band's notes of a workspace stay: an upgrade and a due retro change rarely, and the
// band beats every 5 s.
const notesEvery = time.Minute

// bandNotes gives, for the workspace at top, the band's notes (AB5.7): an upgrade on offer and a due retro. They are
// read at most once per notesEvery and kept between. A foreign project has none.
func bandNotes(env map[string]string, c sio.Clock) func(top string) func() statusbar.Notes {
	var mu sync.Mutex
	type kept struct {
		at time.Time
		n  statusbar.Notes
	}
	cache := map[string]kept{}
	return func(top string) func() statusbar.Notes {
		return func() statusbar.Notes {
			mu.Lock()
			defer mu.Unlock()
			if k, ok := cache[top]; ok && c.Now().Sub(k.at) < notesEvery {
				return k.n
			}
			n := readNotes(env, top)
			cache[top] = kept{c.Now(), n}
			return n
		}
	}
}

// readNotes reads the notes of the workspace at top.
func readNotes(env map[string]string, top string) statusbar.Notes {
	x, ok := workspaceIO(env, top)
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
	due, _ := learn.RetroDue(x, every)
	return statusbar.Notes{Update: len(install.Upgrades(x)) > 0, RetroDue: due}
}
