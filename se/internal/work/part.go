package work

import (
	"errors"
	"sync"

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
// free (DEC18). With no GitHub token the part writes nothing, so Q stays "?": SE cannot know. Then the machine
// finding forge.token.none names what to set, and the part asks again each minute (MS1.6).
func Run(h module.Host) (func(), error) {
	env := h.Env
	h.Each(Queuer(func(top string) (issues.Host, string, bool) {
		f, repo, err := forgeOf(env, top)
		tokenFinding(h, f, err)
		return f, repo, f != nil
	}))
	return func() {}, nil
}

// tokenFinding keeps the machine finding forge.token.none while no source gives a token (err), and clears it once
// one does (f). A project with no GitHub origin tells nothing.
func tokenFinding(h module.Host, f issues.Host, err error) {
	var r *msg.Refusal
	switch {
	case errors.As(err, &r) && h.Finding != nil:
		h.Finding(msg.Finding{ID: r.ID, Rule: r.ID, Severity: "warning", Cause: r.Cause, Expectation: r.Expectation,
			Remedy: r.Remedy, Link: "se help " + r.ID})
	case f != nil && h.Clear != nil:
		h.Clear(forge.NoTokenID)
	}
}

// forgeOf gives the forge door and the repository of the SE project at top. The token is GH_TOKEN, else
// GITHUB_TOKEN, else gh's login (MS1.6). A foreign project, or one with no GitHub origin, gives no door and no
// error; no token gives the refusal forge.NoToken.
func forgeOf(env map[string]string, top string) (issues.Host, string, error) {
	if !isProject(top) {
		return nil, "", nil
	}
	g := &vcs.Real{Dir: top}
	defer func() { _ = g.Close() }()
	rs, err := g.Remotes()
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
		return f, repo, nil
	}
	return nil, "", nil
}

// isProject says whether top holds an SE project: se.yaml at its top (C13).
func isProject(top string) bool {
	_, err := files.Real{Root: top, Clock: clock.Real{}}.Read("se.yaml")
	return err == nil
}

// Queuer gives the starter of the queue part: in the workspace at top, where open gives the forge and the
// repository, it refreshes work/packages at once and at each clock/minute, one refresh at a time, until its stop.
// While open gives none, each minute asks it again: a token may come later (MS1.6).
func Queuer(open func(top string) (issues.Host, string, bool)) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		p, err := h.Port(ModuleName)
		if err != nil {
			return func() {}
		}
		var (
			mu   sync.Mutex
			busy bool
			f    issues.Host
			repo string
		)
		refresh := func() {
			mu.Lock()
			if busy {
				mu.Unlock()
				return
			}
			busy = true
			at, r := f, repo
			mu.Unlock()
			if at == nil {
				if g, gr, ok := open(top); ok {
					at, r = g, gr
				}
			}
			if at != nil {
				_, _ = Refresh(at, r, p) // a failed read keeps the last value
			}
			mu.Lock()
			busy, f, repo = false, at, r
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
