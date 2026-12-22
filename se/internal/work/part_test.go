package work

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	forgedoor "se/internal/io/forge"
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
		start := Queuer(func(string) Source {
			if !w.ok {
				return Source{Project: true, NoToken: forgedoor.NoToken(true)}
			}
			return Source{Project: true, Host: forge, Repo: "acme/app"}
		})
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

// MS1.6 T2 and WQ5.2 T2: with no token at the start, the part writes no queue, and findings/work holds
// work.forge.no-token with its remedy; a token that comes later is found at the next clock/minute, the queue is
// written and the finding is gone.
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
	)
	open := func(string) Source {
		mu.Lock()
		defer mu.Unlock()
		if !token {
			return Source{Project: true, NoToken: forgedoor.NoToken(true)}
		}
		return Source{Project: true, Host: f, Repo: "acme/app"}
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
	fs := ids(t, p)
	if x, ok := fs[RuleNoToken]; !ok || x.Severity != "warning" || !strings.Contains(x.Remedy, "GH_TOKEN") ||
		!strings.Contains(x.Remedy, "gh auth login") {
		t.Errorf("no token: findings/work %v; want %s with its remedy", fs, RuleNoToken)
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
	fs = ids(t, p)
	for guard := time.Now().Add(2 * time.Second); len(fs) != 0 && time.Now().Before(guard); fs = ids(t, p) { // written after the packages
		time.Sleep(10 * time.Millisecond)
	}
	if len(fs) != 0 {
		t.Errorf("a later token: findings/work %v; want none", fs)
	}
}

// WQ5.2 T1: a waiting item with two state labels gives work.item.problem with its remedy; once it keeps one label,
// the finding is gone.
func TestItemProblemIsAFinding(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 17, 21, 0, 0, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	f := issues.NewFake(c.Now)
	n := f.Add(issues.Issue{Repo: "acme/app", State: "open", Title: "WP-12 Item", Body: "---\nestimate_min: 5\n---\n",
		Labels: []string{"se:package", "se:iter-2", "se:wait-input", "se:wait-output"}})
	stop := Queuer(func(string) Source { return Source{Project: true, Host: f, Repo: "acme/app"} })("/work/proj", partHub{b})
	defer stop()
	p, _ := b.Port("work")
	id := RuleItemProblem + "@WP-12"
	var fs map[string]msg.Finding
	for guard := time.Now().Add(2 * time.Second); time.Now().Before(guard); time.Sleep(10 * time.Millisecond) {
		if fs = ids(t, p); len(fs) > 0 {
			break
		}
	}
	if x, ok := fs[id]; !ok || x.Rule != RuleItemProblem || x.Severity != "warning" ||
		!strings.Contains(x.Cause, "two state labels") || !strings.Contains(x.Remedy, "keep one state label on acme/app#") {
		t.Fatalf("findings/work %v; want %s with its remedy", fs, id)
	}
	f.Edit("acme/app", n.Number, func(i *issues.Issue) {
		i.Labels = slices.DeleteFunc(i.Labels, func(l string) bool { return l == "se:wait-output" })
	})
	minute := &msg.State{Type: "state", V: msg.Version("state"), Kind: "clock",
		Values: map[string]any{"minute": "2026-12-17T21:01Z"}}
	cp, _ := b.Port("clock")
	if err := cp.Write(clock.Name, minute); err != nil {
		t.Fatal(err)
	}
	for guard := time.Now().Add(2 * time.Second); time.Now().Before(guard); time.Sleep(10 * time.Millisecond) {
		if fs = ids(t, p); len(fs) == 0 {
			return
		}
	}
	t.Errorf("one state label: findings/work %v; want none", fs)
}

// ids reads findings/work by ID; it fails the test when no value was written.
func ids(t *testing.T, p sio.HubPort) map[string]msg.Finding {
	t.Helper()
	v, err := p.Read(FindingsName)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]msg.Finding{}
	for _, m := range v.Messages {
		if x, ok := m.(*msg.Finding); ok {
			out[x.ID] = *x
		}
	}
	return out
}

// limitedHost refuses its first list for the rate limit, and counts the lists.
type limitedHost struct {
	issues.Host
	lists chan int
	n     int
}

func (h *limitedHost) List(repo string, labels []string) ([]issues.Issue, error) {
	h.n++
	h.lists <- h.n
	if h.n == 1 {
		return nil, &issues.RateLimited{Wait: 2*time.Minute + time.Second}
	}
	return h.Host.List(repo, labels)
}

// A forge that refuses for its rate limit is asked again only after the time that it named: here two minutes.
func TestQueuePartWaitsOutTheRateLimit(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 17, 21, 0, 0, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	h := &limitedHost{Host: issues.NewFake(c.Now), lists: make(chan int, 9)}
	defer Queuer(func(string) Source { return Source{Project: true, Host: h, Repo: "acme/app"} })("/work/proj", partHub{b})()
	asked := func(wait time.Duration) bool {
		select {
		case <-h.lists:
			return true
		case <-time.After(wait):
			return false
		}
	}
	if !asked(5 * time.Second) {
		t.Fatal("the part did not ask at its start")
	}
	time.Sleep(50 * time.Millisecond) // the refusal is noted after the list returns
	cp, err := b.Port("clock")
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []bool{false, false, true} {
		m := &msg.State{Type: "state", V: msg.Version("state"), Kind: "clock",
			Values: map[string]any{"minute": time.Date(2026, 12, 17, 21, i+1, 0, 0, time.UTC).Format("2006-01-02T15:04Z")}}
		if err := cp.Write(clock.Name, m); err != nil {
			t.Fatal(err)
		}
		wait := 300 * time.Millisecond
		if want {
			wait = 5 * time.Second
		}
		if got := asked(wait); got != want {
			t.Errorf("minute %d: asked %v; want %v", i+1, got, want)
		}
	}
}
