package effective

import (
	"errors"
	"sync"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
)

// Look asks the owner of the settings over the port p to look at the settings files: an edit of a moment ago holds then.
// With no owner the settings stay as they were written last, and a reader of them says that nobody writes them.
func Look(p sio.HubPort) error {
	_, err := p.Call(settings.GetName, &msg.Request{Kind: settings.GetName, Args: map[string]any{"query": "project.name"}, Actor: "agent"})
	var r *msg.Refusal
	if errors.As(err, &r) && r.ID == errid.HubUnanswered {
		return nil
	}
	return err
}

// lookEvery is how long a look at the settings holds for the calls that come after it. It is shorter than the time in
// which the index tells of a changed file (items.Window), and longer than the calls of one command are apart.
const lookEvery = 100 * time.Millisecond

// Fresh gives the hub h on which each command sees the settings as their files hold them now: before a call, and before a
// read of settings/effective, the module by asks the owner of the settings for a look. The owner hears of a hand edit a
// moment after it, and se check can come sooner.
func Fresh(h sio.Hub, by string, c sio.Clock) sio.Hub { return &fresh{Hub: h, by: by, clock: c} }

type fresh struct {
	sio.Hub
	by    string
	clock sio.Clock
	mu    sync.Mutex
	at    time.Time // of the last look
}

// Port gives the port of the instance. Its calls and its reads look first.
func (f *fresh) Port(instance string) (sio.HubPort, error) {
	p, err := f.Hub.Port(instance)
	if err != nil {
		return nil, err
	}
	return freshPort{p, f}, nil
}

// look asks the owner for a look.
func (f *fresh) look() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.at.IsZero() && f.clock.Now().Sub(f.at) < lookEvery {
		return
	}
	if p, err := f.Hub.Port(f.by); err == nil {
		_ = Look(p)
	}
	f.at = f.clock.Now() // from its end: where a look is slow, not each file of a check waits for one
}

type freshPort struct {
	sio.HubPort
	f *fresh
}

func (p freshPort) Call(name string, ask msg.Message) ([]msg.Message, error) {
	if name != settings.GetName && name != settings.SetName && name != settings.ResetName { // the owner answers these, and looks itself
		p.f.look()
	}
	return p.HubPort.Call(name, ask)
}

func (p freshPort) Read(name string, groups ...string) (sio.Value, error) {
	if name == settings.Name {
		p.f.look()
	}
	return p.HubPort.Read(name, groups...)
}
