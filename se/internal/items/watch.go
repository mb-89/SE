package items

// This file keeps the warm index fresh while SE runs (IT1.2, IT1 D4, Q21.d, Q21.e). A file watcher (the door
// se/internal/io/watch) reports the paths that change. The first event of a burst arms a timer of Window on the
// clock port; when it fires, the burst's Markdown files are read from the working tree, put in the index with one
// derive, and the items that changed are written to items/changed.

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// ChangedName is the value of the items that changed on disk (contracts.cue).
const ChangedName = "items/changed"

// Window is the time from the first event of a burst to its read. It groups an editor's save and a checkout into
// one derive, and leaves the rest of Q21.d's second for the read and the derive.
const Window = 100 * time.Millisecond

// WatchOptions are what the watcher needs.
type WatchOptions struct {
	Port    sio.HubPort // the port of the instance items: vc/read, and the writer of items/changed
	Tree    sio.Files   // the working tree, read only
	Session string      // the session of the asks; "" gives "se"
	Source  sio.Watcher // the file watcher door
	Clock   sio.Clock   // the clock port: the timer of a burst
	Window  time.Duration
	// Reporter, when set, reports the findings of the index at start and after each burst that changed it (IT1.5).
	Reporter *Reporter
	// OnBurst, when set, is called after each burst, in the watcher's goroutine.
	OnBurst func(Burst)

	armed chan<- struct{} // tests: told when a burst's timer is armed
}

// Burst tells what one burst did.
type Burst struct {
	Read    int      // files read from the working tree
	Changed []string // paths whose bytes changed since the watcher last saw them, sorted
	Gone    []string // paths that left the index, sorted
	Shown   []string // items whose file did not change but whose shown values did (IT2.2), sorted
	Rescan  bool     // events were lost: the burst read every path that differs from the base
	Err     error    // a vc/read, read or write that failed; the burst did what it could
}

// Watcher keeps an index fresh. Close stops it.
type Watcher struct {
	x    *Index
	o    WatchOptions
	c    *client
	seen map[string]string // path to the hash the watcher last saw; a put changes the index, not this
	stop chan struct{}
	done chan struct{}
	once sync.Once
}

// Watch writes the empty items/changed (no change yet) and starts the watcher on x.
func Watch(x *Index, o WatchOptions) (*Watcher, error) {
	if x == nil || o.Port == nil || o.Tree == nil || o.Source == nil || o.Clock == nil {
		return nil, errors.New("items: Watch needs an index, a port, the working tree, a watcher and a clock")
	}
	if o.Session == "" {
		o.Session = "se"
	}
	if o.Window <= 0 {
		o.Window = Window
	}
	w := &Watcher{x: x, o: o, c: &client{o: Options{Port: o.Port, Tree: o.Tree, Session: o.Session}},
		seen: map[string]string{}, stop: make(chan struct{}), done: make(chan struct{})}
	x.mu.RLock()
	for p, e := range x.entries {
		w.seen[p] = e.Hash
	}
	x.mu.RUnlock()
	if err := o.Port.Write(ChangedName); err != nil {
		return nil, fmt.Errorf("items: write %s: %w", ChangedName, err)
	}
	if o.Reporter != nil {
		// A failed write is written again after the next burst.
		_ = o.Reporter.Index(x)
	}
	go w.run()
	return w, nil
}

// Close stops the watcher and waits for its goroutine. It does not close the watcher door.
func (w *Watcher) Close() {
	w.once.Do(func() { close(w.stop) })
	<-w.done
}

func (w *Watcher) run() {
	defer close(w.done)
	pending, lost := map[string]bool{}, false
	var timer <-chan time.Time
	add := func(c sio.Change) {
		if c.Lost {
			lost = true
		} else {
			pending[c.Path] = true
		}
	}
	src := w.o.Source.Changes()
	for {
		select {
		case <-w.stop:
			return
		case c, ok := <-src:
			if !ok {
				return
			}
			add(c)
			if timer == nil {
				timer = w.o.Clock.After(w.o.Window)
				if w.o.armed != nil {
					w.o.armed <- struct{}{}
				}
			}
		case <-timer:
			// The events that are queued now belong to this burst.
		drain:
			for {
				select {
				case c, ok := <-src:
					if !ok {
						break drain
					}
					add(c)
				default:
					break drain
				}
			}
			b := w.flush(pending, lost)
			pending, lost, timer = map[string]bool{}, false, nil
			if w.o.OnBurst != nil {
				w.o.OnBurst(b)
			}
		}
	}
}

