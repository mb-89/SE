package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"se/internal/agent"
	"se/internal/agent/bridgehead"
	"se/internal/agent/statusbar"
	"se/internal/agent/typed"
	"se/internal/app"
	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/localdoor"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/settings"
	"se/internal/state"
)

// localDoor is the part of the daemon that runs SE's local door (AB1.5) with the agent's hook route and the
// route of the language server. The program
// hands it to hub.Serve; the hub names neither (DEC-U88).
func localDoor(env map[string]string, socket *localdoor.Socket, above *statusbar.Above, words *settings.Words) hub.Part {
	return func(h hub.Host) (func(), error) {
		var mu sync.Mutex
		// the band's notes, also when a hook writes the feed (AB5.7)
		notes := bandNotes(h.Memory, env, clock.Real{}, socket.Port)
		places := map[string]bridgehead.Place{} // by cwd: git and the state folder are read once per folder
		tops := map[string]string{}             // by cwd, also for a folder of no workspace
		desks := map[string]*app.Desk{}         // by top folder: the sessions of a project share it
		deskOf := func(top string) *app.Desk {
			mu.Lock()
			defer mu.Unlock()
			if desks[top] == nil {
				desks[top] = new(app.Desk)
			}
			return desks[top]
		}
		// The manifests load once, at the first call from a folder of no SE project.
		foreign := sync.OnceValue(func() func(*msg.Action) *msg.Verdict {
			return app.Foreign(nil, sio.IO{Files: disk(h.Memory, env, ""), Env: env})
		})
		missed := &bridgehead.Missed{Read: harness.Unanswered, Tell: func(n int) { h.Finding(unanswered(n)) }}
		leaving := make(chan struct{})
		anywhere := disk(h.Memory, env, "")
		b := bridgehead.Bridge{Env: env, Clock: clock.Real{}, Session: h.Session, Missed: missed, Words: words, Paths: new(sync.Map), Shut: new(sync.Map), Leaving: leaving, Seen: below(h, env, above), Holder: func() func(string) (sio.Holder, bool) { return glance(anywhere).Holder }, At: func(cwd string) (bridgehead.Place, bool) {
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
				at := vcs.In(h.Memory, cwd)
				if top, seen = at.Dir, at.Known(); seen {
					mu.Lock()
					tops[cwd] = top
					mu.Unlock()
				}
			}
			var hb sio.Hub
			if seen { // else git did not say in time which workspace it is, and the next event asks again
				hb, ok = h.Workspace(top)
			}
			if !ok && top == "" {
				return bridgehead.Place{Late: !seen}, false
			}
			fs := disk(h.Memory, env, top)
			x := sync.OnceValue(func() sio.IO { // one for all events: its git module ends its process when nothing is read
				x := modules(top, env, new([]*vcs.Real), nil, h.Memory, time.Time{})
				x.Hub = &fresh{Hub: hb, clock: clock.Real{}}
				return x
			})
			p = bridgehead.Place{Top: filepath.ToSlash(top), Files: fs, InRepo: untilYes(func() bool { return state.InRepo(x().VCS) }),
				Foreign: func(a *msg.Action) *msg.Verdict { return foreign()(a) },
				Work: func(ev sio.Event, env map[string]string) sio.Answer {
					y := x()
					y.Env, y.Dir = env, ev.Cwd
					if path := env["PATH"]; path != "" { // the session's: the daemon may be older than a program it needs
						y.Programs = y.Programs.(programs.Real).On(path)
					}
					return deskOf(top).Answer(y, ev)
				}}
			if !ok { // not cached: the next call tries again. The hook says that this one was not checked
				return p, true
			}
			p.Hub, p.Notes, p.Clock, p.Feed = hb, stateNotes(env, top), clock.Real{}, &statusbar.Writer{Files: ofProject{fs}, Clock: clock.Real{}, Notes: notes(top), Took: func(f statusbar.Feed) { _ = above.Take(top, f) }}
			p.Guide = &agent.Guide{}
			p.Prompt = func(chat, prompt string) (string, bool) {
				if text, ok := app.Prompt(x, chat, prompt); ok {
					return text, true
				}
				text := app.Suspects(x())
				return text, text != ""
			}
			mu.Lock()
			places[cwd] = p
			mu.Unlock()
			return p, true
		}}
		editors := languageServer(h, env)
		stop, err := localdoor.OpenReal(env, socket, files.WritePrivate, map[string]localdoor.Route{"hook": b.Route, "lsp": editors.Route}, h.Touch,
			func(r *msg.Refusal) { h.Finding(machineFinding(r)) })
		return func() { // first the posts that wait for a finding: the door waits for each post in hand
			editors.Close()
			close(leaving)
			stop()
		}, err
	}
}

