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

	sio "se/internal/io"
)

// watches are the watches of a bucket on one connection, by the pattern of their consumer.
type watches struct {
	kv jetstream.KeyValue
	mu sync.Mutex // held while a consumer starts or stops, and while it gives an entry to the queues of its watchers
	on map[string]*consumer
}

// consumer gives the entries put on the keys of one pattern to the watchers of each key.
type consumer struct {
	stop     func()
	watchers map[*watcher]bool
}

// patternOf gives the pattern of the consumer that watches key: every key with no dot, so a watch of a value gets no
// member of a set in groups (groupKey). A key with a dot has a consumer of its own.
func patternOf(key string) string {
	if strings.Contains(key, ".") {
		return key
	}
	return "*"
}

// add gives w the entries put on its key from now on.
func (s *watches) add(w *watcher) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pattern := patternOf(w.key)
	if c := s.on[pattern]; c != nil {
		c.watchers[w] = true
		return nil
	}
	// Its context lives until stop: the consumer uses it again when it resets.
	ctx, cancel := context.WithCancel(context.Background())
	in, err := s.kv.Watch(ctx, pattern, jetstream.UpdatesOnly())
	if err != nil {
		cancel()
		return err
	}
	c := &consumer{stop: func() { _ = in.Stop(); cancel() }, watchers: map[*watcher]bool{w: true}}
	if s.on == nil {
		s.on = map[string]*consumer{}
	}
	s.on[pattern] = c
	go func() {
		for e := range in.Updates() {
			if e != nil {
				s.give(c, e)
			}
		}
		s.end(pattern, c)
	}()
	return nil
}

// drop ends the watch w, and the consumer with its last watch.
func (s *watches) drop(w *watcher) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.end()
	pattern := patternOf(w.key)
	c := s.on[pattern]
	if c == nil || !c.watchers[w] {
		return
	}
	if delete(c.watchers, w); len(c.watchers) == 0 {
		c.stop()
		delete(s.on, pattern)
	}
}

func (s *watches) give(c *consumer, e jetstream.KeyValueEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for w := range c.watchers {
		if w.key == e.Key() {
			w.put(e)
		}
	}
}

// end ends the watches of c, whose connection closed.
func (s *watches) end(pattern string, c *consumer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.on[pattern] == c {
		delete(s.on, pattern)
	}
	for w := range c.watchers {
		w.end()
	}
}

// watcher holds the entries of one watch until its function takes them: a slow one holds no other watch.
type watcher struct {
	key    string
	mu     sync.Mutex
	queue  []jetstream.KeyValueEntry
	more   chan struct{} // holds a word when the queue got an entry or the watch ended
	closed bool
	done   atomic.Uint64 // the revision that the function came back from last, or that the key had at the start
}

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
	w := &watcher{key: key, more: make(chan struct{}, 1)}
	if err := b.watches.add(w); err != nil {
		return nil, closed(err)
	}
	_, start, err := b.Get(key)
	if err != nil && !errors.Is(err, sio.ErrNoKey) {
		b.watches.drop(w)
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
	return func() { b.watches.drop(w) }, nil
}

// fresh says whether a watch delivers an entry: a put whose revision is above start, the revision the key had when
// the watch began (HUB1.13).
func fresh(start, rev uint64, put bool) bool { return put && rev > start }
