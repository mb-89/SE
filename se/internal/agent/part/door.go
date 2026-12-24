package part

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"se/internal/agent"
	"se/internal/agent/bridgehead"
	"se/internal/agent/statusbar"
	"se/internal/agent/typed"
	"se/internal/errid"
	"se/internal/gate"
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
	"se/internal/module/host"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/settings"
	"se/internal/state"
)

// openDoor runs SE's local door (AB1.5) with the agent's hook route and the route of the language server, on socket, and
// gives its stop. notes are the band's, also when a hook writes the feed (AB5.7).
func (c Commands) openDoor(h host.Host, socket *localdoor.Socket, runs *runs, above *statusbar.Above, notes func(top string) func() statusbar.Notes, pages localdoor.Page) (func(), error) {
	env := h.Env
	var mu sync.Mutex
	type place struct {
		bridgehead.Place
		run int
	}
	places := map[string]place{} // by cwd: git and the state folder are read once per folder and run of its workspace
	tops := map[string]string{}  // by cwd, also for a folder of no workspace
	desks := map[string]Desk{}   // by top folder: the sessions of a project share it
	deskOf := func(top string) Desk {
		mu.Lock()
		defer mu.Unlock()
		if desks[top] == nil {
			desks[top] = c.Desk()
		}
		return desks[top]
	}
	// The manifests load once, at the first call from a folder of no SE project.
	foreign := sync.OnceValue(func() func(*msg.Action) *msg.Verdict {
		return c.Foreign(gate.For(agent.ModuleName, sio.IO{Files: world.Disk(h.Memory, env, ""), Env: env, Refused: h.Refused}))
	})
	at := func(cwd string) (bridgehead.Place, bool) {
		if cwd == "" {
			return bridgehead.Place{}, false
		}
		mu.Lock()
		was, ok := places[cwd]
		top, seen := tops[cwd]
		mu.Unlock()
		run := runs.of(top)
		if ok && was.run == run {
			return was.Place, true
		}
		ok = false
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
			run = runs.of(top)
			if hb, ok = h.Workspace(top); run == 0 { // it opened just now, or its folder is gone
				run = runs.of(top)
			}
		}
		if !ok && top == "" {
			return bridgehead.Place{}, false
		}
		fs := gate.Files(agent.ModuleName, env, world.Disk(h.Memory, env, top), h.Refused)
		x := sync.OnceValue(func() sio.IO { // one for all events: its git module ends its process when nothing is read
			x := c.IO(h.Memory, env, top)
			x.Hub, x.Refused = nil, h.Refused
			if ok {
				x.Hub = settings.Fresh(hb, agent.ModuleName, clock.Real{})
			}
			return x
		})
		named := func() sio.IO { return gate.For(agent.ModuleName, x()) }
		p := bridgehead.Place{Top: filepath.ToSlash(top), Files: fs, InRepo: untilYes(func() bool { return state.InRepo(x().VCS) }),
			Foreign: func(a *msg.Action) *msg.Verdict { return foreign()(a) }, Mark: c.Mark,
			Work: func(ev sio.Event, env map[string]string) sio.Answer {
				y := x()
				y.Env, y.Dir = env, ev.Cwd
				if path := env["PATH"]; path != "" { // the session's: this process may be older than a program it needs
					y.Programs = y.Programs.(programs.Real).On(path)
				}
				return deskOf(top).Answer(gate.For(agent.ModuleName, y), ev)
			}}
		if !ok { // not cached: the next call tries again. The hook says that this one was not checked
			return p, true
		}
		p.Hub, p.Notes, p.Clock, p.Feed = hb, stateNotes(env, top), clock.Real{}, &statusbar.Writer{Files: fs, Clock: clock.Real{}, Notes: notes(top), Took: func(f statusbar.Feed) { _ = above.Take(top, f) }}
		p.Guide = &agent.Guide{}
		p.Prompt = func(chat, prompt string) (string, bool) { return c.Prompt(named, chat, prompt) }
		p.Passed = func(n int, cause string) { c.Passed(named(), n, cause) }
		p.Used = func(name string) { c.Used(named(), "typed", name) }
		p.Tools = func() (*resolve.Registry, error) {
			project, _ := fs.Read(sio.ProjectFile) // none: SE's own
			return resolve.RegistryOf(world.Modules(env), project)
		}
		mu.Lock()
		if run > 0 { // else no part runs there: the next call asks again
			places[cwd] = place{p, run}
		}
		mu.Unlock()
		return p, true
	}
	w := &worked{}
	b := bridgehead.Bridge{Env: env, Scans: above.OfSE,
		Above: &bridgehead.Above{Take: w.Take, Last: w.Last, Same: files.Same, Below: func(folder string) []sio.Checkout {
			return sio.ProjectsBelow(files.Real{Root: folder, Memory: h.Memory})
		}},
		Clock: clock.Real{}, Session: h.Session, Paths: new(sync.Map), Seen: below(h, above),
		Missed: &bridgehead.Missed{Read: harness.Unanswered, Tell: func(n int) { h.Finding(unanswered(n)) }, Broke: h.Broke},
		Holder: world.Disk(h.Memory, env, "").Holder, At: at,
		Late: func(chat, agent string, every bool) string { // the next call of the chat can be in another project
			mu.Lock()
			all := slices.Collect(maps.Values(desks))
			mu.Unlock()
			var out []string
			for _, d := range all {
				if text := d.Late(chat, agent, every); text != "" {
					out = append(out, text)
				}
			}
			slices.Sort(out)
			return strings.Join(out, "\n")
		}}
	editors := languageServer(h)
	stop, err := localdoor.OpenReal(env, socket, files.WritePrivate, map[string]localdoor.Route{"hook": b.Route, "lsp": editors.Route}, pages, h.Touch,
		func(r *msg.Refusal) { h.Finding(machineFinding(r)) })
	return func() { // first the posts that wait for a finding: the door waits for each post in hand
		editors.Close()
		stop()
	}, err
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
	const id = string(errid.SentinelUnanswered)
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
