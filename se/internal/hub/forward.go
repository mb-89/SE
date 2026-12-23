package hub

// The hub's side of the module host (MOD1.9.2 P1): in the module host's own account, the hub serves the subjects
// of package module and does each operation on the workspace's bus, as the instance the ask names. That instance is a
// module that the module host runs (MOD1.9.3). The bus checks each operation against the wiring, as it does for a part in
// the daemon. The module host reaches no workspace account (HUB1.4).

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/statedir"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/resolve"
)

// forwards are the forwards of the programs that run parts, by the component: the module host, and a program for each
// installed module.
type forwards struct {
	mu    sync.Mutex
	names []string // in the order of their start
	by    map[string]*forward
}

func (s *forwards) add(name string, f *forward) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.by == nil {
		s.by = map[string]*forward{}
	}
	s.names, s.by[name] = append(s.names, name), f
}

func (s *forwards) of(name string) *forward { s.mu.Lock(); defer s.mu.Unlock(); return s.by[name] }

func (s *forwards) all() (out []*forward) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, n := range s.names {
		out = append(out, s.by[n])
	}
	return out
}

// serves gives the component that answers name in the workspace ws, "" for none of them.
func (s *forwards) serves(ws, name string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for n, f := range s.by {
		if f.serves(ws, name) {
			return n
		}
	}
	return ""
}

// hands serves the data that the program of f hands to another program of SE's own (module.Host.Hand).
func (s *forwards) hands(f *forward, c sio.Clock) error {
	_, err := module.SubscribeEach(f.conn, module.HandSubject, func(b []byte) []byte {
		var h module.Handed
		if err := json.Unmarshal(b, &h); err != nil {
			return mustJSON(module.ErrorReply(err))
		}
		a, err := s.hand(h, c)
		if err != nil {
			return mustJSON(module.ErrorReply(err))
		}
		return mustJSON(module.OpReply{Data: a})
	})
	return err
}

// hand gives h to its program. One that starts again takes it a moment later.
func (s *forwards) hand(h module.Handed, c sio.Clock) ([]byte, error) {
	to := s.of(h.To)
	if to == nil || to.foreign {
		return nil, refused(errid.HubModuleOther, "SE runs no program "+h.To+" of its own", "a part hands data to a program of SE", "report this text as a fault of SE")
	}
	for end := c.Now().Add(h.Limit); ; c.Sleep(10 * poll) {
		to.mu.Lock()
		gone := to.gone
		to.mu.Unlock()
		a, err := to.ask(module.TakeSubject, h.Data, end.Sub(c.Now()), gone)
		if !errors.Is(err, ErrNoResponders) || !c.Now().Before(end) {
			return a, err
		}
	}
}

// stopParts stops the parts of each program, and waits at most limit for each: the first program, which has the door, and
// then the others at once.
func (s *forwards) stopParts(limit time.Duration) {
	var wg sync.WaitGroup
	for i, f := range s.all() {
		if i == 0 {
			f.stopParts(limit)
			continue
		}
		wg.Go(func() { f.stopParts(limit) })
	}
	wg.Wait()
}

// names says whether the project of the files f names the installed module under components in its se.yaml.
func names(f sio.Files, module string) bool {
	b, err := f.Read(sio.ProjectFile)
	return err == nil && slices.Contains(resolve.Named(b), module)
}

// unfit gives the finding of a module that is left out for the reason r.
func unfit(r *msg.Refusal) msg.Finding {
	id := string(errid.HubModuleUnfit)
	return msg.Finding{ID: id + "@" + r.Cause, Rule: id, Severity: "warning", Cause: r.Cause, Expectation: r.Expectation, Remedy: r.Remedy, Link: "se help " + id}
}

// forward serves the module host's account conn for the daemon's host h.
type forward struct {
	conn    Conn
	host    Host
	foreign bool                  // the program is of an installed module: it reaches no record of SE
	modules []string              // the modules that the module host runs: an operation acts as one of them
	wants   func(top string) bool // says whether the parts start in the workspace of top; nil: in each
	mu      sync.Mutex
	wss     map[string]*opened  // workspace -> its top folder and bus
	runs    map[string]int      // workspace -> how often its starters ran
	stops   map[string]func()   // the id of a watch or a responder -> its stop
	subs    map[string][]func() // workspace -> the stops of its subscriptions
	names   map[string]string   // the id of a responder -> its workspace and name
	records openRecords
	gone    chan struct{} // closed when the module host's process ended
}

