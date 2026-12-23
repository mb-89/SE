package items

// This file keeps the warm index fresh while SE runs (IT1.2, IT1 D4, Q21.d, Q21.e). A file watcher (the door
// se/internal/io/watch) reports the paths that change. The first event of a burst arms a timer of Window on the
// clock port; when it fires, the burst's Markdown files are read from the working tree, put in the index with one
// derive, and the items that changed are written to items/changed. What changed is kept for files/since (since.go).

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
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
	Source  sio.Watcher // the file watcher door; nil: no watcher, and each Fresh reads what Git says changed
	// Open, when set, gives another watcher door a minute after one ended or did not open. What changed in between counts.
	Open func() (sio.Watcher, error)
	// Moved, when set, is called when the folder at the path of the tree is another one than the watched one. The index is
	// then of a folder that is gone, and the watcher ends.
	Moved  func()
	Clock  sio.Clock // the clock port: the timer of a burst
	Window time.Duration
	// Reporter, when set, reports the findings of the index at start and after each burst that changed it (IT1.5), or that
	// changed what they rest on (versionsRestOn).
	Reporter *Reporter
	// Also, when set, says of a file that is no Markdown, or is gone, whether items/changed names it too: a reader
	// follows it.
	Also func(p string) bool
	// Local, when set, says of a path that SE keeps it on this machine only: its change is no change of the project.
	Local func(p string) bool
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
	told string            // the mark that files/changed holds
	stop chan struct{}
	done chan struct{}
	once sync.Once

	moved    atomic.Bool // the folder is another one: what the index holds is not of it
	flushing sync.Mutex  // one flush at a time: the watcher's, or a rescan of Fresh
	marks    sync.Mutex
	src      sio.Watcher           // the watcher door in use; nil while there is none
	last     uint64                // the last mark that Fresh asked for
	waits    map[uint64]chan error // a mark to the Fresh that waits for it
}

// markWait is how long Fresh waits for its mark before it reads what Git says changed.
const markWait = 2 * time.Second

// openWait is how long the index follows no file before it opens the watcher door again.
const openWait = time.Minute

// Watch writes the empty items/changed (no change yet) and starts the watcher on x.
func Watch(x *Index, o WatchOptions) (*Watcher, error) {
	if x == nil || o.Port == nil || o.Tree == nil || o.Clock == nil {
		return nil, errors.New("items: Watch needs an index, a port, the working tree and a clock")
	}
	if o.Session == "" {
		o.Session = "se"
	}
	if o.Window <= 0 {
		o.Window = Window
	}
	w := &Watcher{x: x, o: o, c: &client{o: Options{Port: o.Port, Tree: o.Tree, Session: o.Session}},
		src: o.Source, seen: map[string]string{}, waits: map[uint64]chan error{}, stop: make(chan struct{}), done: make(chan struct{})}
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
	if err := w.tell(); err != nil {
		return nil, err
	}
	if o.Source == nil && o.Open == nil {
		close(w.done)
		return w, nil
	}
	go w.run()
	return w, nil
}

// Fresh returns once the index holds every change of the working tree that was made before the call: an answer from
// the index is then the answer that a read of the files gives.
func (w *Watcher) Fresh() error {
	w.marks.Lock()
	src := w.src
	w.last++
	n, got := w.last, make(chan error, 1)
	w.waits[n] = got
	w.marks.Unlock()
	if src != nil {
		defer func() {
			w.marks.Lock()
			delete(w.waits, n)
			w.marks.Unlock()
		}()
		if src.Mark(n) == nil {
			select {
			case err := <-got:
				return err
			case <-w.done:
			case <-w.o.Clock.After(markWait):
			}
		}
		if !src.Here() { // asked only when the mark did not come: it reads the disk
			w.moved.Store(true)
		}
	}
	return w.flush(nil, true, false).Err
}

// reached ends the wait of the Fresh that asked for the mark n.
func (w *Watcher) reached(n uint64, err error) {
	w.marks.Lock()
	defer w.marks.Unlock()
	if got, ok := w.waits[n]; ok {
		got <- err
	}
}

// Close stops the watcher and waits for its goroutine. It closes the watcher door only with Open set.
func (w *Watcher) Close() {
	w.once.Do(func() { close(w.stop) })
	<-w.done
}

