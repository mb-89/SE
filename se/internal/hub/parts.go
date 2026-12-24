package hub

import (
	"encoding/json"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/nats-io/nats-server/v2/server"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
)

// Part is a part that the program hands the daemon to run beside its modules (AB1.5): SE's local door with the
// routes of its modules. The hub names no part and relies on none (DEC-U88). stop ends the part with the daemon.
// It is the module SDK's Part, so one part runs in the daemon or in the module host (MOD1.9.2 H1).
type Part = module.Part

// Host is what the daemon offers a part: the module SDK's Host (MOD1.9.2 H1).
type Host = module.Host

// PartWait is how long a part's call waits for its answer: under the 2 s timeout of a hook (AB1.5 H14).
const PartWait = 1500 * time.Millisecond

// MachineFindings is the value of the daemon's machine findings in each workspace (HUB1.9): a member of the
// family findings/*, so every reader of findings counts it. The hub writes it through its own port, hubPort.
const MachineFindings = "findings/hub"

// settingsName is the value with the levels that the person set for the findings.
const settingsName = "settings/effective"

// hubPort is the instance of ports.yaml that the daemon writes MachineFindings as.
const hubPort = ModuleName

// partHost is the daemon's side of Host: a bus per workspace, made on first use, and the machine findings.
type partHost struct {
	s        *server.Server
	a        *auth
	register func(ask []byte) []byte       // the daemon's answer on hub.register
	open     func(ws string) (*Bus, error) // a test's bus of the workspace ws; nil: dial
	once     sync.Once
	c        Contracts // of the installed modules too; none: those of SE alone, at the first use
	cerr     error
	mu       sync.Mutex               // held for a moment only: no starter runs and no file is read under it
	buses    map[string]*Bus          // by workspace, from its dial on
	begun    map[string]chan struct{} // by workspace: closed once its starters ran
	machine  findings
	starts   starts
	sessions sessions
	hosted   func(ws, name string) string                       // gives the program of parts that answers name in ws, "" for this daemon
	endHost  func(program string, held time.Time, first func()) // ends the program that runs since held or longer, after first; it then starts again
	telling  sync.Mutex                                         // held while tell runs: the last word is what is open now
	tell     func(Left)                                         // tells the module host what is open, for the hub after a crash; nil: nobody
	ofHost   map[string][]string                                // by program: the critical findings that end when it serves again
	again    chan stuck                                         // the parts of this daemon that are stuck: it starts again
}

// stuck is a part of the daemon that does not come back: the workspace it served, why, and a channel that closes when
// it comes back after all.
type stuck struct {
	workspace, why string
	back           <-chan struct{}
}

// recovered says whether the part came back.
func (s stuck) recovered() bool {
	select {
	case <-s.back:
		return true
	default:
		return false
	}
}

// fault gives the listener of the faults in the workspace ws. A fault is a finding of the machine. A stuck part is
// ended with its process: the module host, or this daemon, and the hub or the program starts it again. The finding
// names the workspace: the same part can be stuck in two of them, and come back in one.
func (p *partHost) fault(ws string) func(Fault) {
	return func(f Fault) {
		id, part := f.Name+"@"+ws, "the part that serves "+f.Name+" in "+ws
		if !f.Stuck {
			p.finding(faultFinding(string(errid.HubPartPanic), id, "warning", part+" broke: "+f.Cause))
			return
		}
		why := part + " is stuck: " + f.Cause
		told := faultFinding(string(errid.HubPartStuck), id, "critical", why)
		if p.hosted != nil {
			if program := p.hosted(ws, f.Name); program != "" {
				p.endHost(program, f.From, func() { p.untilUp(program, told) })
				return
			}
		}
		p.finding(told)
		go func() {
			select {
			case p.again <- stuck{ws, why, f.Back}: // it waits: the daemon takes one at a time
			case <-f.Back:
			}
			<-f.Back
			told.Severity, told.Cause = "warning", told.Cause+"; it came back later"
			p.finding(told)
		}()
	}
}

// down tells that the module name ended by itself; broken: it stays down for now.
func (p *partHost) down(name, text string, broken bool) {
	if !broken {
		p.finding(faultFinding(string(errid.HubModuleDown), name, "warning", name+" ended and was started again: "+text))
		return
	}
	p.untilUp(name, faultFinding(string(errid.HubModuleDown), name, "critical", "the parts of "+name+" do not answer now: "+text))
}

