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
	modules []string              // the modules that the module host runs: an operation acts as one of them
	wants   func(top string) bool // says whether the parts start in the workspace of top; nil: in each
	mu      sync.Mutex
	places  map[string]*place // by workspace
	kept    map[string]keep   // by the id of a watch or a responder
	records openRecords
	gone    chan struct{} // closed when the module host's process ended
}

// place is a workspace as the module host has it.
type place struct {
	top   string
	h     sio.Hub  // nil: its starters stopped
	run   int      // how often they ran
	stops []func() // of its subscriptions
}

// keep is a watch or a responder: its stop, and for a responder its workspace and name.
type keep struct {
	stop   func()
	serves string
}

// newForward serves the subjects of the module host, which runs modules, on conn, for the daemon's host h; the starter of each
// workspace comes from f.starter, which the caller gives h.Each.
func newForward(conn Conn, h Host, modules []string) (*forward, error) {
	f := &forward{conn: conn, host: h, modules: modules, places: map[string]*place{}, kept: map[string]keep{}, gone: make(chan struct{})}
	serve := map[string]func([]byte) []byte{
		module.ListSubject: func([]byte) []byte { return mustJSON(f.list()) },
		module.OpenSubject: f.openTop,
		module.TouchSubject: func([]byte) []byte {
			h.Touch()
			return nil
		},
		module.FindingSubject: func(b []byte) []byte {
			var x msg.Finding
			if json.Unmarshal(b, &x) == nil && x.ID != "" {
				h.Finding(x)
			}
			return nil
		},
		module.ClearSubject: func(b []byte) []byte { h.Clear(string(b)); return nil },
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

// stopParts asks the module host to stop its parts, and waits at most limit for it. With no module host the ask ends at once.
func (f *forward) stopParts(limit time.Duration) {
	_, _ = f.conn.Request(module.StopSubject, nil, limit)
}

// list gives the workspaces open now.
func (f *forward) list() []module.Opened {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]module.Opened, 0, len(f.places))
	for _, w := range f.places {
		if w.h != nil {
			out = append(out, w.opened())
		}
	}
	return out
}

// openTop opens the workspace of the top folder the ask names.
func (f *forward) openTop(b []byte) []byte {
	var o module.Opened
	if json.Unmarshal(b, &o) != nil || o.Top == "" {
		return mustJSON(module.Opened{})
	}
	h, ok := f.host.Workspace(o.Top)
	if !ok {
		return mustJSON(module.Opened{})
	}
	return mustJSON((&place{top: o.Top, h: h}).opened())
}

// opened names the workspace to the module host, with the requests of its contracts that wait longer or run beside each other.
func (w *place) opened() module.Opened {
	o := module.Opened{Top: w.top, Workspace: Workspace(w.top), Run: w.run, Waits: map[string]time.Duration{}}
	if k, ok := w.h.(keptBus); ok {
		for name, n := range k.b.names {
			if n.Wait > 0 {
				o.Waits[name] = n.Wait
			}
			if n.Each {
				o.Each = append(o.Each, name)
			}
		}
	}
	return o
}

// starter serves the operations of the workspace of top on its bus h, then names the workspace to the module host
// and waits for its starters. With no module host the ask ends at once.
func (f *forward) starter(top string, h sio.Hub) func() {
	if f.wants != nil && !f.wants(top) {
		return nil
	}
	ws := Workspace(top)
	var stops []func()
	for _, op := range module.Ops() {
		each := op == module.OpCall || op == module.OpRecord // a call can take minutes: it does not hold the calls behind it
		if stop, err := module.SubscribeTo(f.conn, each, module.OpSubject(op, ws), f.handler(op, ws, h)); err == nil {
			stops = append(stops, stop)
		}
	}
	_ = f.conn.Flush()
	f.mu.Lock()
	w := f.places[ws]
	if w == nil {
		w = &place{top: top}
		f.places[ws] = w
	}
	w.h, w.stops, w.run = h, stops, w.run+1
	o := w.opened()
	f.mu.Unlock()
	_, _ = f.conn.Request(module.WorkspacesSubject, mustJSON(o), module.HostWait)
	return func() {
		f.mu.Lock()
		stops := w.stops
		w.h, w.stops = nil, nil
		f.mu.Unlock()
		stopEach(stops)
	}
}

// stopEach runs each of stops.
func stopEach(stops []func()) {
	for _, stop := range stops {
		stop()
	}
}

// handler gives the handler of op on the bus h of the workspace ws.
func (f *forward) handler(op, ws string, h sio.Hub) func([]byte) []byte {
	return func(b []byte) []byte {
		var o module.Op
		var r module.OpReply
		err := json.Unmarshal(b, &o)
		if err == nil {
			r, err = f.do(op, ws, o, h)
		}
		if err != nil {
			r = module.ErrorReply(err)
		}
		return mustJSON(r)
	}
}