// run follows the files until Close. When the watcher door ends, it opens another one, and reads what Git says changed.
func (w *Watcher) run() {
	defer close(w.done)
	src := w.o.Source
	for {
		if src != nil {
			w.follow(src)
			if w.o.Moved != nil && !w.stopped() && !src.Here() {
				w.moved.Store(true)
				w.use(nil)
				_ = src.Close()
				go w.o.Moved()
				return
			}
		}
		if w.o.Open == nil {
			return
		}
		w.use(nil)
		if src != nil {
			_ = src.Close()
		}
		select {
		case <-w.stop:
			return
		case <-w.o.Clock.After(openWait):
		}
		src = opened(w.o.Open)
		w.use(src)
		if b := w.flush(nil, true, false); w.o.OnBurst != nil {
			w.o.OnBurst(b)
		}
	}
}

// stopped says whether Close was called.
func (w *Watcher) stopped() bool {
	select {
	case <-w.stop:
		return true
	default:
		return false
	}
}

// opened gives the watcher door that open opens; nil when it does not open.
func opened(open func() (sio.Watcher, error)) sio.Watcher {
	if src, err := open(); err == nil {
		return src
	}
	return nil
}

// use makes src the watcher door in use.
func (w *Watcher) use(src sio.Watcher) {
	w.marks.Lock()
	defer w.marks.Unlock()
	w.src = src
}