// up tells that the program serves again: what was critical because of it is a warning now, for it did happen.
func (p *partHost) up(program string) {
	p.mu.Lock()
	ids := p.ofHost[program]
	delete(p.ofHost, program)
	p.mu.Unlock()
	if len(ids) == 0 {
		return
	}
	p.machine.change(func(l map[string]msg.Finding) {
		for _, id := range ids {
			if f, ok := l[id]; ok {
				f.Severity, f.Cause = "warning", f.Cause+"; it was started again"
				l[id] = f
			}
		}
	}, p.starts.hubs())
}

// untilUp keeps f, a critical finding that ends when the program serves again.
func (p *partHost) untilUp(program string, f msg.Finding) {
	p.mu.Lock()
	if p.ofHost == nil {
		p.ofHost = map[string][]string{}
	}
	p.ofHost[program] = append(p.ofHost[program], f.ID)
	p.mu.Unlock()
	p.finding(f)
}

// leave makes every bus of the daemon answer what it took and take no more.
func (p *partHost) leave() {
	p.mu.Lock()
	buses := maps.Clone(p.buses)
	p.mu.Unlock()
	var wg sync.WaitGroup
	for _, b := range buses {
		wg.Go(func() { b.leave(clock.Real{}) })
	}
	wg.Wait()
}

// stand gives what the daemon has open.
func (p *partHost) stand() Left { return Left{Sessions: p.sessions.kept(), Open: p.starts.tops()} }

// stands tells the module host what is open now.
func (p *partHost) stands() {
	p.telling.Lock()
	defer p.telling.Unlock()
	if p.tell != nil {
		p.tell(p.stand())
	}
}

func (p *partHost) setTell(fn func(Left)) {
	p.telling.Lock()
	p.tell = fn
	p.telling.Unlock()
	p.stands()
}

// session notes an event of the harness session id (Host.Session).
func (p *partHost) session(id string, open bool, now time.Time) {
	if p.sessions.seen(id, open, now) {
		p.stands()
	}
}

// reopenAtOnce is how many workspaces of the hub before this one open at the same time.
const reopenAtOnce = 2

// reopen opens the workspaces of the hub before this one whose folder is still there, a few at a time: a call opens its own project at once,
// and with many projects it would else wait for the start of all of them. One on a disk that does not answer holds its place for PartWait.
func (p *partHost) reopen(tops []string, there func(top string) bool) {
	free := make(chan struct{}, reopenAtOnce)
	for _, top := range tops {
		free <- struct{}{}
		go func() {
			defer func() { <-free }()
			module.AtMost(PartWait, func() {
				if there(top) {
					_, _ = p.workspace(top)
				}
			})
		}()
	}
	for range reopenAtOnce {
		free <- struct{}{}
	}
}

// drop closes the bus of each workspace with a part that is still stuck: the asks that wait for the part get their
// error at once.
func (p *partHost) drop(broken []stuck) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range broken {
		if b := p.buses[s.workspace]; b != nil && !s.recovered() {
			b.Close()
			delete(p.buses, s.workspace)
		}
	}
}

// compile compiles the contracts once, at the first use (DEC-U84).
func (p *partHost) compile() error {
	p.once.Do(func() {
		if p.c.Checker == nil {
			p.c, p.cerr = Embedded()
		}
	})
	return p.cerr
}

// waitOf gives the wait that the contracts declare for the request name; 0 for none.
func (p *partHost) waitOf(name string) time.Duration {
	if p.compile() != nil {
		return 0
	}
	names, _ := p.c.Checker.Names()
	return names[name].Wait
}

// workspace gives the bus of the workspace of top once its starters ran, for no ask may reach the bus before. A
// project that does not open in PartWait, as on a disk that does not answer, gives none: its start goes on by itself.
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
	if p.compile() != nil {
		return nil, false
	}
	p.mu.Lock()
	ready, ok := p.begun[ws]
	if !ok {
		ready = make(chan struct{})
		if p.begun == nil {
			p.begun = map[string]chan struct{}{}
		}
		p.begun[ws] = ready
		go p.begin(ws, top, ready)
		go p.late(top, ready, clock.Real{}.After(stuckWait))
	}
	p.mu.Unlock()
	select {
	case <-ready:
	case <-clock.Real{}.After(PartWait):
		return nil, false
	}
	if !module.AtMost(PartWait, func() { p.starts.renew(top) }) { // no ask reaches the parts of the folder that was there
		return nil, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	b, ok := p.buses[ws]
	return keptBus{b}, ok
}

