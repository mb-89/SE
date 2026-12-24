package part

import (
	"sync/atomic"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/sentinel"
	"se/internal/settings/effective"
)

// others is the port of the sentinel to the parts in the other programs. One of them can be down or hang, and no verdict waits for it: a
// line for the log goes there beside the verdict, and the settings are those that were written last.
type others struct {
	sio.HubPort
	lines chan msg.Message
	late  atomic.Int64 // nobody asks the owner of the settings before this time, in Unix nanoseconds
}

const (
	logRoom  = 1000                   // the lines that wait for a log that does not answer; more are lost
	lookWait = 300 * time.Millisecond // how long a verdict waits for the owner of the settings
	readWait = 500 * time.Millisecond // the same after a start of SE, when no settings are written yet: then the defaults hold
	lateFor  = 5 * time.Second        // how long no verdict asks an owner that did not answer in time
)

// besideOthers gives the port p as others, and its stop.
func besideOthers(p sio.HubPort) (*others, func()) {
	o, done := &others{HubPort: p, lines: make(chan msg.Message, logRoom)}, make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			case l := <-o.lines:
				_, _ = p.Call(sentinel.LogName, l)
			}
		}
	}()
	return o, func() { close(done) }
}

// Call sends a line of the log to the queue, and every other ask as it is.
func (o *others) Call(name string, ask msg.Message) ([]msg.Message, error) {
	if name != sentinel.LogName {
		return o.HubPort.Call(name, ask)
	}
	select {
	case o.lines <- ask:
	default:
	}
	return nil, nil
}

// look asks the owner of the settings to look at the files before a verdict. After a start of SE no settings are written yet: a rule that
// the person made stricter would count as its default, so the verdict waits for them.
func (o *others) look() error {
	c := clock.Real{}
	from := c.Now()
	if from.UnixNano() < o.late.Load() {
		return nil
	}
	ok := module.AtMost(lookWait, func() { _ = effective.Look(o.HubPort) })
	for {
		if v, err := o.Read(sentinel.SettingsName); err == nil && v.Provided {
			break
		}
		if ok = c.Now().Sub(from) < readWait; !ok {
			break
		}
		c.Sleep(20 * time.Millisecond)
	}
	if !ok {
		o.late.Store(c.Now().Add(lateFor).UnixNano())
	}
	return nil
}