// follow takes the changes of src in until Close, or until src ends.
func (w *Watcher) follow(source sio.Watcher) {
	pending, lost, failed := map[string]bool{}, false, false
	var timer <-chan time.Time
	arm := func(d time.Duration) {
		timer = w.o.Clock.After(d)
		if w.o.armed != nil {
			w.o.armed <- struct{}{}
		}
	}
	flush := func(waited bool) error {
		if timer == nil { // nothing came since the last burst
			return nil
		}
		b := w.flush(pending, lost, waited)
		// No later event tells what a burst with an error missed: the next one reads all that differs. It comes in a minute at
		// the latest, once; a door that keeps failing gets no more asks than the files change.
		again := b.Err != nil && !failed
		pending, lost, failed, timer = map[string]bool{}, b.Err != nil, b.Err != nil, nil
		if again {
			arm(openWait)
		}
		if w.o.OnBurst != nil {
			w.o.OnBurst(b)
		}
		return b.Err
	}
	var marks []uint64 // the marks that came while a burst was read from the channel
	add := func(c sio.Change) {
		if c.Mark > 0 {
			marks = append(marks, c.Mark)
		} else if c.Lost {
			lost = true
		} else {
			pending[c.Path] = true
		}
	}
	src := source.Changes()
	for {
		select {
		case <-w.stop:
			return
		case c, ok := <-src:
			if !ok {
				return
			}
			if c.Mark > 0 { // a Fresh waits: the burst ends now
				w.reached(c.Mark, flush(true))
				continue
			}
			add(c)
			if timer == nil || failed {
				failed = false
				arm(w.o.Window)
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
			err := flush(len(marks) > 0)
			for _, n := range marks {
				w.reached(n, err)
			}
			marks = nil
		}
	}
}

// flush reads the paths of a burst, puts them in the index with one derive and writes items/changed. waited says that
// somebody waits for it.
func (w *Watcher) flush(pending map[string]bool, lost, waited bool) Burst {
	tree := w.o.Tree
	if waited {
		tree = files.Hurried(tree)
	}
	w.flushing.Lock()
	defer w.flushing.Unlock()
	var b Burst
	fail := func(err error) { b.Err = errors.Join(b.Err, err) }
	paths, also := map[string]bool{}, map[string]bool{}
	follow := func(p string) bool { return w.o.Also != nil && w.o.Also(p) }
	var others []string // the paths that are no Markdown
	for p := range pending {
		if strings.HasPrefix(p, ".git/") {
			continue
		}
		if markdown(p) {
			paths[p] = true
			continue
		}
		others = append(others, p)
		if follow(p) {
			also[p] = true
		}
	}
	w.x.mu.RLock()
	base := w.x.base
	working := slices.Collect(maps.Keys(w.x.working))
	known := slices.Collect(maps.Keys(w.x.journal.paths))
	w.x.mu.RUnlock()
	var moved map[string]bool // the paths that differ from the base; asked once per burst at most
	changedAtBase := func() map[string]bool {
		if moved == nil {
			moved = w.c.pathSet("changed", at(base), fail)
		}
		return moved
	}
	if lost {
		b.Rescan = true
		for p := range changedAtBase() {
			if markdown(p) {
				paths[p] = true
				continue
			}
			others = append(others, p)
			if follow(p) {
				also[p] = true
			}
		}
		for _, p := range append(working, known...) {
			if markdown(p) {
				paths[p] = true
			} else {
				others = append(others, p)
			}
		}
		for p := range w.seen { // a file that is as in the base again is in no list of Git
			if !markdown(p) {
				also[p] = true
			}
		}
	}

	var put []Entry
	var fresh []Entry // paths not in the index: Git decides whether they are items (not ignored)
	for _, p := range slices.Sorted(maps.Keys(paths)) {
		data, err := tree.Read(p)
		_, known := w.x.Get(p)
		if errors.Is(err, sio.ErrNotFound) {
			if known {
				b.Gone = append(b.Gone, p)
			}
			delete(w.seen, p)
			if follow(p) {
				also[p] = true
			}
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
	if len(fresh) > 0 {
		ok := changedAtBase()
		var atBase map[string]bool
		for _, e := range fresh {
			if !ok[e.Path] && atBase == nil {
				said := fail
				if base == "" { // the first commit can come with the file in one burst, or there is none yet
					said = func(error) {}
				}
				atBase = w.c.pathSet("files", at(base), said)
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
	for _, p := range slices.Sorted(maps.Keys(also)) {
		data, err := tree.Read(p) // a file that is gone has the hash of no bytes
		h := sha256.Sum256(data)
		at := hex.EncodeToString(h[:])
		if err == nil && w.seen[p] == at {
			continue
		}
		if w.seen[p] = at; err != nil {
			delete(w.seen, p) // its next text is a change, an empty one too
		}
		items = append(items, &msg.Item{Path: p, Hash: at, Fields: map[string]any{}})
	}
	var was map[string]string // what the items with a value link show, before the burst (IT2.2)
	if len(apply) > 0 || len(b.Gone) > 0 {
		was = w.x.views()
	}
	w.x.apply(apply, b.Gone)
	w.x.mu.Lock()
	w.x.names(others)
	if w.o.Local != nil {
		others = slices.DeleteFunc(others, w.o.Local)
	}
	w.x.journal.moved(slices.Concat(others, b.Changed, b.Gone)...)
	w.x.mu.Unlock()
	if err := w.tell(); err != nil {
		fail(err)
	}
	if was != nil {
		items = append(items, w.shown(&b, was)...)
	}
	if w.o.Reporter != nil && (len(apply) > 0 || len(b.Gone) > 0 || slices.ContainsFunc(others, versionsRestOn)) {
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

// tell writes the mark of the last change to files/changed when it does not name it yet.
func (w *Watcher) tell() error {
	w.x.mu.RLock()
	mark := w.x.journal.mark()
	w.x.mu.RUnlock()
	if mark == w.told {
		return nil
	}
	if err := w.o.Port.Write(FilesName, &msg.State{Kind: "files", Values: map[string]any{FieldMark: mark}}); err != nil {
		return fmt.Errorf("items: write %s: %w", FilesName, err)
	}
	w.told = mark
	return nil
}

// apply puts the entries in the index and takes the gone paths out, as one change. A path from the working tree
// differs from the base until the next re-base. No entry and no path: no change.
func (x *Index) apply(es []Entry, gone []string) {
	if len(es) == 0 && len(gone) == 0 {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	x.gen++
	var both []*Entry // the entries before the change and after it
	for i := range es {
		both = append(both, x.entries[es[i].Path], &es[i])
	}
	for _, p := range gone {
		both = append(both, x.entries[p])
	}
	defer x.idsMoved(both)()
	for i := range es {
		x.put(&es[i])
		x.working[es[i].Path] = true
	}
	for _, p := range gone {
		x.drop(p)
		x.working[p] = true
	}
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