// begin opens the bus of the workspace ws and runs its starters, then closes ready.
func (p *partHost) begin(ws, top string, ready chan struct{}) {
	defer close(ready)
	open := p.open
	if open == nil {
		open = p.dial
	}
	b, err := open(ws)
	p.mu.Lock()
	if err != nil {
		delete(p.begun, ws) // the next ask tries again
		p.mu.Unlock()
		return
	}
	p.buses[ws] = b
	p.mu.Unlock()
	p.starts.opened(top, keptBus{b}, func(err error) { p.fault(ws)(Fault{Name: "the project " + top, Cause: err.Error()}) })
	b.onReset(func() { p.starts.again(top) })
	p.stands()
	_ = b.conn.Flush() // a client asks on another connection: its first ask finds the responders
}

// forget closes the workspace of top, whose folder is gone. The next ask for it opens it again.
func (p *partHost) forget(top string) {
	ws := Workspace(top)
	p.mu.Lock()
	b := p.buses[ws]
	delete(p.buses, ws)
	delete(p.begun, ws)
	p.mu.Unlock()
	if b != nil {
		b.Close()
	}
	p.a.rest(ws)
}

// late tells of the project at top when it is not ready at limit, until it is.
func (p *partHost) late(top string, ready <-chan struct{}, limit <-chan time.Time) {
	select {
	case <-ready:
		return
	case <-limit:
	}
	f := faultFinding(string(errid.HubPartStuck), top, "critical", "the project "+top+" does not open: a part still starts in it")
	f.Remedy = "look whether the disk of the project answers; if it does, report this text as a fault of SE"
	p.finding(f)
	<-ready
	p.clear(f.ID)
}

// dial opens the daemon's own bus into the account of the workspace ws, on the in-process server.
func (p *partHost) dial(ws string) (*Bus, error) {
	p.a.mu.Lock()
	err := p.a.values(ws) // it may rest
	p.a.mu.Unlock()
	if err != nil {
		return nil, err
	}
	conn, err := into(p.s, p.a, accountOf(ws))
	if err != nil {
		return nil, err
	}
	b, err := NewBus(conn, clock.Real{}, ws, p.c, Options{Wait: PartWait, Fault: p.fault(ws)})
	if err != nil {
		conn.Close()
		return nil, err
	}
	return b, nil
}

// opens opens the workspace of a client's register (HUB1.9 F4): ask names the workspace and its top folder, and
// reply gives its token. A workspace then opens with no hook, so its starters run and its machine findings are
// written also while the port of the local door is taken. Only a top folder whose workspace is the one asked
// opens; workspace opens each workspace once.
func opens(ask, reply []byte, workspace func(top string) (sio.Hub, bool)) {
	var a struct {
		Workspace string `json:"workspace"`
		Top       string `json:"top"`
	}
	var r msg.Reply
	if json.Unmarshal(ask, &a) != nil || json.Unmarshal(reply, &r) != nil || r.Refused != nil {
		return
	}
	if a.Top == "" || Workspace(a.Top) != a.Workspace {
		return
	}
	_, _ = workspace(a.Top)
}

// findings holds the daemon's machine findings (HUB1.9) and writes them into each open workspace.
type findings struct {
	mu   sync.Mutex
	list map[string]msg.Finding
}

// starter writes the findings into each workspace bus that opens: the daemon gives it to starts first.
func (m *findings) starter(_ string, h sio.Hub) func() {
	again := func(sio.Value) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.write(h)
	}
	again(sio.Value{})
	p, err := h.Port(hubPort)
	if err != nil {
		return nil
	}
	stop, err := p.Watch(settingsName, again) // the person sets a level: the findings follow
	if err != nil {
		return nil
	}
	return stop
}

// set keeps f, replacing the finding of its ID, and writes the list into each of hubs.
func (m *findings) set(f msg.Finding, hubs []sio.Hub) {
	m.change(func(l map[string]msg.Finding) { l[f.ID] = f }, hubs)
}

// clear removes the finding id and writes the list into each of hubs.
func (m *findings) clear(id string, hubs []sio.Hub) {
	m.change(func(l map[string]msg.Finding) { delete(l, id) }, hubs)
}

func (m *findings) change(fn func(map[string]msg.Finding), hubs []sio.Hub) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.list == nil {
		m.list = map[string]msg.Finding{}
	}
	fn(m.list)
	for _, h := range hubs {
		m.write(h)
	}
}

