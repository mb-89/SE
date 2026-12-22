package main

import (
	"os"
	"sync"

	"se/internal/agent/bridgehead"
	"se/internal/agent/statusbar"
	"se/internal/agent/typed"
	"se/internal/app"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/resolve"
)

// door opens SE's local door (AB1.5), the only way into the resident: the clients' route, which the hub serves, and
// the agent's hook route. socket holds the listener of the resident before. The hub names neither (DEC-U88).
func door(env map[string]string, socket programs.Inherited) func(module.Host, func(string, []byte) []byte, *hub.State) (hub.Door, error) {
	return func(h module.Host, bus func(op string, body []byte) []byte, from *hub.State) (hub.Door, error) {
		var take *localdoor.Taken
		if from != nil {
			take = &localdoor.Taken{Config: localdoor.Config{Port: from.Port, Token: from.Token}, Listener: socket.Listener}
		}
		routes := map[string]localdoor.Route{"hook": hookRoute(env, h).Route,
			hub.Route: func(op string, body []byte, _ func(string) string) []byte { return bus(op, body) }}
		r, err := localdoor.OpenReal(env, routes, h.Touch, func(r *msg.Refusal) { h.Finding(machineFinding(r)) }, take)
		if err != nil {
			return nil, err
		}
		return r, nil
	}
}

// hookRoute is the agent's hook route over the workspaces of h.
func hookRoute(env map[string]string, h module.Host) bridgehead.Bridge {
	var mu sync.Mutex
	notes := bandNotes(env, clock.Real{})   // the band's notes, also when a hook writes the feed (AB5.7)
	places := map[string]bridgehead.Place{} // by cwd: git and the state folder are read once per folder
	tops := map[string]string{}             // by cwd, also for a folder of no workspace
	return bridgehead.Bridge{Env: env, Session: h.Session, At: func(cwd string) (bridgehead.Place, bool) {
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
		if !ok { // not cached: the workspace may open later
			return bridgehead.Place{}, false
		}
		fs := disk(env, top)
		p = bridgehead.Place{Hub: hb, Files: fs, Notes: stateNotes(top), Feed: &statusbar.Writer{Files: fs, Clock: clock.Real{}, Notes: notes(top)},
			Prompt: func(chat, prompt string) (string, bool) {
				var opened []*vcs.Real // the git modules: each keeps a git process for its reads
				defer func() {
					for _, g := range opened {
						_ = g.Close()
					}
				}()
				return app.Prompt(func() sio.IO {
					x := modules(top, env, &opened, nil)
					x.Hub = hb
					return x
				}, chat, prompt)
			}}
		mu.Lock()
		places[cwd] = p
		mu.Unlock()
		return p, true
	}}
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
	return files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local, Temp: os.TempDir(), Install: h + "/.se", Home: h},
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