// newForward serves the subjects of the module host, which runs modules, on conn, for the daemon's host h; the starter of each
// workspace comes from f.starter, which the caller gives h.Each.
func newForward(conn Conn, h Host, modules []string, installed string) (*forward, error) {
	if installed != "" {
		h = hostOf(h, installed)
	}
	f := &forward{conn: conn, host: h, foreign: installed != "", modules: modules, wss: map[string]*opened{}, runs: map[string]int{}, stops: map[string]func(){},
		subs: map[string][]func(){}, names: map[string]string{}, gone: make(chan struct{})}
	serve := map[string]func([]byte) []byte{
		module.ListSubject: func([]byte) []byte { return mustJSON(f.list()) },
		module.OpenSubject: f.openTop,
		module.TouchSubject: func([]byte) []byte {
			h.Touch()
			return nil
		},
		module.FindingSubject: func(b []byte) []byte {
			var x module.Told
			switch {
			case json.Unmarshal(b, &x) != nil:
			case x.Clear != "":
				h.Clear(x.Clear)
			case x.Finding.ID != "":
				h.Finding(x.Finding)
			}
			return nil
		},
		module.SessionSubject: func(b []byte) []byte {
			var s module.Session
			if json.Unmarshal(b, &s) == nil && s.ID != "" {
				h.Session(s.ID, s.Open)
			}
			return []byte("{}")
		},
	}
	for subject, fn := range serve {
		if _, err := conn.Subscribe(subject, fn); err != nil {
			return nil, err
		}
	}
	return f, conn.Flush()
}

// hostOf gives h to the program of the installed module name. Whatever that says of itself, its findings are its own, and it
// neither opens nor ends a session: those keep the hub alive.
func hostOf(h Host, name string) Host {
	kept, clear := h.Finding, h.Clear
	h.Finding = func(x msg.Finding) { x.ID = name + "/" + x.ID; kept(x) }
	h.Clear = func(id string) { clear(name + "/" + id) }
	h.Session = func(string, bool) {}
	return h
}

// stopParts asks the module host to stop its parts, and waits at most limit for it. With no module host the ask ends at once.
func (f *forward) stopParts(limit time.Duration) {
	_, _ = f.conn.Request(module.StopSubject, nil, limit)
}

// list gives the workspaces open now.
func (f *forward) list() []module.Opened {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]module.Opened, 0, len(f.wss))
	for ws, o := range f.wss {
		out = append(out, module.Opened{Top: o.top, Workspace: ws, Run: f.runs[ws], Waits: waitsOf(o.h), Each: eachOf(o.h)})
	}
	return out
}

// openTop opens the workspace of the top folder the ask names. It answers once this program has started its
// parts there: those of the others, which may take long in many projects, hold no answer of the guard.
func (f *forward) openTop(b []byte) []byte {
	var o module.Opened
	if json.Unmarshal(b, &o) != nil || o.Top == "" {
		return mustJSON(module.Opened{})
	}
	ws, done := statedir.Workspace(o.Top), make(chan struct{})
	served := func() sio.Hub {
		f.mu.Lock()
		defer f.mu.Unlock()
		if w := f.wss[ws]; w != nil && w.top == o.Top && w.ready {
			return w.h
		}
		return nil
	}
	h := served()
	go func() { // also when it is served: the folder may be another one now
		defer close(done)
		f.host.Workspace(o.Top)
	}()
	for ended := false; h == nil && !ended; h = served() {
		select {
		case <-done:
			ended = true
		case <-clock.Real{}.After(poll):
		}
	}
	if h == nil {
		return mustJSON(module.Opened{})
	}
	return mustJSON(module.Opened{Top: o.Top, Workspace: ws, Waits: waitsOf(h), Each: eachOf(h)})
}

// waitsOf gives the waits that the contracts of the hub h declare, by request.
func waitsOf(h sio.Hub) map[string]time.Duration {
	k, ok := h.(keptBus)
	if !ok {
		return nil
	}
	out := map[string]time.Duration{}
	for name, n := range k.b.names {
		if n.Wait > 0 {
			out[name] = n.Wait
		}
	}
	return out
}

// eachOf gives the requests of the hub h whose asks run beside each other.
func eachOf(h sio.Hub) []string {
	k, ok := h.(keptBus)
	if !ok {
		return nil
	}
	var out []string
	for name, n := range k.b.names {
		if n.Each {
			out = append(out, name)
		}
	}
	return out
}

