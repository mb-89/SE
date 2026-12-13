package clock

import (
	"sync"
	"time"

	sio "se/internal/io"
)

// Writer is the element instance clock (CL1): it writes clock/minute at its start and each time the minute turns.
// It reads the time only through sio.Clock, so the fake clock drives it in a test.
type Writer struct {
	c     sio.Clock
	port  sio.HubPort
	ready func(minute string) // a test hook: called each time the writer waits again
	stop  chan struct{}
	done  chan struct{}
	once  sync.Once

	mu   sync.Mutex
	last string
	err  error
}

// Start writes the minute of c on port at once, then again each time the minute turns, until Stop. An error of the
// first write is returned; a later one is kept for Err and the writer tries again at the next turn.
func Start(c sio.Clock, port sio.HubPort) (*Writer, error) { return start(c, port, nil) }

// start is Start with the hook ready.
func start(c sio.Clock, port sio.HubPort, ready func(minute string)) (*Writer, error) {
	w := &Writer{c: c, port: port, ready: ready, stop: make(chan struct{}), done: make(chan struct{})}
	now := c.Now()
	if err := w.write(now); err != nil {
		return nil, err
	}
	go w.run(now)
	return w, nil
}

// write writes the minute of now when it differs from the last write.
func (w *Writer) write(now time.Time) error {
	m := Message(now)
	minute := m.Values["minute"].(string)
	w.mu.Lock()
	defer w.mu.Unlock()
	if minute == w.last {
		return nil
	}
	if err := w.port.Write(Name, m); err != nil {
		w.err = err
		return err
	}
	w.last, w.err = minute, nil
	return nil
}

// run waits for each turn of the minute and writes it. The wait is set up before the hook runs, so a test that
// moves the fake clock after the hook always wakes the writer.
func (w *Writer) run(now time.Time) {
	defer close(w.done)
	for {
		next := now.Truncate(time.Minute).Add(time.Minute)
		wake := w.c.After(next.Sub(now))
		if w.ready != nil {
			w.mu.Lock()
			last := w.last
			w.mu.Unlock()
			w.ready(last)
		}
		select {
		case <-w.stop:
			return
		case <-wake:
		}
		now = w.c.Now()
		_ = w.write(now) // kept for Err; the next turn tries again
	}
}

// Err gives the error of the last write, or nil.
func (w *Writer) Err() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.err
}

// Stop ends the writes and waits for the writer to end. The last value stays with the port.
func (w *Writer) Stop() {
	w.once.Do(func() { close(w.stop) })
	<-w.done
}
