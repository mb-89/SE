package hub

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
)

// Part is a part that the program hands the daemon to run beside its modules (AB1.5): SE's local door with the
// routes of its modules. The hub names no part and relies on none (DEC-U88). stop ends the part with the daemon.
type Part func(h Host) (stop func(), err error)

// Host is what the daemon offers a part.
type Host struct {
	// Workspace gives the hub of the workspace whose top folder is top, as the daemon's own connection into its
	// account. A workspace the hub has not seen is registered first, as a client's first call does; false when
	// that fails.
	Workspace func(top string) (sio.Hub, bool)
	// Touch marks a call through the part as activity: the hub does not stop idle under it (AB1.5 H11).
	Touch func()
	// Refuse keeps an error the daemon runs on with, such as a taken port (DEC-U81), in RefusalsFile.
	Refuse func(*msg.Refusal)
	// Session tells the daemon that the harness session id is open (true) or ended (false). While a session is open,
	// the daemon does not stop idle (HUB1.11).
	Session func(id string, open bool)
	// Each runs start for each workspace bus the daemon opens, now and later, before the bus is given out (PS3.7).
	// A part that answers a name in every workspace, such as the sentinel, starts its responder so. The stop that
	// start gives runs when the daemon ends.
	Each func(start func(top string, h sio.Hub) (stop func()))
}

// PartWait is how long a part's call waits for its answer: under the 2 s timeout of a hook (AB1.5 H14).
const PartWait = 1500 * time.Millisecond

// RefusalsFile holds the errors the daemon runs on with, as a JSON list of refusals, in the runtime folder.
const RefusalsFile = "refusals.json"

// partHost is the daemon's side of Host: a bus per workspace, made on first use, and the kept refusals.
type partHost struct {
	write    func(name string, b []byte) error // writes a private file of the runtime folder
	s        *server.Server
	a        *auth
	register func(ask []byte) []byte // the daemon's answer on hub.register
	once     sync.Once
	c        Contracts
	cerr     error
	mu       sync.Mutex
	buses    map[string]*Bus
	refusals []*msg.Refusal
	starts   starts
	sessions sessions
}

// workspace gives the bus of the workspace of top; the contracts are compiled once, at the first use (DEC-U84).
func (p *partHost) workspace(top string) (sio.Hub, bool) {
	if top == "" {
		return nil, false
	}
	ws := Workspace(top)
	p.a.mu.Lock()
	_, known := p.a.book[ws]
	p.a.mu.Unlock()
	if !known {
		ask, _ := json.Marshal(map[string]string{"workspace": ws})
		var r msg.Reply
		if json.Unmarshal(p.register(ask), &r) != nil || r.Refused != nil {
			return nil, false
		}
	}
	p.once.Do(func() { p.c, p.cerr = Embedded() })
	if p.cerr != nil {
		return nil, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if b, ok := p.buses[ws]; ok {
		return keptBus{b}, true
	}
	nc, err := nats.Connect(p.s.ClientURL(), nats.UserInfo(hubUser+accountOf(ws), p.a.admin), nats.Name(hubUser),
		nats.InProcessServer(p.s))
	if err != nil {
		return nil, false
	}
	b, err := NewBus(natsConn{nc: nc}, clock.Real{}, ws, p.c, Options{Wait: PartWait})
	if err != nil {
		nc.Close()
		return nil, false
	}
	p.buses[ws] = b
	p.starts.opened(top, keptBus{b}) // under p.mu: no ask reaches the bus before its starters ran
	return keptBus{b}, true
}

// refuse keeps r and writes the list to RefusalsFile.
func (p *partHost) refuse(r *msg.Refusal) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.refusals = append(p.refusals, r)
	b, _ := json.MarshalIndent(p.refusals, "", "  ")
	_ = p.write(RefusalsFile, b)
}

// close stops the starts and closes the buses of the parts.
func (p *partHost) close() {
	p.starts.stop()
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, b := range p.buses {
		b.Close()
	}
}

// keptBus is a bus that a part may not close: the daemon closes it.
type keptBus struct{ b *Bus }

func (k keptBus) Port(instance string) (sio.HubPort, error) { return k.b.Port(instance) }
func (keptBus) Close()                                      {}

// starts are the starters that parts gave Host.Each (PS3.7): each runs once for every workspace bus the daemon
// opens, before the bus is given out, and its stop runs when the daemon ends.
type starts struct {
	mu    sync.Mutex
	fns   []func(top string, h sio.Hub) func()
	opens []opened
	stops []func()
}

// opened is a workspace bus the daemon opened: its top folder and its hub.
type opened struct {
	top string
	h   sio.Hub
}

// each adds start and runs it for every workspace that is open already.
func (s *starts) each(start func(top string, h sio.Hub) func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fns = append(s.fns, start)
	for _, o := range s.opens {
		s.stops = append(s.stops, start(o.top, o.h))
	}
}

// opened runs every starter for the new workspace bus h of top.
func (s *starts) opened(top string, h sio.Hub) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.opens = append(s.opens, opened{top, h})
	for _, fn := range s.fns {
		s.stops = append(s.stops, fn(top, h))
	}
}

// stop runs the stop of every start, the last first.
func (s *starts) stop() {
	s.mu.Lock()
	stops := s.stops
	s.stops = nil
	s.mu.Unlock()
	for i := len(stops) - 1; i >= 0; i-- {
		if stops[i] != nil {
			stops[i]()
		}
	}
}

// SessionLimit is how long an open session holds the hub with no event of it (HUB1.11): a session that ended with
// no SessionEnd lets the hub go after it.
const SessionLimit = 12 * time.Hour

// sessions are the open sessions of the harness that the parts told the daemon of, each with the time of its last
// event (HUB1.11).
type sessions struct {
	mu   sync.Mutex
	last map[string]time.Time
}

// seen notes an event of the session id at now: open (true) keeps it open, false ends it.
func (s *sessions) seen(id string, open bool, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.last == nil {
		s.last = map[string]time.Time{}
	}
	if !open {
		delete(s.last, id)
		return
	}
	s.last[id] = now
}

// live says whether a session is open at now: one with an event within SessionLimit. Older ones are dropped.
func (s *sessions) live(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, t := range s.last {
		if now.Sub(t) >= SessionLimit {
			delete(s.last, id)
		}
	}
	return len(s.last) > 0
}
