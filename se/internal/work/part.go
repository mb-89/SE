package work

import (
	"errors"
	"path/filepath"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/forge"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/issues"
	"se/internal/module"
	"se/internal/msg"
)

// Run is the part of the Work module (MOD1.9.2 H2): it keeps the person's queue, work/packages, in each SE project
// with a GitHub origin (WQ5.1), at once and then at each clock/minute. Conditional requests make a quiet minute
// free (DEC18). In each workspace it also runs the module itself (Start). With no GitHub token the part writes no queue, so Q stays "?": SE cannot know. Its findings,
// findings/work, then name what to set, and the part asks again each minute (MS1.6, WQ5.2).
func Run(h module.Host) (func(), error) {
	env := h.Env
	ds := &doors{}
	h.Each(Queuer(func(top string) Source { return sourceOf(h.Memory, env, top, ds) }))
	h.Each(func(top string, hb sio.Hub) func() {
		return Start(top, files.Real{Root: top, Clock: clock.Real{}, Memory: h.Memory}, hb)
	})
	return func() {}, nil
}

// Start runs the Work module on h for the workspace at top, whose files f reaches (WQ1.2, DEC-U46): the one writer of
// work/state, and the answer to next/get. It gives the stop. A module that cannot start answers nothing, and a reader
// of work/state sees that it is not known.
func Start(top string, f sio.Files, h sio.Hub) func() {
	p, err := h.Port(ModuleName)
	if err != nil {
		return func() {}
	}
	m := &Module{Port: p, Files: f}
	if top != "" {
		m.Folder = filepath.Base(filepath.Clean(top))
	}
	end, err := p.Answer(NextName, func(ask msg.Message) ([]msg.Message, error) {
		_ = m.Refresh(true) // the tree of now: the news of an edit or a commit of a moment ago may be on its way
		return m.Ask(ask)
	})
	if err != nil {
		return func() {}
	}
	stop, err := m.Run()
	if err != nil {
		stop = func() {} // next/get still answers: each ask reads anew
	}
	return func() { stop(); end() }
}

// Source is what the queue of a workspace reads: the forge and the repository, or why there is none.
type Source struct {
	Project bool         // the workspace is an SE project: the part writes its findings there
	Host    issues.Host  // the forge door; nil: none
	Repo    string       // owner/name
	NoToken *msg.Refusal // no source gave a GitHub token (forge.NoToken)
}

// doors are the forge doors of the open workspaces, one for each repository and token: the clones and worktrees of a
// repository read its plan once, for a door asks again only for what changed.
type doors struct {
	mu   sync.Mutex
	m    map[[2]string]*forge.Real
	gits sync.Map // by the top of a workspace, its git module: it knows the repository, for the question of each minute
}

// of gives the door that reads repo with the token of f: f itself, when it is the first.
func (d *doors) of(f *forge.Real, repo string) *forge.Real {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := [2]string{repo, f.Token}
	if d.m == nil {
		d.m = map[[2]string]*forge.Real{}
	}
	if d.m[k] == nil {
		d.m[k] = f
	}
	return d.m[k]
}

// sourceOf gives the source of the queue of the workspace at top.
func sourceOf(mem *files.Memory, env map[string]string, top string, ds *doors) Source {
	if !isProject(mem, top) {
		return Source{}
	}
	f, repo, err := forgeOf(env, top, ds)
	s := Source{Project: true, Host: f, Repo: repo}
	errors.As(err, &s.NoToken)
	return s
}

// forgeOf gives the forge door and the repository of the SE project at top. The token is GH_TOKEN, else
// GITHUB_TOKEN, else gh's login (MS1.6). A project with no GitHub origin gives no door and no error; no token gives
// the refusal forge.NoToken.
func forgeOf(env map[string]string, top string, ds *doors) (issues.Host, string, error) {
	g, _ := ds.gits.LoadOrStore(top, &vcs.Real{Dir: top})
	rs, err := g.(*vcs.Real).Remotes()
	if err != nil {
		return nil, "", nil
	}
	for _, r := range rs {
		if r.Name != "origin" {
			continue
		}
		repo, ok := issues.RepoOf(r.URL)
		if !ok {
			return nil, "", nil
		}
		f, err := forge.NewFrom(env, programs.Real{Dir: top}, clock.Real{}.Now)
		if err != nil {
			return nil, "", err // no token: Q stays "?" (WQ5.1 P2)
		}
		return ds.of(f, repo), repo, nil
	}
	return nil, "", nil
}

// isProject says whether top holds an SE project: se.yaml at its top (C13).
func isProject(mem *files.Memory, top string) bool {
	_, err := files.Real{Root: top, Clock: clock.Real{}, Memory: mem}.Read("se.yaml")
	return err == nil
}

// Queuer gives the starter of the queue part: in the workspace at top, where open gives the forge and the
// repository, it refreshes work/packages at once and at each clock/minute, one refresh at a time, until its stop.
// While open gives none, each minute asks it again: a token may come later (MS1.6). In an SE project it writes
// its findings, findings/work, after each refresh: no token, or the waiting items that fail the item checks; an
// empty list says there are none (WQ5.2). A failed read of the forge keeps the last values. When the forge refuses for
// its rate limit, the part asks nothing until the time that the forge named.
func Queuer(open func(top string) Source) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		p, err := h.Port(ModuleName)
		if err != nil {
			return func() {}
		}
		var (
			mu   sync.Mutex
			busy bool
			src  Source
			skip int // the minutes to pass without a question: the forge refused for its rate limit
		)
		refresh := func() {
			mu.Lock()
			if busy {
				mu.Unlock()
				return
			}
			busy = true
			at, pass := src, 0
			mu.Unlock()
			if at.Host == nil {
				at = open(top)
			}
			switch {
			case at.Host != nil:
				left, err := Refresh(at.Host, at.Repo, p)
				var limited *issues.RateLimited
				switch {
				case err == nil:
					_ = p.Write(FindingsName, Findings(nil, left)...)
				case errors.As(err, &limited):
					pass = int(limited.Wait / time.Minute)
				}
			case at.Project:
				_ = p.Write(FindingsName, Findings(at.NoToken, nil)...)
			}
			mu.Lock()
			busy, src, skip = false, at, pass
			mu.Unlock()
		}
		go refresh() // a project opens once its starters ran; the first read of a big plan takes minutes (WQ2.1)
		stop, err := p.Watch(clock.Name, func(sio.Value) {
			mu.Lock()
			wait := skip > 0
			if wait {
				skip--
			}
			mu.Unlock()
			if !wait {
				go refresh()
			}
		})
		if err != nil {
			return func() {}
		}
		return stop
	}
}
