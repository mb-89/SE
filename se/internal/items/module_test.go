package items

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/watch"
	"se/internal/msg"
)

// The suite of IT1.6: the index runs as its own module, a micro service "items" with the endpoints items/get,
// items/query and items/put. It runs on the fake machine, in memory, with a fake clock.

// recording is a port that records the names it writes (T7).
type recording struct {
	sio.HubPort
	mu     sync.Mutex
	writes []string
}

func (r *recording) Write(name string, ms ...msg.Message) error {
	r.mu.Lock()
	r.writes = append(r.writes, name)
	r.mu.Unlock()
	return r.HubPort.Write(name, ms...)
}

// gate is a store whose first read waits until open is closed: a module start that takes time (T6).
type gate struct {
	Store
	open chan struct{}
}

func (g gate) Read(name string) ([]byte, error) {
	<-g.open
	return g.Store.Read(name)
}

// modRig is a module on the world w, with a watcher on the watch fake and the clock fake.
type modRig struct {
	*world
	m      *Module
	src    *watch.Fake
	clock  *clock.Fake
	armed  chan struct{}
	bursts chan Burst
	asker  sio.HubPort // the port of pages: it calls items/get, items/query and items/put, and reads items/changed
}

func startModule(t *testing.T, w *world, store Store, port sio.HubPort) *modRig {
	t.Helper()
	r := &modRig{world: w, src: watch.NewFake(), clock: clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)),
		armed: make(chan struct{}, 64), bursts: make(chan Burst, 64)}
	var err error
	if r.asker, err = w.bus.Port("pages"); err != nil {
		t.Fatal(err)
	}
	if port == nil {
		port = w.port
	}
	r.m, err = StartModule(ModuleOptions{Port: port, Tree: w.tree, Store: store, Root: "/r", Session: "s-41",
		Source: r.src, Clock: r.clock, OnBurst: func(b Burst) { r.bursts <- b }, armed: r.armed})
	if err != nil {
		t.Fatalf("StartModule: %v", err)
	}
	t.Cleanup(r.m.Close)
	return r
}

// ready waits for the module's start; it fails after five seconds of real time.
func (r *modRig) ready() Stats {
	r.t.Helper()
	select {
	case <-r.m.Ready():
	case <-time.After(5 * time.Second):
		r.t.Fatal("the module did not start")
	}
	s, err := r.m.Stats()
	if err != nil {
		r.t.Fatalf("the start: %v", err)
	}
	return s
}

func (r *modRig) ask(name string, args map[string]any) ([]msg.Message, error) {
	return r.asker.Call(name, &msg.Request{Kind: name, Args: args, Actor: "agent", Session: "s-41"})
}

func (r *modRig) query(filter string) []string {
	r.t.Helper()
	out, err := r.ask(QueryName, map[string]any{"template": "requirement", "filter": filter})
	if err != nil {
		r.t.Fatalf("items/query: %v", err)
	}
	var paths []string
	for _, m := range out {
		paths = append(paths, m.(*msg.Item).Path)
	}
	return paths
}

// burst moves the clock over the window and gives the burst.
func (r *modRig) burst() Burst {
	r.t.Helper()
	select {
	case <-r.armed:
	case <-time.After(time.Second):
		r.t.Fatal("the watcher armed no timer for the event")
	}
	r.clock.Advance(Window)
	select {
	case b := <-r.bursts:
		return b
	case <-time.After(5 * time.Second):
		r.t.Fatal("no burst after the window")
		return Burst{}
	}
}

// req gives a requirement with its kind in the front matter.
func req(id, title, kind string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\ntemplate: requirement\nkind: " + kind + "\n---\n# " + id + "\n"
}

func threeItems(w *world) {
	w.seed("docs/requirements/F1.md", req("F1", "Cold start", "Interface"))
	w.seed("docs/requirements/F2.md", req("F2", "Warm start", "Function"))
	w.seed("docs/requirements/F3.md", req("F3", "Shutdown", "Interface"))
	w.commit()
}

