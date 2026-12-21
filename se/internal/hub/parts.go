package hub

// The parts of the resident (PS3.7, DEC-U46 in one process). Each part has a life: its own bus in each open
// workspace, its starters and their stops. A panic in a request, a watcher or a goroutine of sio.Go, and a responder
// that hangs, end that life only; the part starts again with a new one. What the resident cannot stop: a goroutine
// that a part started with a plain go statement, a fatal error of the Go runtime, and memory that one part uses up.

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
)

// NamedPart is a part with the name that a finding about it shows. The program hands the parts to Serve; the hub
// names none of them (DEC-U88).
type NamedPart struct {
	Name string
	Run  module.Part
}

// PartWait is how long a part's call waits for its answer: under the 2 s timeout of a hook (AB1.5 H14).
const PartWait = 1500 * time.Millisecond

// MachineFindings is the value of the machine's findings in each workspace (HUB1.9): a member of the family
// findings/*, so every reader of findings counts it. The hub writes it through its own port, hubPort.
const MachineFindings = "findings/hub"

// hubPort is the instance that the resident writes MachineFindings as.
const hubPort = ModuleName

// The limits of the restarts of a part, as the ones of a module process were (HUB1.4 S13).
const (
	faultWindow = time.Minute // maxFaults faults within it stop the part
	brokenFor   = time.Minute // a stopped part waits this long before the next start
	maxFaults   = 3
)

// FaultRule begins the ID of the finding of a part that failed.
const FaultRule = "hub.part.failed"

// opened is a workspace that the resident opened: its top folder and its name.
type opened struct{ top, ws string }

// partSet runs the parts over the open workspaces.
type partSet struct {
	clock sio.Clock
	// bus gives a new bus of the workspace ws, whose part's faults go to fault.
	bus func(ws string, fault func(cause string)) (*Bus, error)
	// host is the Host of every part, without Each.
	host  module.Host
	mu    sync.Mutex // held while parts start and stop; no part's code runs under a caller of fault
	opens []opened
	parts []*partRun
	ended bool
}

// partRun is one part: its life now, and its faults.
type partRun struct {
	NamedPart
	life *life // nil: stopped after too many faults
	fmu  sync.Mutex
	// faults are the times of the faults within faultWindow; broken is the end of the wait after too many.
	faults []time.Time
	broken time.Time
}

// life is one run of a part.
type life struct {
	mu     sync.Mutex
	over   bool
	buses  map[string]*Bus
	starts []func(top string, h sio.Hub) func()
	stops  []func()
}

// partHub is the hub of a workspace as a part gets it: the resident closes it.
type partHub struct{ b *Bus }

func (h partHub) Port(instance string) (sio.HubPort, error) { return h.b.Port(instance) }
func (partHub) Close()                                      {}
func (h partHub) Go(fn func())                              { h.b.Go(fn) }

// start starts the parts ps, in their order.
func (s *partSet) start(ps []NamedPart) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range ps {
		r := &partRun{NamedPart: p}
		s.parts = append(s.parts, r)
		s.live(r)
	}
}

// open starts every part in the workspace of top (s.mu is taken). It gives once every starter ran.
func (s *partSet) open(o opened) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ended || slices.Contains(s.opens, o) {
		return
	}
	s.opens = append(s.opens, o)
	for _, r := range s.parts {
		if r.life != nil {
			for _, start := range r.life.starters() {
				s.startIn(r, r.life, o, start)
			}
		}
	}
}

// live gives the part r a new life (s.mu held).
func (s *partSet) live(r *partRun) {
	l := &life{buses: map[string]*Bus{}}
	r.life = l
	h := s.host
	h.Each = func(start func(top string, h sio.Hub) func()) { // called by the part's Run, under s.mu
		l.mu.Lock()
		l.starts = append(l.starts, start)
		l.mu.Unlock()
		for _, o := range s.opens {
			s.startIn(r, l, o, start)
		}
	}
	s.guard(r, l, "its start", func() {
		stop, err := r.Run(h)
		if err != nil {
			s.fault(r, l, "its start: "+err.Error())
		}
		l.keep(stop)
	})
}

// startIn runs the starter start of r's life l in the workspace o.
func (s *partSet) startIn(r *partRun, l *life, o opened, start func(string, sio.Hub) func()) {
	b, err := s.busOf(r, l, o.ws)
	if err != nil {
		s.fault(r, l, "its bus of "+o.ws+": "+err.Error())
		return
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.guard(r, l, "its start in "+o.ws, func() { l.keep(start(o.top, partHub{b})) })
	}()
	select {
	case <-done:
	case <-s.clock.After(startWait): // a start that hangs holds no other part
	}
}

// busOf gives the bus of r's life l in the workspace ws.
func (s *partSet) busOf(r *partRun, l *life, ws string) (*Bus, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if b := l.buses[ws]; b != nil {
		return b, nil
	}
	b, err := s.bus(ws, func(cause string) { s.fault(r, l, cause) })
	if err != nil {
		return nil, err
	}
	if l.over {
		b.Close()
	}
	l.buses[ws] = b
	return b, nil
}

