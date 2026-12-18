package work

import (
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/forge"
	"se/internal/issues"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// partHub is a workspace's hub on the bus b.
type partHub struct{ b *hub.Bus }

func (h partHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h partHub) Close()                             {}

// WQ5.1 Q4, Q5: the queue part writes work/packages at once in an SE project with a GitHub origin and a token; with
// no token (or no project) it writes nothing, so Q stays "?".
//
// T2 of MOD1.9.2: the same through the module host's subjects.
func TestQueuePartNeedsProjectAndToken(t *testing.T) {
	t.Run("in the daemon", func(t *testing.T) { queuePartNeedsProjectAndToken(t, false) })
	t.Run("in the module host", func(t *testing.T) { queuePartNeedsProjectAndToken(t, true) })
}

func queuePartNeedsProjectAndToken(t *testing.T, forwarded bool) {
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
		start := Queuer(func(string) (issues.Host, string, bool) { return forge, "acme/app", w.ok })
		var hb sio.Hub = partHub{b}
		if forwarded {
			fw, end, err := hub.Forwarded("/work/proj", partHub{b})
			if err != nil {
				t.Fatal(err)
			}
			defer end()
			hb = fw
		}
		stop := start("/work/proj", hb)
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

// MS1.6 T2: with no token at the start, the part writes nothing and keeps the finding forge.token.none; a token that
// comes later is found at the next clock/minute, the queue is written and the finding cleared.
func TestQueuePartFindsALaterToken(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 17, 21, 0, 0, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	f := issues.NewFake(c.Now)
	f.Add(issues.Issue{Repo: "acme/app", State: "open", Title: "A Item", Body: "---\nestimate_min: 5\n---\n",
		Labels: []string{"se:package", "se:iter-2", "se:wait-input"}})
	var (
		mu    sync.Mutex
		token bool
		kept  = map[string]msg.Finding{}
	)
	h := hub.Host{
		Finding: func(x msg.Finding) { mu.Lock(); kept[x.ID] = x; mu.Unlock() },
		Clear:   func(id string) { mu.Lock(); delete(kept, id); mu.Unlock() },
	}
	open := func(string) (issues.Host, string, bool) {
		mu.Lock()
		ok := token
		mu.Unlock()
		if !ok {
			tokenFinding(h, nil, forge.NoToken(true))
			return nil, "", false
		}
		tokenFinding(h, f, nil)
		return f, "acme/app", true
	}
	stop := Queuer(open)("/work/proj", partHub{b})
	defer stop()
	p, _ := b.Port("work")
	written := func() bool {
		for guard := time.Now().Add(2 * time.Second); time.Now().Before(guard); time.Sleep(10 * time.Millisecond) {
			if v, _ := p.Read("work/packages"); v.Provided {
				return true
			}
		}
		return false
	}
	if written() {
		t.Fatal("no token: work/packages was written")
	}
	mu.Lock()
	x, ok := kept[forge.NoTokenID]
	mu.Unlock()
	if !ok || x.Severity != "warning" || !strings.Contains(x.Remedy, "GH_TOKEN") || !strings.Contains(x.Remedy, "gh auth login") {
		t.Errorf("no token: findings %v; want %s with its remedy", kept, forge.NoTokenID)
	}
	mu.Lock()
	token = true
	mu.Unlock()
	minute := &msg.State{Type: "state", V: msg.Version("state"), Kind: "clock",
		Values: map[string]any{"minute": "2026-12-17T21:01Z"}}
	cp, err := b.Port("clock")
	if err != nil {
		t.Fatal(err)
	}
	if err := cp.Write(clock.Name, minute); err != nil {
		t.Fatal(err)
	}
	if !written() {
		t.Error("a later token: work/packages not written after the next minute")
	}
	mu.Lock()
	defer mu.Unlock()
	if _, ok := kept[forge.NoTokenID]; ok {
		t.Error("a later token: the finding is still kept")
	}
}