// T1 (card): a restart reconciles from the saved index.
func TestModuleRestartReconciles(t *testing.T) {
	w := newWorld(t)
	threeItems(w)
	first := startModule(t, w, w.store, nil)
	if s := first.ready(); !s.Rebuilt || s.Items != 3 {
		t.Fatalf("the first start: %+v; want a build of 3 items", s)
	}
	first.m.Close()
	w.seed("docs/requirements/F2.md", req("F2", "Warm start", "Interface"))
	second := startModule(t, w, w.store, nil)
	if s := second.ready(); s.Rebuilt || s.Read != 1 || s.Items != 3 {
		t.Fatalf("the restart: %+v; want a reconcile that reads 1 file", s)
	}
}

// T2 (card): a watcher of items/changed sees an item change once.
func TestModuleWatcherSeesAChangeOnce(t *testing.T) {
	w := newWorld(t)
	threeItems(w)
	r := startModule(t, w, w.store, nil)
	r.ready()
	var mu sync.Mutex
	var seen []string
	stop, err := r.asker.Watch(ChangedName, func(v sio.Value) {
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, itemPaths(v)...)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	w.seed("docs/requirements/F1.md", req("F1", "Cold start", "Function"))
	r.src.Write("docs/requirements/F1.md")
	r.burst()
	r.src.Write("docs/requirements/F1.md") // the same bytes: no change
	r.burst()
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(seen, []string{"docs/requirements/F1.md"}) {
		t.Fatalf("items/changed gave %v; want F1 once", seen)
	}
}

// T3: a repeated query comes from the cache.
func TestModuleQueryCache(t *testing.T) {
	w := newWorld(t)
	threeItems(w)
	r := startModule(t, w, w.store, nil)
	r.ready()
	a, b := r.query("kind: Interface"), r.query("kind: Interface")
	if !slices.Equal(a, []string{"docs/requirements/F1.md", "docs/requirements/F3.md"}) || !slices.Equal(a, b) {
		t.Fatalf("the queries: %v %v; want F1 and F3 twice", a, b)
	}
	if n := r.m.computed(); n != 1 {
		t.Fatalf("%d queries computed; want 1", n)
	}
}

// T4: a change empties the cache: the next query is computed again and sees the change.
func TestModuleChangeEmptiesCache(t *testing.T) {
	w := newWorld(t)
	threeItems(w)
	r := startModule(t, w, w.store, nil)
	r.ready()
	r.query("kind: Interface")
	w.seed("docs/requirements/F2.md", req("F2", "Warm start", "Interface"))
	r.src.Write("docs/requirements/F2.md")
	r.burst()
	got := r.query("kind: Interface")
	if len(got) != 3 || r.m.computed() != 2 {
		t.Fatalf("after the edit: %v, %d computed; want 3 items and a second compute", got, r.m.computed())
	}
}

// T5: the module answers as one micro service items with its three endpoints (HUB1.6).
func TestModuleIsAService(t *testing.T) {
	w := newWorld(t)
	r := startModule(t, w, w.store, nil)
	r.ready()
	svcs, err := w.bus.Services()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(svcs, func(s hub.Service) bool { return s.Instance == "items" })
	if i < 0 || !slices.Equal(svcs[i].Endpoints, []string{GetName, PutName, QueryName}) {
		t.Fatalf("services %+v; want items with items/get, items/put and items/query", svcs)
	}
}

// T6: a request during the start gets "starting" at once.
func TestModuleStartingAnswer(t *testing.T) {
	w := newWorld(t)
	threeItems(w)
	g := gate{Store: w.store, open: make(chan struct{})}
	r := startModule(t, w, g, nil)
	_, err := r.ask(GetName, map[string]any{"path": "docs/requirements/F1.md"})
	if err == nil || !strings.Contains(err.Error(), "starting") {
		t.Fatalf("during the start: %v; want the refusal starting", err)
	}
	close(g.open)
	r.ready()
	if out, err := r.ask(GetName, map[string]any{"path": "docs/requirements/F1.md"}); err != nil || len(out) != 1 {
		t.Fatalf("after the start: %v %v", out, err)
	}
}

// T7: no index on the hub: the module writes only items/changed and findings/items.
func TestModuleKeepsTheIndexPrivate(t *testing.T) {
	w := newWorld(t)
	threeItems(w)
	rec := &recording{HubPort: w.port}
	r := startModule(t, w, w.store, rec)
	r.ready()
	rec.mu.Lock()
	defer rec.mu.Unlock()
	for _, n := range rec.writes {
		if n != ChangedName && n != FindingsName {
			t.Errorf("the module wrote %s on the hub", n)
		}
	}
}