// guard runs fn, a piece of r's life l; a panic is the life's fault.
func (s *partSet) guard(r *partRun, l *life, what string, fn func()) {
	defer func() {
		if x := recover(); x != nil {
			s.fault(r, l, fmt.Sprintf("%s: %v", what, x))
		}
	}()
	fn()
}

// fault ends r's life l and starts the part again, or stops it for brokenFor after maxFaults faults within
// faultWindow. A life ends once: a fault of a life that is over changes nothing.
func (s *partSet) fault(r *partRun, l *life, cause string) {
	if !l.end() {
		return
	}
	now := s.clock.Now()
	r.fmu.Lock()
	r.faults = slices.DeleteFunc(append(r.faults, now), func(t time.Time) bool { return now.Sub(t) >= faultWindow })
	broken := len(r.faults) >= maxFaults
	if broken {
		r.broken = now.Add(brokenFor)
	}
	r.fmu.Unlock()
	then, severity := "it started again", "warning"
	if broken {
		then, severity = "it starts again in a minute, after three faults within one", "critical"
	}
	go func() { // the faulty code may hold s.mu: it is a starter
		s.mu.Lock()
		if r.life == l && !s.ended {
			r.life = nil
			if !broken {
				s.live(r)
			}
		}
		s.mu.Unlock()
		s.host.Finding(msg.Finding{ID: FaultRule + "." + r.Name, Rule: FaultRule, Severity: severity,
			Cause:       "the part " + r.Name + " failed: " + strings.Join(strings.Fields(cause), " ") + "; " + then,
			Expectation: "each part of the resident runs until the resident stops",
			Remedy:      "report the cause; se goes on without the ask that failed", Link: "se help " + FaultRule})
	}()
}

// tick starts the parts whose wait after too many faults is over, and clears the findings of the parts that ran
// without a fault for faultWindow.
func (s *partSet) tick() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.clock.Now()
	for _, r := range s.parts {
		r.fmu.Lock()
		wait := now.Before(r.broken)
		clean := len(r.faults) > 0 && now.Sub(r.faults[len(r.faults)-1]) >= faultWindow
		if clean {
			r.faults = nil
		}
		r.fmu.Unlock()
		if r.life == nil && !wait && !s.ended {
			s.live(r)
		}
		if clean {
			s.host.Clear(FaultRule + "." + r.Name)
		}
	}
}

// stop ends every part, the last first.
func (s *partSet) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ended = true
	for _, r := range slices.Backward(s.parts) {
		if r.life != nil {
			r.life.end()
		}
	}
}

// stopped says whether stop ended the parts.
func (s *partSet) stopped() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ended
}

// tops gives the top folder of every open workspace.
func (s *partSet) tops() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, o := range s.opens {
		out = append(out, o.top)
	}
	return out
}

// starters gives the starters of the life.
func (l *life) starters() []func(string, sio.Hub) func() {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.starts)
}

// keep keeps a stop for the end of the life; a life that is over runs it at once.
func (l *life) keep(stop func()) {
	if stop == nil {
		return
	}
	l.mu.Lock()
	over := l.over
	l.stops = append(l.stops, stop)
	l.mu.Unlock()
	if over {
		go quietly(stop)
	}
}

// end ends the life, once: its buses close, so it answers, watches and writes nothing more. Then its stops run, in a
// goroutine of their own, as a part that failed may hang in them.
func (l *life) end() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.over {
		return false
	}
	l.over = true
	for _, b := range l.buses {
		b.Close()
	}
	stops := slices.Clone(l.stops)
	go func() {
		for _, stop := range slices.Backward(stops) {
			quietly(stop)
		}
	}()
	return true
}

// quietly runs a stop of a life that is over; its panic changes nothing.
func quietly(stop func()) {
	defer func() { _ = recover() }()
	stop()
}

// findings holds the machine findings (HUB1.9), and writes them into each open workspace.
type findings struct {
	mu   sync.Mutex
	list map[string]msg.Finding
}

// change changes the list by fn and gives it, sorted by ID; an empty list says the machine has none.
func (m *findings) change(fn func(map[string]msg.Finding)) []msg.Message {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.list == nil {
		m.list = map[string]msg.Finding{}
	}
	fn(m.list)
	ms := make([]msg.Message, 0, len(m.list))
	for _, f := range m.list {
		f.Type, f.V = "finding", msg.Version("finding")
		ms = append(ms, &f)
	}
	slices.SortFunc(ms, func(a, b msg.Message) int { return strings.Compare(a.(*msg.Finding).ID, b.(*msg.Finding).ID) })
	return ms
}

// SessionLimit is how long an open session holds the hub with no event of it (HUB1.11): a session that ended with
// no SessionEnd lets the hub go after it.
const SessionLimit = 12 * time.Hour

// sessions are the open sessions of the harness that the parts told the resident of, each with the time of its last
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
