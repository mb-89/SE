package main

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"se/internal/agent"
	"se/internal/agent/bridgehead"
	"se/internal/agent/statusbar"
	"se/internal/agent/typed"
	"se/internal/app"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/localdoor"
	"se/internal/io/osdoor"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/state"
)

// localDoor is the part of the daemon that runs SE's local door (AB1.5) with the agent's hook route. The program
// hands it to hub.Serve; the hub names neither (DEC-U88).
func localDoor(env map[string]string, socket *localdoor.Socket) hub.Part {
	return func(h hub.Host) (func(), error) {
		var mu sync.Mutex
		notes := bandNotes(env, clock.Real{})   // the band's notes, also when a hook writes the feed (AB5.7)
		places := map[string]bridgehead.Place{} // by cwd: git and the state folder are read once per folder
		tops := map[string]string{}             // by cwd, also for a folder of no workspace
		// The manifests load once, at the first call from a folder of no SE project.
		foreign := sync.OnceValue(func() func(*msg.Action) *msg.Verdict {
			return app.Foreign(sio.IO{Files: disk(env, ""), Env: env})
		})
		missed := &bridgehead.Missed{Read: harness.Unanswered, Tell: func(n int) { h.Finding(unanswered(n)) }}
		b := bridgehead.Bridge{Env: env, Clock: clock.Real{}, Session: h.Session, Missed: missed, At: func(cwd string) (bridgehead.Place, bool) {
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
			suspects := &app.Suspects{}
			p = bridgehead.Place{Files: fs, InRepo: untilYes(func() bool { return inRepo(top) }),
				Foreign: func(a *msg.Action) *msg.Verdict { return foreign()(a) }}
			if !ok { // not cached: the next call tries again. The hook says that this one was not checked
				return p, true
			}
			p = bridgehead.Place{Hub: hb, Files: fs, InRepo: p.InRepo, Foreign: p.Foreign, Notes: stateNotes(env, top), Clock: clock.Real{}, Feed: &statusbar.Writer{Files: fs, Clock: clock.Real{}, Notes: notes(top)},
				Guide: &agent.Guide{},
				Prompt: func(chat, prompt string) (string, bool) {
					var opened []*vcs.Real // the git modules: each keeps a git process for its reads
					open := func() (sio.IO, func()) {
						x := modules(top, env, &opened, nil, time.Time{})
						x.Hub = hb
						return x, func() {
							for _, g := range opened {
								_ = g.Close()
							}
						}
					}
					if text, ok := app.Prompt(open, chat, prompt); ok {
						return text, true
					}
					x, end := open()
					defer end()
					text := suspects.Tell(x)
					return text, text != ""
				}}
			mu.Lock()
			places[cwd] = p
			mu.Unlock()
			return p, true
		}}
		return localdoor.OpenReal(env, socket, files.WritePrivate, map[string]localdoor.Route{"hook": b.Route}, h.Touch,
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

// unanswered gives the machine finding of n tool calls that ran with no verdict of the sentinel. Its remedy holds the
// count too, for se status lists a finding with its remedy only.
func unanswered(n int) msg.Finding {
	const id = "guard.unanswered"
	return msg.Finding{ID: id, Rule: id, Severity: "warning",
		Cause:       fmt.Sprintf("tool calls that ran with no verdict of the sentinel, for SE gave no answer in time: %d", n),
		Expectation: "the sentinel judges each tool call of an SE project",
		Remedy:      fmt.Sprintf("read what these calls changed (%d calls with no verdict); se status starts SE when it is down", n), Link: "se help " + id}
}

// inRepo says whether the folder top is in a Git repository.
func inRepo(top string) bool {
	g := &vcs.Real{Dir: top} // it keeps a git process for its reads
	defer func() { _ = g.Close() }()
	return state.InRepo(g)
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
func disk(env map[string]string, top string) sio.Files {
	h := sio.Home(env)
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	return files.Real{Root: top, Rules: files.Rules{NoRepo: top == "", Owners: files.Owners(owned.Owners), Local: owned.Local, Temp: os.TempDir(), Install: h + "/.se", Home: h},
		Clock: clock.Real{}}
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