// starter serves the operations of the workspace of top on its bus h, then names the workspace to the module host
// and waits for its starters. With no module host the ask ends at once.
func (f *forward) starter(top string, h sio.Hub) func() {
	if f.wants != nil && !f.wants(top) {
		return nil
	}
	ws := statedir.Workspace(top)
	var stops []func()
	for _, op := range module.Ops() {
		serve := f.conn.Subscribe
		if op == module.OpCall || op == module.OpRecord { // a call can take minutes: it does not hold the calls behind it
			serve = func(subject string, fn func([]byte) []byte) (func(), error) {
				return module.SubscribeEach(f.conn, subject, fn)
			}
		}
		stop, err := serve(module.OpSubject(op, ws), f.handler(op, ws, h))
		if err == nil {
			stops = append(stops, stop)
		}
	}
	_ = f.conn.Flush()
	f.mu.Lock()
	f.wss[ws] = &opened{top: top, h: h}
	f.subs[ws] = stops
	f.runs[ws]++
	o := module.Opened{Top: top, Workspace: ws, Run: f.runs[ws], Waits: waitsOf(h), Each: eachOf(h)}
	f.mu.Unlock()
	_, _ = f.conn.Request(module.WorkspacesSubject, mustJSON(o), module.HostWait)
	f.mu.Lock()
	if w := f.wss[ws]; w != nil {
		w.ready = true
	}
	f.mu.Unlock()
	return func() {
		f.mu.Lock()
		subs := f.subs[ws]
		delete(f.subs, ws)
		delete(f.wss, ws)
		f.mu.Unlock()
		for _, s := range subs {
			s()
		}
	}
}

// handler gives the handler of op on the bus h of the workspace ws.
func (f *forward) handler(op, ws string, h sio.Hub) func([]byte) []byte {
	return func(b []byte) []byte {
		var o module.Op
		if err := json.Unmarshal(b, &o); err != nil {
			return mustJSON(module.ErrorReply(err))
		}
		r, err := f.do(op, ws, o, h)
		if err != nil {
			return mustJSON(module.ErrorReply(err))
		}
		return mustJSON(r)
	}
}

// do does the operation op of the ask o on the bus h of the workspace ws, as the instance o names.
func (f *forward) do(op, ws string, o module.Op, h sio.Hub) (module.OpReply, error) {
	if op == module.OpUnwatch || op == module.OpUnanswer {
		f.mu.Lock()
		stop := f.stops[o.ID]
		delete(f.stops, o.ID)
		delete(f.names, o.ID)
		f.mu.Unlock()
		if stop != nil {
			stop()
		}
		return module.OpReply{}, nil
	}
	if !slices.Contains(f.modules, o.Instance) { // no part speaks for another module
		// Whoever asked may take the refusal for "no answer", so the person hears of the fault too.
		f.host.Finding(faultFinding(string(errid.HubModuleOther), o.Instance, "warning",
			"a part of the module host asked for "+o.Name+" as the module "+o.Instance+", which does not run there"))
		return module.OpReply{}, refused(errid.HubModuleOther, "the module host runs no module "+o.Instance,
			"a forwarded operation acts as a module of the module host: "+strings.Join(f.modules, ", "),
			"open the port of a module that the module host runs, or give the module a part (module.yaml part: true)")
	}
	if op == module.OpRecord {
		if f.foreign {
			return module.OpReply{}, refused(errid.HubModuleOther, "an installed module asked for the records of SE", "the notes and the log on the disk are SE's own",
				"send the request of the module that owns them, such as log/append")
		}
		return f.record(ws, o, h)
	}
	p, err := h.Port(o.Instance)
	if err != nil {
		return module.OpReply{}, err
	}
	switch op {
	case module.OpRead, module.OpCount:
		read := p.Count
		if op == module.OpRead {
			read = func(name string) (sio.Value, error) { return p.Read(name, o.Groups...) }
		}
		v, err := read(o.Name)
		if err != nil {
			return module.OpReply{}, err
		}
		return module.ValueReply(v), nil
	case module.OpWrite, module.OpChange:
		ms, err := module.DecodeAll(o.Messages)
		if err != nil {
			return module.OpReply{}, err
		}
		if op == module.OpChange {
			return module.OpReply{}, p.Change(o.Name, o.Groups, func([]msg.Message) ([]msg.Message, error) { return ms, nil })
		}
		return module.OpReply{}, p.Write(o.Name, ms...)
	case module.OpCall:
		ms, err := module.DecodeAll(o.Messages)
		if err != nil {
			return module.OpReply{}, err
		}
		if len(ms) != 1 {
			return module.OpReply{}, errors.New("a call takes one ask")
		}
		out, err := p.Call(o.Name, ms[0])
		if err != nil {
			return module.OpReply{}, err
		}
		raw, err := module.EncodeAll(out)
		return module.OpReply{Messages: raw}, err
	case module.OpWatch:
		id := o.ID
		stop, err := p.Watch(o.Name, func(v sio.Value) {
			_ = f.conn.Publish(module.EventSubject(id), mustJSON(module.ValueReply(v)))
		})
		if err != nil {
			return module.OpReply{}, err
		}
		f.keep(id, stop)
		return module.OpReply{}, nil
	case module.OpAnswer:
		id := o.ID
		f.mu.Lock()
		gone := f.gone // the process that asks for this responder
		f.mu.Unlock()
		f.drop(ws, o.Name) // a late word of a process that ended does not keep the new one out
		stop, err := p.Answer(o.Name, func(ask msg.Message) ([]msg.Message, error) {
			b, err := msg.Encode(ask)
			if err != nil {
				return nil, err
			}
			rb, err := f.ask(module.AskSubject(id), b, askLimit(h, o.Name), gone)
			if err != nil {
				return nil, err
			}
			var r module.OpReply
			if err := json.Unmarshal(rb, &r); err != nil {
				return nil, err
			}
			if err := r.Err(); err != nil {
				return nil, err
			}
			return module.DecodeAll(r.Messages)
		})
		if err != nil {
			return module.OpReply{}, err
		}
		f.keep(id, stop)
		f.mu.Lock()
		f.names[id] = ws + " " + o.Name
		f.mu.Unlock()
		return module.OpReply{}, nil
	}
	return module.OpReply{}, errors.New("no operation " + op)
}