// flush reads the paths of a burst, puts them in the index with one derive and writes items/changed.
func (w *Watcher) flush(pending map[string]bool, lost bool) Burst {
	var b Burst
	fail := func(err error) { b.Err = errors.Join(b.Err, err) }
	paths := map[string]bool{}
	for p := range pending {
		if markdown(p) && !strings.HasPrefix(p, ".git/") {
			paths[p] = true
		}
	}
	w.x.mu.RLock()
	base := w.x.base
	working := slices.Collect(maps.Keys(w.x.working))
	w.x.mu.RUnlock()
	var moved map[string]bool // the paths that differ from the base; asked once per burst at most
	changedAtBase := func() map[string]bool {
		if moved == nil {
			moved = w.c.pathSet("changed", base, fail)
		}
		return moved
	}
	if lost {
		b.Rescan = true
		if base != "" {
			for p := range changedAtBase() {
				if markdown(p) {
					paths[p] = true
				}
			}
		}
		for _, p := range working {
			paths[p] = true
		}
	}

	var put []Entry
	var fresh []Entry // paths not in the index: Git decides whether they are items (not ignored)
	for _, p := range slices.Sorted(maps.Keys(paths)) {
		data, err := w.o.Tree.Read(p)
		_, known := w.x.Get(p)
		if errors.Is(err, sio.ErrNotFound) {
			if known {
				b.Gone = append(b.Gone, p)
			}
			delete(w.seen, p)
			continue
		}
		if err != nil {
			fail(fmt.Errorf("items: read %s: %w", p, err))
			continue
		}
		b.Read++
		e := parse(p, data)
		if known {
			put = append(put, e)
		} else {
			fresh = append(fresh, e)
		}
	}
	if len(fresh) > 0 && base != "" {
		ok := changedAtBase()
		var atBase map[string]bool
		for _, e := range fresh {
			if !ok[e.Path] && atBase == nil {
				atBase = w.c.pathSet("files", base, fail)
			}
			if ok[e.Path] || atBase[e.Path] {
				put = append(put, e)
			}
		}
	}

	var apply []Entry
	var items []msg.Message
	for _, e := range put {
		if h, ok := w.x.Hash(e.Path); !ok || h != e.Hash {
			apply = append(apply, e)
		}
		if w.seen[e.Path] == e.Hash {
			continue
		}
		w.seen[e.Path] = e.Hash
		b.Changed = append(b.Changed, e.Path)
		items = append(items, answer(e)) // a file with no template is an item too (IT3.2)
	}
	var was map[string]string // what the items with a value link show, before the burst (IT2.2)
	if len(apply) > 0 || len(b.Gone) > 0 {
		was = w.x.views()
	}
	w.x.apply(apply, b.Gone)
	if was != nil {
		items = append(items, w.shown(&b, was)...)
	}
	if w.o.Reporter != nil && (len(apply) > 0 || len(b.Gone) > 0) {
		if err := w.o.Reporter.Index(w.x); err != nil {
			fail(fmt.Errorf("items: write %s: %w", FindingsName, err))
		}
	}
	if len(items) > 0 {
		if err := w.o.Port.Write(ChangedName, items...); err != nil {
			fail(fmt.Errorf("items: write %s: %w", ChangedName, err))
		}
	}
	return b
}

// apply puts the entries in the index and takes the gone paths out, with one derive. A path from the working
// tree differs from the base until the next re-base. No entry and no path: no derive.
func (x *Index) apply(es []Entry, gone []string) {
	if len(es) == 0 && len(gone) == 0 {
		return
	}
	x.mu.Lock()
	for i := range es {
		x.entries[es[i].Path] = &es[i]
		x.working[es[i].Path] = true
	}
	for _, p := range gone {
		delete(x.entries, p)
		x.working[p] = true
	}
	x.mu.Unlock()
	x.derive()
}

// kept is a derived value and the generation of the index it was computed at.
type kept struct {
	gen uint64
	val any
}

// State gives the derived value of key (Q21.e). compute runs when the index changed since the value was kept, or
// when no value is kept; else the kept value comes back. compute reads the index; it must not change it.
func (x *Index) State(key string, compute func() any) any {
	x.mu.RLock()
	gen := x.gen
	k, ok := x.states[key]
	x.mu.RUnlock()
	if ok && k.gen == gen {
		return k.val
	}
	v := compute()
	x.mu.Lock()
	if x.states == nil {
		x.states = map[string]kept{}
	}
	if x.gen == gen { // a change during compute: do not keep a value of the old index
		x.states[key] = kept{gen, v}
	}
	x.mu.Unlock()
	return v
}

// generation gives the number of derives so far.
func (x *Index) generation() uint64 {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return x.gen
}

// shown gives the items whose file the burst did not change but whose shown values it did: a value they use, its
// guess mark, or an input of a derived value they use (IT2.2, F63.c). Each goes to items/changed again with its
// derived fields, so that an open page shows the new value. It adds their paths to b.Shown.
func (w *Watcher) shown(b *Burst, was map[string]string) []msg.Message {
	var out []msg.Message
	now := w.x.views()
	for _, p := range slices.Sorted(maps.Keys(now)) {
		if v, ok := was[p]; !ok || v == now[p] || slices.Contains(b.Changed, p) {
			continue
		}
		e, ok := w.x.Get(p)
		if !ok {
			continue
		}
		b.Shown = append(b.Shown, p)
		out = append(out, w.x.derived(e))
	}
	return out
}

// pathSet gives the paths of vc/read op at ref as a set. A failed vc/read goes to fail and gives the empty set.
func (c *client) pathSet(op, ref string, fail func(error)) map[string]bool {
	ps, err := c.list(op, ref)
	if err != nil {
		fail(fmt.Errorf("items: vc/read %s: %w", op, err))
	}
	set := map[string]bool{}
	for _, p := range ps {
		set[p] = true
	}
	return set
}
