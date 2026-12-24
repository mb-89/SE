package module

import (
	"sync"
	"time"
)

// Queue holds things in their order until somebody takes them: who puts one never waits for a slow taker.
type Queue[T any] struct {
	mu    sync.Mutex
	items []T
	more  chan struct{} // holds a word once a thing came
}

// NewQueue gives an empty queue.
func NewQueue[T any]() *Queue[T] { return &Queue[T]{more: make(chan struct{}, 1)} }

// Put adds x.
func (q *Queue[T]) Put(x T) {
	q.mu.Lock()
	q.items = append(q.items, x)
	q.mu.Unlock()
	select {
	case q.more <- struct{}{}:
	default:
	}
}

// Take gives all that is there, and waits for a first one until limit; nil: for ever. It gives none when limit came first.
func (q *Queue[T]) Take(limit <-chan time.Time) []T {
	for {
		q.mu.Lock()
		items := q.items
		q.items = nil
		q.mu.Unlock()
		if len(items) > 0 {
			return items
		}
		select {
		case <-q.more:
		case <-limit:
			return nil
		}
	}
}
