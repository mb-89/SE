package index

// This file keeps the warm index fresh while SE runs (IT1.2, IT1 D4, Q21.d, Q21.e). A file watcher (the door
// se/internal/io/watch) reports the paths that change. The first event of a burst arms a timer of Window on the
// clock port; when it fires, the burst's Markdown files are read from the working tree, put in the index with one
// derive, and the items that changed are written to items/changed. What changed is kept for files/since (since.go).

import (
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
	"se/internal/items"
	"se/internal/msg"
)

// WatchOptions are what the watcher needs beside the options of the element. With Open set, another watcher door opens a
// minute after one ended or did not open; what changed in between counts.
type WatchOptions struct {
	KeepOptions
	Source sio.Watcher // the file watcher door; nil: no watcher, and each Fresh reads what Git says changed
	// Unopened is why the watcher door did not open, when Source is nil because of it.
	Unopened error
	// Moved, when set, is called when the folder at the path of the tree is another one than the watched one. The index is
	// then of a folder that is gone, and the watcher ends.
	Moved func()
	// Reporter, when set, reports the findings of the index at start and after each burst that changed it (IT1.5), or that
	// changed what they rest on (templatesRestOn).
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
	told string            // the mark that files/changed holds
	stop chan struct{}
	done chan struct{}
	once sync.Once

	untold   bool        // the last write of the findings failed; flushing holds it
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
	w := &Watcher{x: x, o: o, c: &client{o: o.Options},
		src: o.Source, seen: map[string]string{}, waits: map[uint64]chan error{}, stop: make(chan struct{}), done: make(chan struct{})}
	x.mu.RLock()
	for p, e := range x.entries {
		w.seen[p] = e.Hash
	}
	x.mu.RUnlock()
	if err := o.Port.Write(items.ChangedName); err != nil {
		return nil, fmt.Errorf("items: write %s: %w", items.ChangedName, err)
	}
	if o.Reporter != nil {
		w.untold = errors.Join(o.Reporter.Unwatched(o.Unopened), o.Reporter.Index(x)) != nil // the index is there without them, and the next burst tells them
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
// the index is then the answer that a read of the files gives. While a part of the files is not watched, that takes a read of
// all that Git says changed, at each ask: nothing cheaper tells whether a file there changed, and an old answer would look new.
// So the asks that come while such a read runs share the next one, and no ask gets a read that began before it.
func (w *Watcher) Fresh() error {
	w.marks.Lock()
	src := w.src
	w.last++
	n, got := w.last, make(chan error, 1)
	w.waits[n] = got
	w.marks.Unlock()
	defer func() {
		w.marks.Lock()
		delete(w.waits, n)
		w.marks.Unlock()
	}()
	if src != nil {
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
		delete(w.waits, n) // the system can tell of a mark twice, and nobody takes the second word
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
		ended := src != nil && w.follow(src)
		if w.o.Open == nil {
			return
		}
		if ended && w.o.Moved != nil && !src.Here() {
			w.moved.Store(true)
		}
		w.use(nil)
		if src != nil {
			_ = src.Close()
		}
		if w.moved.Load() && w.o.Moved != nil {
			go w.o.Moved()
			return
		}
		select {
		case <-w.stop:
			return
		case <-w.o.Clock.After(openWait):
		}
		var err error
		if src, err = opened(w.o.Open); err != nil {
			w.unwatched(err)
		}
		w.use(src)
		if b := w.flush(nil, true, false); w.o.OnBurst != nil {
			w.o.OnBurst(b)
		}
	}
}

// opened gives the watcher door that open opens; nil and why when it does not open.
func opened(open func() (sio.Watcher, error)) (sio.Watcher, error) {
	src, err := open()
	if err != nil {
		return nil, err
	}
	return src, nil
}

// unwatched reports why the files are not watched, or not all of them; nil: they are.
func (w *Watcher) unwatched(why error) {
	if w.o.Reporter == nil {
		return
	}
	if err := w.o.Reporter.Unwatched(why); err != nil {
		w.flushing.Lock()
		w.untold = true // the next burst tells it
		w.flushing.Unlock()
	}
}

// use makes src the watcher door in use.
func (w *Watcher) use(src sio.Watcher) {
	w.marks.Lock()
	defer w.marks.Unlock()
	w.src = src
}

// follow takes the changes of src in until Close, or until src ends: then it says so.
func (w *Watcher) follow(source sio.Watcher) (ended bool) {
	pending, lost, failed := map[string]bool{}, false, false
	came := false // a change came since the last burst, armed or not
	var timer <-chan time.Time
	arm := func(d time.Duration) {
		timer = w.o.Clock.After(d)
		if w.o.armed != nil {
			w.o.armed <- struct{}{}
		}
	}
	flush := func(waited bool) error {
		if timer == nil && !came { // nothing came since the last burst
			return nil
		}
		b := w.flush(pending, lost, waited)
		// No later event tells what a burst with an error missed: the next one reads all that differs. It comes in a minute at
		// the latest, once; a door that keeps failing gets no more asks than the files change.
		again := b.Err != nil && !failed
		pending, lost, failed, came, timer = map[string]bool{}, b.Err != nil, b.Err != nil, false, nil
		if again {
			arm(openWait)
		}
		if w.o.OnBurst != nil {
			w.o.OnBurst(b)
		}
		return b.Err
	}
	var marks []uint64 // the marks that came with the burst
	var blind error    // why a part of the files is not watched, since the last mark
	add := func(c sio.Change) {
		if c.Mark > 0 {
			marks = append(marks, c.Mark)
			return
		}
		came = true
		if c.Lost {
			lost = true
			if u, ok := errors.AsType[*sio.Unwatched](c.Err); ok {
				blind = u
			}
		} else {
			pending[c.Path] = true
		}
	}
	src := source.Changes()
	// end ends the burst with the events that are queued now, and tells each Fresh whose mark came with it.
	end := func() {
		for more := true; more; {
			select {
			case c, ok := <-src:
				if more = ok; ok {
					add(c)
				}
			default:
				more = false
			}
		}
		err := flush(len(marks) > 0)
		if len(marks) > 0 { // the watcher says before each mark what it does not follow
			w.unwatched(blind)
			blind = nil
		}
		for _, n := range marks {
			w.reached(n, err)
		}
		marks = nil
	}
	for {
		select {
		case <-w.stop:
			return false
		case c, ok := <-src:
			if !ok {
				return true
			}
			add(c)
			if c.Mark > 0 { // a Fresh waits: the burst ends now
				end()
				continue
			}
			if timer == nil || failed {
				failed = false
				arm(items.Window)
			}
		case <-timer:
			end()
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
	take := func(p string, named bool) {
		switch {
		case strings.HasPrefix(p, ".git/"):
		case markdown(p):
			paths[p] = true
		default:
			others = append(others, p)
			if named && follow(p) {
				also[p] = true
			}
		}
	}
	for p := range pending {
		take(p, true)
	}
	w.x.mu.RLock()
	base := w.x.base
	working := slices.Collect(maps.Keys(w.x.working))
	known := slices.Collect(maps.Keys(w.x.journal.paths))
	w.x.mu.RUnlock()
	// The paths that differ from the base, and those at the base: each is asked once per burst at most.
	moved := sync.OnceValue(func() map[string]bool { return w.c.pathSet("changed", at(base), fail) })
	atBase := sync.OnceValue(func() map[string]bool {
		if base == "" { // the first commit can come with the file in one burst, or there is none yet
			return w.c.pathSet("files", at(base), func(error) {})
		}
		return w.c.pathSet("files", base, fail)
	})
	if lost {
		b.Rescan = true
		for p := range moved() {
			take(p, true)
		}
		for _, p := range append(working, known...) {
			take(p, false)
		}
		for p := range w.seen { // a file that is as in the base again is in no list of Git
			if !markdown(p) {
				also[p] = true
			}
		}
	}

	var apply []Entry
	var news []msg.Message
	for _, p := range slices.Sorted(maps.Keys(paths)) {
		data, err := tree.Read(p)
		was, known := w.x.Get(p)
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
		if !known && !moved()[p] && !atBase()[p] {
			continue // Git ignores it: it is no item
		}
		e := items.Parse(p, data)
		if was.Hash != e.Hash {
			apply = append(apply, e)
		}
		if w.seen[p] != e.Hash {
			w.seen[p] = e.Hash
			b.Changed = append(b.Changed, p)
			news = append(news, answer(e)) // a file with no template is an item too (IT3.2)
		}
	}
	for _, p := range slices.Sorted(maps.Keys(also)) {
		data, err := tree.Read(p) // a file that is gone has the hash of no bytes
		at := items.HashOf(data)
		if err == nil && w.seen[p] == at {
			continue
		}
		if w.seen[p] = at; err != nil {
			delete(w.seen, p) // its next text is a change, an empty one too
		}
		news = append(news, &msg.Item{Path: p, Hash: at, Fields: map[string]any{}})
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
		news = append(news, w.shown(&b, was)...)
	}
	if w.o.Reporter != nil && (w.untold || len(apply) > 0 || len(b.Gone) > 0 || slices.ContainsFunc(others, templatesRestOn)) {
		err := w.o.Reporter.Index(w.x)
		if w.untold = err != nil; w.untold {
			fail(fmt.Errorf("items: write %s: %w", items.FindingsName, err))
		}
	}
	if len(news) > 0 {
		if err := w.o.Port.Write(items.ChangedName, news...); err != nil {
			fail(fmt.Errorf("items: write %s: %w", items.ChangedName, err))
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
	if err := w.o.Port.Write(items.FilesName, &msg.State{Kind: "files", Values: map[string]any{items.FieldMark: mark}}); err != nil {
		return fmt.Errorf("items: write %s: %w", items.FilesName, err)
	}
	w.told = mark
	return nil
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
