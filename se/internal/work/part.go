package work

import (
	"sync"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/forge"
	"se/internal/io/vcs"
	"se/internal/issues"
	"se/internal/module"
)

// Run is the part of the Work module (MOD1.9.2 H2): it keeps the person's queue, work/packages, in each SE project
// with a GitHub origin (WQ5.1), at once and then at each clock/minute. Conditional requests make a quiet minute
// free (DEC18). With no GitHub token the part writes nothing, so Q stays "?": SE cannot know.
func Run(h module.Host) (func(), error) {
	env := h.Env
	h.Each(Queuer(func(top string) (issues.Host, string, bool) { return forgeOf(env, top) }))
	return func() {}, nil
}

// forgeOf gives the forge door and the repository of the SE project at top: false in a foreign project, with no
// GitHub origin, or with no token.
func forgeOf(env map[string]string, top string) (issues.Host, string, bool) {
	if !isProject(top) {
		return nil, "", false
	}
	g := &vcs.Real{Dir: top}
	defer func() { _ = g.Close() }()
	rs, err := g.Remotes()
	if err != nil {
		return nil, "", false
	}
	for _, r := range rs {
		if r.Name != "origin" {
			continue
		}
		repo, ok := issues.RepoOf(r.URL)
		if !ok {
			return nil, "", false
		}
		f, err := forge.New(env, clock.Real{}.Now)
		if err != nil {
			return nil, "", false // no token: Q stays "?" (WQ5.1 P2)
		}
		return f, repo, true
	}
	return nil, "", false
}

// Queuer gives the starter of the queue part: in the workspace at top, where open gives the forge and the
// repository, it refreshes work/packages at once and at each clock/minute, one refresh at a time, until its stop.
func Queuer(open func(top string) (issues.Host, string, bool)) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		f, repo, ok := open(top)
		if !ok {
			return func() {}
		}
		p, err := h.Port(ModuleName)
		if err != nil {
			return func() {}
		}
		var mu sync.Mutex
		busy := false
		refresh := func() {
			mu.Lock()
			if busy {
				mu.Unlock()
				return
			}
			busy = true
			mu.Unlock()
			_, _ = Refresh(f, repo, p) // a failed read keeps the last value
			mu.Lock()
			busy = false
			mu.Unlock()
		}
		go refresh() // starters run under the host's lock; the first read of a big plan takes minutes (WQ2.1)
		stop, err := p.Watch(clock.Name, func(sio.Value) { go refresh() })
		if err != nil {
			return func() {}
		}
		return stop
	}
}

// isProject says whether top holds an SE project: se.yaml at its top (C13).
func isProject(top string) bool {
	_, err := files.Real{Root: top, Clock: clock.Real{}}.Read("se.yaml")
	return err == nil
}
