package part

import (
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module/host"
	"se/internal/msg"
	"se/internal/sentinel"
	"se/internal/settings"
)

// others is the port of the sentinel to the parts in the other programs. One of them can be down or hang, and no verdict waits for it: a
// line for the log goes there beside the verdict, and the settings are those that were written last.
type others struct {
	sio.HubPort
	lines chan msg.Message
	late  atomic.Int64 // nobody asks the owner of the settings before this time, in Unix nanoseconds
	stuck atomic.Int64 // the same for the texts before a call: only an owner that took the ask and hangs is not asked again for lateFor
}

const (
	logRoom  = 1000                   // the lines that wait for a log that does not answer; more are lost
	lookWait = 300 * time.Millisecond // how long a verdict waits for the owner of the settings
	readWait = 500 * time.Millisecond // the same after a start of SE, when no settings are written yet: then the defaults hold
	holdWait = 800 * time.Millisecond // how long a call waits until the texts of the settings files are kept; later nothing goes back
	backWait = time.Second            // how long the end of a call waits for a settings file to go back: the hook has 1.8 s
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
	ok := host.AtMost(lookWait, func() { _ = settings.Look(o.HubPort) })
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

// settings asks the owner of the settings to keep their texts before a call, or to put them back after it.
func (o *others) settings(name string, r *msg.Request) (ms []msg.Message, err error) {
	c, wait := clock.Real{}, holdWait
	if name == settings.PutBackName {
		wait = backWait
	} else if c.Now().UnixNano() < o.stuck.Load() {
		return nil, errLate
	}
	type answer struct {
		ms  []msg.Message
		err error
	}
	got := make(chan answer, 1)
	var took atomic.Bool // the ask reached the owner, or waits for its answer
	took.Store(true)
	ask := func() {
		ms, err := o.HubPort.Call(name, r)
		for end := c.Now().Add(wait); unheard(err) && c.Now().Before(end); { // it starts again after a change of se.yaml
			took.Store(false)
			c.Sleep(20 * time.Millisecond)
			ms, err = o.HubPort.Call(name, r)
		}
		got <- answer{ms, err}
	}
	if !host.AtMost(wait, ask) {
		if took.Load() {
			o.stuck.Store(c.Now().Add(lateFor).UnixNano())
		}
		return nil, errLate
	}
	a := <-got
	return a.ms, a.err
}

// unheard says whether nobody took the ask, so that it is safe to ask again.
func unheard(err error) bool {
	var no *msg.Refusal
	if errors.As(err, &no) {
		return no.ID == errid.HubUnanswered && strings.HasPrefix(no.Cause, "no responder")
	}
	return err != nil && strings.Contains(err.Error(), "no responders")
}

// errLate says that the owner of the settings did not answer in time.
var errLate = errors.New("the owner of the settings does not answer")
