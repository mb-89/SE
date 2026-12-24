package module

import (
	"sync"
	"time"

	sio "se/internal/io/port"
)

// Turn lets callers do one kind of work one after the other, as a lock does. But no caller waits for one that came longer
// ago than a turn may last: a program that never ends then costs the caller that started it, and not each one after it.
// So the work must stay right when two callers do it at once.
type Turn struct {
	mu   sync.Mutex
	last *turn
}

// turn is the turn of one caller.
type turn struct {
	came  time.Time
	ended chan struct{}
}

// Take waits until the caller before has ended its turn, or came longer ago than long. end ends the turn of this one.
func (t *Turn) Take(c sio.Clock, long time.Duration) (end func()) {
	t.mu.Lock()
	before, mine := t.last, &turn{came: c.Now(), ended: make(chan struct{})}
	t.last = mine
	t.mu.Unlock()
	if before != nil {
		select {
		case <-before.ended:
		case <-c.After(before.came.Add(long).Sub(c.Now())):
		}
	}
	return func() { close(mine.ended) }
}