// do does the operation op of the ask o on the bus h of the workspace ws, as the instance o names.
func (f *forward) do(op, ws string, o module.Op, h sio.Hub) (r module.OpReply, err error) {
	if op == module.OpUnwatch || op == module.OpUnanswer {
		f.drop(func(id string, _ keep) bool { return id == o.ID })
		return r, nil
	}
	if !slices.Contains(f.modules, o.Instance) { // no part speaks for another module
		// Whoever asked may take the refusal for "no answer", so the person hears of the fault too.
		f.host.Finding(faultFinding(string(errid.HubModuleOther), o.Instance, "warning",
			"a part of the module host asked for "+o.Name+" as the module "+o.Instance+", which does not run there"))
		return r, refused(errid.HubModuleOther, "the module host runs no module "+o.Instance,
			"a forwarded operation acts as a module of the module host: "+strings.Join(f.modules, ", "),
			"open the port of a module that the module host runs, or give the module a part (module.yaml part: true)")
	}
	if op == module.OpRecord {
		return f.record(ws, o, h)
	}
	p, err := h.Port(o.Instance)
	if err != nil {
		return r, err
	}
	ms, err := module.DecodeAll(o.Messages) // none but in a write, a change and a call
	if err != nil {
		return r, err
	}
	var v sio.Value
	var stop func()
	switch op {
	case module.OpRead:
		v, err = p.Read(o.Name, o.Groups...)
		r = module.ValueReply(v)
	case module.OpCount:
		v, err = p.Count(o.Name)
		r = module.ValueReply(v)
	case module.OpWrite:
		err = p.Write(o.Name, ms...)
	case module.OpChange:
		err = p.Change(o.Name, o.Groups, func([]msg.Message) ([]msg.Message, error) { return ms, nil })
	case module.OpCall:
		if len(ms) != 1 {
			return r, errors.New("a call takes one ask")
		}
		if ms, err = p.Call(o.Name, ms[0]); err == nil {
			r.Messages, err = module.EncodeAll(ms)
		}
	case module.OpWatch:
		stop, err = p.Watch(o.Name, func(v sio.Value) {
			_ = f.conn.Publish(module.EventSubject(o.ID), mustJSON(module.ValueReply(v)))
		})
		if err == nil {
			f.keep(o.ID, keep{stop: stop})
		}
	case module.OpAnswer:
		serves := ws + " " + o.Name
		f.mu.Lock()
		gone := f.gone // the process that asks for this responder
		f.mu.Unlock()
		f.drop(func(_ string, k keep) bool { return k.serves == serves }) // a late word of a process that ended does not keep the new one out
		stop, err = p.Answer(o.Name, func(ask msg.Message) ([]msg.Message, error) { return f.ask(o.ID, ask, askLimit(h, o.Name), gone) })
		if err == nil {
			f.keep(o.ID, keep{stop, serves})
		}
	default:
		err = errors.New("no operation " + op)
	}
	return r, err
}

// ask gives an ask to the responder id of the module host and waits for its answer, or for the end of its process. How long
// a caller waits is the caller's matter; the bus tells when a part is stuck, and the daemon then ends the process.
func (f *forward) ask(id string, ask msg.Message, limit time.Duration, gone chan struct{}) ([]msg.Message, error) {
	b, err := msg.Encode(ask)
	if err != nil {
		return nil, err
	}
	b, cut, err := askUntil(gone, func() ([]byte, error) { return f.conn.Request(module.AskSubject(id), b, limit) })
	if cut {
		err = stoppedRefusal("the module")
	}
	var r module.OpReply
	if err == nil {
		err = json.Unmarshal(b, &r)
	}
	if err == nil {
		err = r.Err()
	}
	if err != nil {
		return nil, err
	}
	return module.DecodeAll(r.Messages)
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

// drop ends the watches and responders that which names.
func (f *forward) drop(which func(id string, k keep) bool) {
	var stops []func()
	f.mu.Lock()
	for id, k := range f.kept {
		if which(id, k) {
			stops = append(stops, k.stop)
			delete(f.kept, id)
		}
	}
	f.mu.Unlock()
	stopEach(stops)
}

// serves says whether the module host answers name in the workspace ws.
func (f *forward) serves(ws, name string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, k := range f.kept {
		if k.serves == ws+" "+name {
			return true
		}
	}
	return false
}

// keep keeps the watch or responder id; an id given twice stops the first.
func (f *forward) keep(id string, k keep) {
	f.mu.Lock()
	old, twice := f.kept[id]
	f.kept[id] = k
	f.mu.Unlock()
	if twice {
		old.stop()
	}
}

// reset ends every watch and responder of the module host's process, and the asks it held: the process ended. The
// next one registers its own; without this it is refused as a second responder of each name.
func (f *forward) reset() {
	f.mu.Lock()
	close(f.gone)
	kept := f.kept
	f.gone, f.kept = make(chan struct{}), map[string]keep{}
	f.mu.Unlock()
	for _, k := range kept {
		k.stop()
	}
}

// close stops every watch and responder of the module host.
func (f *forward) close() { f.reset() }