// write makes the list, sorted by ID and at the levels that the person set, the value MachineFindings of h; an empty list says the machine has none. A
// failed write leaves the old value: the next change writes again.
func (m *findings) write(h sio.Hub) {
	port, err := h.Port(hubPort)
	if err != nil {
		return
	}
	ids := make([]string, 0, len(m.list))
	for id := range m.list {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	fs := make([]msg.Finding, 0, len(ids))
	for _, id := range ids {
		f := m.list[id]
		f.Type, f.V = "finding", msg.Version("finding")
		fs = append(fs, f)
	}
	levels, _ := port.Read(settingsName) // not to be read: the levels as they are
	ms := make([]msg.Message, 0, len(fs))
	for _, f := range api.Leveled(fs, levels) {
		ms = append(ms, &f)
	}
	_ = port.Write(MachineFindings, ms...)
}

// finding keeps f as a machine finding and writes it into every open workspace.
func (p *partHost) finding(f msg.Finding) { p.machine.set(f, p.starts.hubs()) }

// clear removes the machine finding id from every open workspace.
func (p *partHost) clear(id string) { p.machine.clear(id, p.starts.hubs()) }

// stopWait is how long the daemon waits at its end for its parts to stop. The process ends anyway, and with a
// handover hooks already wait for the next one.
const stopWait = time.Second

// partStopWait is stopWait for a part of the program: the door answers the hooks it took, which wait 2 s at most.
const partStopWait = 5 * time.Second

// within runs stop and goes on after limit when it has not come back: a daemon that waits for a part that does not
// stop would keep its place for ever, and nobody would notice.
func within(limit time.Duration, stop func()) {
	module.AtMost(limit, func() { _ = module.Caught(stop) })
}

// close stops the starts and closes the buses of the parts. A part that does not come back from its stop, or an item
// index that still reads the project, ends with the process.
func (p *partHost) close() {
	within(stopWait, p.starts.stop)
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, b := range p.buses {
		b.Close()
	}
}

// keptBus is a bus that a part may not close: the daemon closes it.
type keptBus struct{ b *Bus }

// Kept gives the hub of the bus b, whose Close leaves b open: the owner of b closes it.
func Kept(b *Bus) sio.Hub { return keptBus{b} }

func (k keptBus) Port(instance string) (sio.HubPort, error) { return k.b.Port(instance) }
func (keptBus) Close()                                      {}

// starts are the starters that parts gave Host.Each (PS3.7): each runs once for every workspace bus the daemon
// opens, before the bus is given out, and its stop runs when the daemon ends. They run again when another build resets
// the values of the workspace: a writer writes only what changed since its last write. They run again too when the top
// folder is another one, or becomes or stops being an SE project: a part looks at the folder when it starts. While the
// folder is gone, no part of the workspace runs. A starter that does not come back holds its own workspace only.
type starts struct {
	mu     sync.Mutex // held for a moment only: no starter runs and no folder is read under it
	fns    []func(top string, h sio.Hub) func()
	opens  []*opened
	folder func(top string) string // Doors.Folder; nil: the folder is not followed
	gone   func(top string)        // hears of a workspace whose folder is gone, once its starters have stopped; nil: nobody
}

// opened is a workspace bus the daemon opened: its top folder, its hub and the stops of its starters.
type opened struct {
	top   string
	h     sio.Hub
	mu    sync.Mutex // held while the folder is read, and while its starters or its stops run
	stamp string     // the stamp of the top folder that the starters saw
	ran   int        // how many of starts.fns ran
	away  int        // the looks in a row that found no folder
	stops []func()
	broke func(err error) // hears of a starter or a stop that panicked
}

// caught runs fn, a starter or a stop of one part: a panic of it holds no other part, and does not end the hub.
func (o *opened) caught(fn func()) {
	if err := module.Caught(fn); err != nil {
		o.broke(err)
	}
}

// run runs the starters that did not run for o since its last stop (o.mu held).
func (s *starts) run(o *opened) {
	s.mu.Lock()
	fns := slices.Clone(s.fns)
	s.mu.Unlock()
	for ; o.ran < len(fns); o.ran++ {
		o.caught(func() { o.stops = append(o.stops, fns[o.ran](o.top, o.h)) })
	}
}

// stampOf gives the stamp of the folder top now.
func (s *starts) stampOf(top string) string {
	if s.folder == nil {
		return ""
	}
	return s.folder(top)
}

// stop runs the stops, the last first (o.mu held).
func (o *opened) stop() {
	stops := o.stops
	o.stops, o.ran = nil, 0
	for _, s := range slices.Backward(stops) {
		if s != nil {
			o.caught(s)
		}
	}
}

// each adds start and runs it for every workspace that is open already.
func (s *starts) each(start func(top string, h sio.Hub) func()) {
	s.mu.Lock()
	s.fns = append(s.fns, start)
	s.mu.Unlock()
	for _, o := range s.of("") {
		module.AtMost(PartWait, func() {
			o.mu.Lock()
			defer o.mu.Unlock()
			s.run(o)
		})
	}
}

// of gives the open workspace of top, or each one for "".
func (s *starts) of(top string) []*opened {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(s.opens), func(o *opened) bool { return top != "" && o.top != top })
}