// ask gives an ask to a part of the module host and waits for its answer, or for the end of its process. How long a
// caller waits is the caller's matter; the bus tells when a part is stuck, and the daemon then ends the process.
func (f *forward) ask(subject string, b []byte, limit time.Duration, gone chan struct{}) ([]byte, error) {
	type result struct {
		b   []byte
		err error
	}
	got := make(chan result, 1)
	go func() {
		b, err := f.conn.Request(subject, b, limit)
		got <- result{b, err}
	}()
	select {
	case r := <-got:
		return r.b, r.err
	case <-gone:
		return nil, refused(errid.HubModuleStopped, "the module stopped while it answered; ask again", "a module answers each ask it takes",
			"ask again; the hub starts the module again")
	}
}

// askLimit gives how long the hub waits for a part of the module host that answers name on the hub h: a little longer
// than the part may take, so the watch on the responder says first that it is stuck.
func askLimit(h sio.Hub, name string) time.Duration {
	var n msg.Name
	if k, ok := h.(keptBus); ok {
		n = k.b.names[name]
	}
	return stuckAfter(n) + PartWait
}

// drop ends the responder of name in ws that the module host has.
func (f *forward) drop(ws, name string) {
	f.mu.Lock()
	var stop func()
	for id, n := range f.names {
		if n == ws+" "+name {
			stop = f.stops[id]
			delete(f.stops, id)
			delete(f.names, id)
		}
	}
	f.mu.Unlock()
	if stop != nil {
		stop()
	}
}

// serves says whether the module host answers name in the workspace ws.
func (f *forward) serves(ws, name string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, n := range f.names {
		if n == ws+" "+name {
			return true
		}
	}
	return false
}

// keep keeps the stop of the watch or responder id; an id given twice stops the first.
func (f *forward) keep(id string, stop func()) {
	f.mu.Lock()
	old := f.stops[id]
	f.stops[id] = stop
	f.mu.Unlock()
	if old != nil {
		old()
	}
}

// reset ends every watch and responder of the module host's process, and the asks it held: the process ended. The
// next one registers its own; without this it is refused as a second responder of each name.
func (f *forward) reset() {
	f.mu.Lock()
	close(f.gone)
	f.gone = make(chan struct{})
	stops := f.stops
	f.stops, f.names = map[string]func(){}, map[string]string{}
	f.mu.Unlock()
	for _, s := range stops {
		s()
	}
}

// close stops every watch and responder of the module host.
func (f *forward) close() { f.reset() }
