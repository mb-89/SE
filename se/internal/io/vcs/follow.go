package vcs

import (
	"math"
	"os"
	"sync"
	"sync/atomic"
	"time"

	sio "se/internal/io"
	"se/internal/io/files/filerules"
)

// This file lets the parts of a process use one look at the working tree again. Each look is a start of git, and at the start of a session five
// parts look within a third of a second. The watcher of the files says whether anything changed since the last look.

const (
	// lookLife is how long a look is used again. The watcher does not tell of all that git status sees: a new mode of a file, or
	// an ignore file outside the repository.
	lookLife = 3 * time.Second
	// markLimit is how long a part waits for the watcher: git answers about as fast.
	markLimit = 100 * time.Millisecond
	// firstMark is above each mark of the reader of the watcher.
	firstMark = math.MaxUint32
)

// follower is a watcher whose changes the looks count.
type follower struct {
	sio.Watcher
	local  []string // the paths that no look sees
	out    chan sio.Change
	end    chan struct{}
	once   sync.Once
	events atomic.Uint64
	over   atomic.Bool // no change comes any more

	mu    sync.Mutex
	last  uint64
	waits map[uint64]chan struct{}
}

// Follow gives src, the watcher of r's working tree, for its reader. As long as it runs, the parts of the process that share the
// memory of r use a look at the tree again while src told of no change since.
func (r *Real) Follow(src sio.Watcher) sio.Watcher {
	w := &follower{Watcher: src, local: r.Local, out: make(chan sio.Change, cap(src.Changes())), end: make(chan struct{}), last: firstMark, waits: map[uint64]chan struct{}{}}
	f := r.facts()
	f.mu.Lock()
	f.watch = w
	f.mu.Unlock()
	go w.run()
	return w
}

func (w *follower) run() {
	defer close(w.out)
	defer w.over.Store(true)
	for c := range w.Watcher.Changes() {
		if c.Mark > firstMark {
			w.mu.Lock()
			if came := w.waits[c.Mark]; came != nil {
				delete(w.waits, c.Mark)
				close(came)
			}
			w.mu.Unlock()
			continue
		}
		if c.Mark == 0 && (c.Lost || !filerules.IsLocal(w.local, c.Path) && !filerules.IsTemp(c.Path)) { // the file that a temp file becomes tells of itself
			w.events.Add(1)
		}
		select {
		case w.out <- c:
		case <-w.end:
			return
		}
	}
}

func (w *follower) Changes() <-chan sio.Change { return w.out }

func (w *follower) Close() error {
	w.once.Do(func() { close(w.end) })
	return w.Watcher.Close()
}

// still says whether no change was made since the count was since: it waits until each change of before now has come.
func (w *follower) still(since uint64) bool {
	if w.over.Load() || w.events.Load() != since {
		return false
	}
	w.mu.Lock()
	w.last++
	n, came := w.last, make(chan struct{})
	w.waits[n] = came
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		delete(w.waits, n)
		w.mu.Unlock()
	}()
	if w.Watcher.Mark(n) != nil {
		return false
	}
	late := time.NewTimer(markLimit)
	defer late.Stop()
	select {
	case <-came:
	case <-late.C:
		return false
	}
	return !w.over.Load() && w.events.Load() == since
}

// seenTree is a look and what held when it began.
type seenTree struct {
	tree   tree
	watch  *follower
	events uint64
	index  os.FileInfo
	head   string
	at     time.Time
}

// begin notes what holds now, for a look that starts then; nil: no watcher follows the tree.
func (r *Real) begin(index string) *seenTree {
	f := r.facts()
	f.mu.Lock()
	w := f.watch
	f.mu.Unlock()
	if w == nil || w.over.Load() {
		return nil
	}
	s := &seenTree{watch: w, events: w.events.Load(), at: time.Now()}
	var err, no error
	s.index, err = os.Stat(index)
	if s.head, no = r.tip("HEAD"); err != nil || no != nil {
		return nil
	}
	return s
}

// again gives the last look for what, when it says how the tree is now.
func (r *Real) again(index, what string) (tree, bool) {
	f := r.facts()
	f.mu.Lock()
	s := f.last[what]
	f.mu.Unlock()
	if s == nil || time.Since(s.at) > lookLife || !s.watch.still(s.events) {
		return tree{}, false
	}
	now := r.begin(index)
	if now == nil || now.watch != s.watch || now.head != s.head || !os.SameFile(now.index, s.index) || now.index.Size() != s.index.Size() || !now.index.ModTime().Equal(s.index.ModTime()) {
		return tree{}, false
	}
	return s.tree.clone(), true
}
