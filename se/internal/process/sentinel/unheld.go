package sentinel

import (
	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/msg"
)

// logRoom is how many lines wait for a log that does not answer. More are lost: a verdict never waits for its line.
const logRoom = 1000

// unheld is the port of the guard. The log runs in another program, which may be down or hang: a line for it goes there beside
// the verdict, one after the other.
type unheld struct {
	sio.HubPort
	lines chan msg.Message
}

// holdNothing gives p as unheld, and its stop.
func holdNothing(p sio.HubPort) (unheld, func()) {
	u := unheld{p, make(chan msg.Message, logRoom)}
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			case l := <-u.lines:
				_, _ = p.Call(guard.LogName, l)
			}
		}
	}()
	return u, func() { close(done) }
}

// Call sends a line of the log to the queue, and every other ask as it is.
func (u unheld) Call(name string, ask msg.Message) ([]msg.Message, error) {
	if name != guard.LogName {
		return u.HubPort.Call(name, ask)
	}
	select {
	case u.lines <- ask:
	default:
	}
	return nil, nil
}
