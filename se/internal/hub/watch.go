package hub

// The watches of a bucket in JetStream. Each consumer of the hub wakes the hub and its client every 5 s, also when nobody
// writes. A workspace has tens of watches, so all watches of a bucket on one connection share one consumer.

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/nats-io/nats.go/jetstream"

	sio "se/internal/io/port"
)

// watches are the watches of a bucket on one connection, by the pattern of their consumer.
type watches struct {
	kv jetstream.KeyValue
	mu sync.Mutex // held while a consumer starts or stops
	on map[string]*consumer
}

// consumer gives the entries put on the keys of one pattern to the watchers of each key.
type consumer struct {
	stop     func()
	mu       sync.Mutex // held for a moment only
	watchers map[string]map[*watcher]bool
	ended    bool // the connection closed
}

// patternOf gives the pattern of the consumer that watches key: every key with no dot, so a watch of a value gets no
// member of a set in groups (groupKey). A key with a dot has a consumer of its own.
func patternOf(key string) string {
	if strings.Contains(key, ".") {
		return key
	}
	return "*"
}

// add gives w the entries put on key from now on.
func (s *watches) add(key string, w *watcher) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pattern := patternOf(key)
	if c := s.on[pattern]; c != nil && c.add(key, w) {
		return nil
	}
	// Its context lives until stop: the consumer uses it again when it resets.
	ctx, cancel := context.WithCancel(context.Background())
	in, err := s.kv.Watch(ctx, pattern, jetstream.UpdatesOnly())
	if err != nil {
		cancel()
		return err
	}
	c := &consumer{stop: func() { _ = in.Stop(); cancel() }, watchers: map[string]map[*watcher]bool{}}
	c.add(key, w)
	if s.on == nil {
		s.on = map[string]*consumer{}
	}
	s.on[pattern] = c
	go func() {
		for e := range in.Updates() {
			if e != nil {
				c.give(e)
			}
		}
		c.end()
	}()
	return nil
}

// drop ends the watch w of key, and the consumer with its last watch.
func (s *watches) drop(key string, w *watcher) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.end()
	pattern := patternOf(key)
	if c := s.on[pattern]; c != nil && c.drop(key, w) {
		c.stop()
		delete(s.on, pattern)
	}
}

// add says whether c runs still; then w gets the entries put on key.
func (c *consumer) add(key string, w *watcher) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ended {
		return false
	}
	if c.watchers[key] == nil {
		c.watchers[key] = map[*watcher]bool{}
	}
	c.watchers[key][w] = true
	return true
}

// drop takes w away and says whether no watcher is left.
func (c *consumer) drop(key string, w *watcher) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.watchers[key], w)
	if len(c.watchers[key]) == 0 {
		delete(c.watchers, key)
	}
	return len(c.watchers) == 0
}

func (c *consumer) give(e jetstream.KeyValueEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for w := range c.watchers[e.Key()] {
		w.put(e)
	}
}

func (c *consumer) end() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ended = true
	for _, ws := range c.watchers {
		for w := range ws {
			w.end()
		}
	}
}

// watcher holds the entries of one watch until its function takes them: a slow one holds no other watch.
type watcher struct {
	mu     sync.Mutex
	queue  []jetstream.KeyValueEntry
	more   chan struct{} // holds a word when the queue got an entry or the watch ended
	closed bool
	done   atomic.Uint64 // the revision that the function came back from last, or that the key had at the start
}

func newWatcher() *watcher { return &watcher{more: make(chan struct{}, 1)} }

func (w *watcher) tell() {
	select {
	case w.more <- struct{}{}:
	default:
	}
}

func (w *watcher) put(e jetstream.KeyValueEntry) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.queue = append(w.queue, e)
	w.tell()
}

func (w *watcher) end() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closed = true
	w.tell()
}

// take waits for entries and gives them; ok is false once the watch ended.
func (w *watcher) take() (es []jetstream.KeyValueEntry, ok bool) {
	for {
		w.mu.Lock()
		es, w.queue = w.queue, nil
		closed := w.closed
		w.mu.Unlock()
		if closed || len(es) > 0 {
			return es, !closed
		}
		<-w.more
	}
}

// Watch watches key for the puts after the watch began (V7, HUB1.13). The watch takes the updates first, then notes the
// key's revision, and delivers each put of a higher revision. So a write right after Watch returns is never lost, and the
// value from before the watch is not delivered. Puts reach fn in order, from one goroutine; writes close together may
// reach it as one, the last. A delete or a purge does not reach it.
func (b jsBucket) Watch(key string, fn func([]byte)) (func(), error) {
	w := newWatcher()
	if err := b.watches.add(key, w); err != nil {
		return nil, closed(err)
	}
	_, start, err := b.Get(key)
	if err != nil && !errors.Is(err, sio.ErrNoKey) {
		b.watches.drop(key, w)
		return nil, err
	}
	w.done.Store(start)
	go func() {
		for {
			es, ok := w.take()
			if !ok {
				return
			}
			for _, e := range es {
				if fresh(start, e.Revision(), e.Operation() == jetstream.KeyValuePut) {
					fn(e.Value())
				}
				w.done.Store(e.Revision())
			}
		}
	}()
	return func() { b.watches.drop(key, w) }, nil
}

// fresh says whether a watch delivers an entry: a put whose revision is above start, the revision the key had when
// the watch began (HUB1.13).
func fresh(start, rev uint64, put bool) bool { return put && rev > start }
