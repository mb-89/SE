package part

import (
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
	works func() bool // whether a program works for the project now
	lines chan msg.Message
	words func(msg.Message) ([]msg.Message, error) // the verdict on an ask by its words alone, with no git; nil: none
	late  atomic.Int64                             // nobody asks the owner of the settings before this time, in Unix nanoseconds
}

const (
	judgeTime = 1200 * time.Millisecond // how long a verdict may take while git works: a tool call waits 1.8 s
	wordsTime = 300 * time.Millisecond  // the same for the look at the words alone, after that
	logRoom   = 1000                    // the lines that wait for a log that does not answer; more are lost
	lookWait  = 300 * time.Millisecond  // how long a verdict waits for the owner of the settings
	readWait  = 500 * time.Millisecond  // the same after a start of SE, when no settings are written yet: then the defaults hold
	lateFor   = 5 * time.Second         // how long no verdict asks an owner that did not answer in time
)

// besideOthers gives the port p as others, and its stop; works says whether a program works for the project now.
func besideOthers(p sio.HubPort, works func() bool) (*others, func()) {
	o, done := &others{HubPort: p, works: works, lines: make(chan msg.Message, logRoom)}, make(chan struct{})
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

// Answer answers the name with fn. A tool call waits for a verdict, and git can take longer than it waits: a big repository, a slow disk. That is
// no fault of the sentinel, and to begin again would be as slow. So while a program works for the project and the time is over, the answer
// is that nobody checked the call; a rule that needs only its words refuses it all the same. The look goes on by itself, and what git said counts for the next call. Without such a program
// the text of the call takes the time, and no answer goes out: the hub ends this part, and the caller knows what a late answer to a
// long text means (bridgehead). A hook of Git judges its act by itself then, with the time that it needs.
func (o *others) Answer(name string, fn func(msg.Message) ([]msg.Message, error)) (func(), error) {
	return o.HubPort.Answer(name, func(ask msg.Message) ([]msg.Message, error) {
		var out []msg.Message
		var err, broke error
		done := make(chan struct{})
		go func() { defer close(done); broke = host.Caught(func() { out, err = fn(ask) }) }()
		for wait := judgeTime; ; wait = judgeTime / 20 {
			select {
			case <-done:
				if broke != nil {
					panic(broke) // the hub says which part broke
				}
				return out, err
			case <-clock.Real{}.After(wait):
				if o.works() {
					if v := o.byWords(ask); v != nil {
						return []msg.Message{v}, nil
					}
					return nil, msg.Refuse(errid.SentinelUnanswered, "Git takes too long to say what this call changes",
						"a verdict within "+judgeTime.String(), "nothing, when it stays rare; else look whether the disk is slow, or a virus scanner reads the project")
				}
			}
		}
	})
}

// byWords gives the refusal of the ask that its words alone give; nil: they give none, or not in time.
func (o *others) byWords(ask msg.Message) *msg.Verdict {
	if o.words == nil {
		return nil
	}
	said := make(chan *msg.Verdict, 1)
	host.AtMost(wordsTime, func() {
		_ = host.Caught(func() {
			if out, err := o.words(ask); err == nil && len(out) == 1 {
				if v, ok := out[0].(*msg.Verdict); ok && !v.Allow {
					said <- v
				}
			}
		})
	})
	select {
	case v := <-said:
		return v
	default:
		return nil
	}
}

// unlogged is a port whose lines for the log go nowhere.
type unlogged struct{ sio.HubPort }

func (u unlogged) Call(name string, ask msg.Message) ([]msg.Message, error) {
	if name == sentinel.LogName {
		return nil, nil
	}
	return u.HubPort.Call(name, ask)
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
