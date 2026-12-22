package main

import (
	"os"
	"sync"

	"se/internal/agent"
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
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
)

// localDoor is the part of the daemon that runs SE's local door (AB1.5) with the agent's hook route. The program
// hands it to hub.Serve; the hub names neither (DEC-U88).
func localDoor(env map[string]string, socket *localdoor.Socket) hub.Part {
	return func(h hub.Host) (func(), error) {
		var mu sync.Mutex
		notes := bandNotes(env, clock.Real{})   // the band's notes, also when a hook writes the feed (AB5.7)
		places := map[string]bridgehead.Place{} // by cwd: git and the state folder are read once per folder
		tops := map[string]string{}             // by cwd, also for a folder of no workspace
		b := bridgehead.Bridge{Env: env, Clock: clock.Real{}, Session: h.Session, At: func(cwd string) (bridgehead.Place, bool) {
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
			if !ok && top == "" {
				return bridgehead.Place{}, false
			}
			fs := disk(env, top)
			if !ok { // not cached: the next call tries again. The hook says that this one was not checked
				return bridgehead.Place{Files: fs}, true
			}
			p = bridgehead.Place{Hub: hb, Files: fs, Notes: stateNotes(top), Feed: &statusbar.Writer{Files: fs, Clock: clock.Real{}, Notes: notes(top)},
				Guide: &agent.Guide{},
				Prompt: func(chat, prompt string) (string, bool) {
					var opened []*vcs.Real // the git modules: each keeps a git process for its reads
					return app.Prompt(func() (sio.IO, func()) {
						x := modules(top, env, &opened, nil)
						x.Hub = hb
						return x, func() {
							for _, g := range opened {
								_ = g.Close()
							}
						}
					}, chat, prompt)
				}}
			mu.Lock()
			places[cwd] = p
			mu.Unlock()
			return p, true
		}}
		return localdoor.OpenReal(env, socket, map[string]localdoor.Route{"hook": b.Route}, h.Touch,
			func(r *msg.Refusal) { h.Finding(machineFinding(r)) })
	}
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
