package main

import (
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/issues"
	"se/internal/testkit/fakehub"
)

// WQ5.1 Q4, Q5: the queue part writes work/packages at once in an SE project with a GitHub origin and a token; with
// no token (or no project) it writes nothing, so Q stays "?".
func TestQueuePartNeedsProjectAndToken(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 17, 21, 0, 0, 0, time.UTC))
	open := func(t *testing.T) *hub.Bus {
		b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(b.Close)
		return b
	}
	forge := issues.NewFake(c.Now)
	forge.Add(issues.Issue{Repo: "acme/app", State: "open", Title: "A Item", Body: "---\nestimate_min: 5\n---\n",
		Labels: []string{"se:package", "se:iter-2", "se:wait-input"}})
	for _, w := range []struct {
		what string
		ok   bool
		want bool
	}{{"a project with a token", true, true}, {"no token", false, false}} {
		b := open(t)
		start := queuer(func(string) (issues.Host, string, bool) { return forge, "acme/app", w.ok })
		stop := start("/work/proj", busHub{b})
		p, _ := b.Port("work")
		v, _ := p.Read("work/packages")
		for guard := time.Now().Add(2 * time.Second); w.want && !v.Provided && time.Now().Before(guard); {
			time.Sleep(10 * time.Millisecond) // hang guard only: the first refresh runs in its own goroutine
			v, _ = p.Read("work/packages")
		}
		stop()
		if v.Provided != w.want {
			t.Errorf("%s: work/packages written %v; want %v", w.what, v.Provided, w.want)
		}
	}
}