// machineFinding gives the critical machine finding of the door's refusal r (HUB1.9 F7): a taken port or a broken
// hook.json. The person sees it in the C count and in se status C, with its remedy (ER1).
func machineFinding(r *msg.Refusal) msg.Finding {
	link := r.Link
	if link == "" {
		link = "se help " + r.ID.String()
	}
	return msg.Finding{ID: r.ID.String(), Rule: r.ID.String(), Severity: "critical", Cause: r.Cause, Expectation: r.Expectation,
		Remedy: r.Remedy, Link: link}
}

// unanswered gives the machine finding of n tool calls that ran with no verdict of the sentinel. Its remedy holds the
// count too, for se status lists a finding with its remedy only.
func unanswered(n int) msg.Finding {
	const id = string(errid.GuardUnanswered)
	return msg.Finding{ID: id, Rule: id, Severity: "warning",
		Cause:       fmt.Sprintf("tool calls that ran with no verdict of the sentinel, for SE gave no answer in time: %d", n),
		Expectation: "the sentinel judges each tool call of an SE project",
		Remedy:      fmt.Sprintf("read what these calls changed (%d calls with no verdict); se status starts SE when it is down", n), Link: "se help " + id}
}

// untilYes gives a question that asks again until the answer is yes: se new may make the repository while the daemon
// runs, and the sentinel then judges its calls.
func untilYes(ask func() bool) func() bool {
	var yes atomic.Bool
	return func() bool {
		if !yes.Load() {
			yes.Store(ask())
		}
		return yes.Load()
	}
}

// disk is the files port of the repository at top, or of no repository when top is "", with the home folder and the installed SE (~/.se); the route
// reads through it (AB1.3), and writes the status band's feed (AB5).
func disk(mem *files.Memory, env map[string]string, top string) sio.Files {
	h := sio.Home(env)
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	return files.Real{Root: top, Rules: files.Rules{NoRepo: top == "", Owners: files.Owners(owned.Owners), Local: owned.Local, Temp: os.TempDir(), Install: h + "/.se", Home: h},
		Clock: clock.Real{}, Memory: mem}
}

// glance gives fs for the check of one tool call, which asks the disk once for each path (files.Real.Glance).
func glance(fs sio.Files) sio.Files {
	if r, ok := fs.(files.Real); ok {
		return r.Glance()
	}
	return fs
}

// envOS is the operating system with the environment env, the one SE was given.
type envOS struct {
	osdoor.Real
	env map[string]string
}

// Env gives the variable of env.
func (o envOS) Env(name string) (string, bool, error) {
	v, ok := o.env[name]
	return v, ok, nil
}

// stateNotes opens the state folder of the project at top for the agent's note (AB6 T5); nil when it cannot.
func stateNotes(env map[string]string, top string) typed.Notes {
	root, err := statedir.Root(envOS{env: env}, hub.Workspace(top))
	if err != nil {
		return nil
	}
	n, err := statedir.Open(root, top)
	if err != nil {
		return nil
	}
	return n
}