// opened runs every starter for the new workspace bus h of top.
func (s *starts) opened(top string, h sio.Hub, broke func(err error)) {
	o := &opened{top: top, h: h, broke: broke}
	o.mu.Lock()
	defer o.mu.Unlock()
	s.mu.Lock()
	s.opens = append(s.opens, o)
	s.mu.Unlock()
	o.stamp = s.stampOf(top)
	s.run(o)
}

// again stops the starters of the workspace of top and runs them anew.
func (s *starts) again(top string) {
	for _, o := range s.of(top) {
		o.mu.Lock()
		o.stop()
		o.stamp = s.stampOf(top)
		s.run(o)
		o.mu.Unlock()
	}
}

// renew stops the starters of the workspace of top when its folder is another one now, and runs them anew when there
// is a folder.
func (s *starts) renew(top string) {
	for _, o := range s.of(top) {
		o.mu.Lock()
		s.follow(o)
		o.mu.Unlock()
	}
}

// renewAll is renew for each workspace, and waits for none. It leaves out one that is at work: its starters still run,
// or its disk does not answer.
func (s *starts) renewAll() {
	for _, o := range s.of("") {
		go func() {
			if o.mu.TryLock() {
				defer o.mu.Unlock()
				s.follow(o)
			}
		}()
	}
}

// awayLooks are the looks, one each second, after which a workspace whose folder is gone is closed. Before, it may be a disk that comes
// back.
const awayLooks = 30

// follow is renew for o (o.mu held).
func (s *starts) follow(o *opened) {
	now := s.stampOf(o.top)
	if now == o.stamp && now != "" {
		return
	}
	if now != o.stamp {
		o.stop()
		o.stamp, o.away = now, 0
	}
	if now != "" {
		s.run(o)
		return
	}
	if o.away++; o.away == awayLooks && s.gone != nil { // else each worktree that ever was keeps its workspace
		s.mu.Lock()
		s.opens = slices.DeleteFunc(s.opens, func(x *opened) bool { return x == o })
		s.mu.Unlock()
		s.gone(o.top)
	}
}

// tops gives the top folder of every workspace that is open.
func (s *starts) tops() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.opens))
	for _, o := range s.opens {
		out = append(out, o.top)
	}
	return out
}

// hubs gives the hub of every workspace that is open. A workspace that opens after the call gets the machine
// findings from its starter.
func (s *starts) hubs() []sio.Hub {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]sio.Hub, 0, len(s.opens))
	for _, o := range s.opens {
		out = append(out, o.h)
	}
	return out
}

// stop runs the stop of every start, the last workspace first. A workspace whose starters still run ends with the
// process.
func (s *starts) stop() {
	s.mu.Lock()
	opens := s.opens
	s.opens = nil
	s.mu.Unlock()
	for _, o := range slices.Backward(opens) {
		if module.AtMost(stopWait/10, o.mu.Lock) {
			o.stop()
			o.mu.Unlock()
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

// seen notes an event of the session id at now: open (true) keeps it open, false ends it. It says whether the open
// sessions are others now, or the hour of an event is: the hub after a crash counts SessionLimit from what was told.
func (s *sessions) seen(id string, open bool, now time.Time) (changed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.last == nil {
		s.last = map[string]time.Time{}
	}
	at, was := s.last[id]
	if !open {
		delete(s.last, id)
		return was
	}
	s.last[id] = now
	return !was || !at.Truncate(time.Hour).Equal(now.Truncate(time.Hour))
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

// kept gives the open sessions for the next daemon, never nil, and take puts those of the last one back. A
// session that had an event here since keeps it.
func (s *sessions) kept() map[string]time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.last == nil {
		return map[string]time.Time{}
	}
	return maps.Clone(s.last)
}

func (s *sessions) take(last map[string]time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.last == nil {
		s.last = map[string]time.Time{}
	}
	for id, t := range last {
		if t.After(s.last[id]) {
			s.last[id] = t
		}
	}
}
