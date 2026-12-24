package clock

import (
	"sync"
	"time"

	sio "se/internal/io/port"
)

// Writer is the element instance clock (CL1): it writes clock/minute at its start and each time the minute turns.
// It reads the time only through sio.Clock, so the fake clock drives it in a test.
type Writer struct {
	end  func()
	done chan struct{}
}

// Start writes the minute of c on port at once, then again each time the minute turns, until Stop. An error of the
// first write is returned; after a later one the writer tries again at the next turn.
func Start(c sio.Clock, port sio.HubPort) (*Writer, error) { return start(c, port, nil) }

// start is Start with a test hook: ready is called with the last minute that was written, each time the writer waits again.
func start(c sio.Clock, port sio.HubPort, ready func(minute string)) (*Writer, error) {
	now, last := c.Now(), ""
	write := func() error {
		minute := Minute(now)
		if minute == last {
			return nil
		}
		err := port.Write(Name, Message(now))
		if err == nil {
			last = minute
		}
		return err
	}
	if err := write(); err != nil {
		return nil, err
	}
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			// The wait is set up before the hook runs, so a test that moves the fake clock after the hook always wakes the writer.
			wake := c.After(now.Truncate(time.Minute).Add(time.Minute).Sub(now))
			if ready != nil {
				ready(last)
			}
			select {
			case <-stop:
				return
			case <-wake:
			}
			now = c.Now()
			_ = write() // a failed write: the next turn tries again
		}
	}()
	return &Writer{end: sync.OnceFunc(func() { close(stop) }), done: done}, nil
}

// Stop ends the writes and waits for the writer to end. The last value stays with the port.
func (w *Writer) Stop() {
	w.end()
	<-w.done
}
