package hub

// The hub's side of the module host (MOD1.9.2 P1): in the module host's own account, the hub serves the subjects
// of package module and does each operation on the workspace's bus, as the instance the ask names. That instance is a
// module that the module host runs (MOD1.9.3). The bus checks each operation against the wiring, as it does for a part in
// the daemon. The module host reaches no workspace account (HUB1.4).

import (
	"encoding/json"
	"errors"
	"maps"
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
	mu   sync.Mutex
	list []*forward // in the order of their start
}

func (s *forwards) add(name string, f *forward) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f.name, s.list = name, append(s.list, f)
}

func (s *forwards) all() []*forward {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.list)
}

// reset resets the forward of the component name, when it has one.
func (s *forwards) reset(name string) {
	for _, f := range s.all() {
		if f.name == name {
			f.reset()
		}
	}
}

// serves gives the component that answers name in the workspace ws, "" for none of them.
func (s *forwards) serves(ws, name string) string {
	for _, f := range s.all() {
		if f.serves(ws, name) {
			return f.name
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
	name    string // the component of its program
	conn    Conn
	host    Host
	modules []string              // the modules that the module host runs: an operation acts as one of them
	wants   func(top string) bool // says whether the parts start in the workspace of top; nil: in each
	mu      sync.Mutex
	wss     map[string]module.Opened // the workspaces open now, by name
	runs    map[string]int           // workspace -> how often its starters ran
	serving map[string]serving       // by the id of the watch or the responder
	records openRecords
	gone    chan struct{} // closed when the module host's process ended
}

// serving is a watch or a responder of the module host: its stop, and of a responder its workspace and name.
type serving struct {
	name string
	stop func()
}

// newForward serves the subjects of the module host, which runs modules, on conn, for the daemon's host h; the starter of each
// workspace comes from f.starter, which the caller gives h.Each.
func newForward(conn Conn, h Host, modules []string) (*forward, error) {
	f := &forward{conn: conn, host: h, modules: modules, wss: map[string]module.Opened{}, runs: map[string]int{},
		serving: map[string]serving{}, gone: make(chan struct{})}
	serve := map[string]func([]byte) []byte{
		module.ListSubject:  func([]byte) []byte { return mustJSON(f.list()) },
		module.OpenSubject:  f.openTop,
		module.TouchSubject: func([]byte) []byte { h.Touch(); return nil },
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
	return slices.AppendSeq([]module.Opened{}, maps.Values(f.wss))
}

// openTop opens the workspace of the top folder the ask names.
func (f *forward) openTop(b []byte) []byte {
	var o module.Opened
	if json.Unmarshal(b, &o) == nil && o.Top != "" {
		if h, ok := f.host.Workspace(o.Top); ok {
			return mustJSON(openedAt(o.Top, h, 0))
		}
	}
	return mustJSON(module.Opened{})
}

// openedAt names the workspace of top and its hub h to the module host: the waits that its contracts declare, by request, and
// the requests whose asks run beside each other.
func openedAt(top string, h sio.Hub, run int) module.Opened {
	o := module.Opened{Top: top, Workspace: Workspace(top), Run: run, Waits: map[string]time.Duration{}}
	for name, n := range namesOf(h) {
		if n.Wait > 0 {
			o.Waits[name] = n.Wait
		}
		if n.Each {
			o.Each = append(o.Each, name)
		}
	}
	return o
}

// namesOf gives the names of the hub h; none for a hub that is no bus of the daemon.
func namesOf(h sio.Hub) msg.Names {
	if k, ok := h.(keptBus); ok {
		return k.b.names
	}
	return nil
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
		serve := f.conn.Subscribe
		if op == module.OpCall || op == module.OpRecord { // a call can take minutes: it does not hold the calls behind it
			serve = func(subject string, fn func([]byte) []byte) (func(), error) {
				return module.SubscribeEach(f.conn, subject, fn)
			}
		}
		if stop, err := serve(module.OpSubject(op, ws), f.handler(op, ws, h)); err == nil {
			stops = append(stops, stop)
		}
	}
	_ = f.conn.Flush()
	f.mu.Lock()
	f.runs[ws]++
	o := openedAt(top, h, f.runs[ws])
	f.wss[ws] = o
	f.mu.Unlock()
	_, _ = f.conn.Request(module.WorkspacesSubject, mustJSON(o), module.HostWait)
	return func() {
		f.mu.Lock()
		delete(f.wss, ws)
		f.mu.Unlock()
		for _, s := range stops {
			s()
		}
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
			return mustJSON(module.ErrorReply(err))
		}
		return mustJSON(r)
	}
}

// do does the operation op of the ask o on the bus h of the workspace ws, as the instance o names.
func (f *forward) do(op, ws string, o module.Op, h sio.Hub) (none module.OpReply, err error) {
	if op == module.OpUnwatch || op == module.OpUnanswer {
		f.end(func(id string, _ serving) bool { return id == o.ID })
		return none, nil
	}
	if !slices.Contains(f.modules, o.Instance) { // no part speaks for another module
		// Whoever asked may take the refusal for "no answer", so the person hears of the fault too.
		f.host.Finding(faultFinding(string(errid.HubModuleOther), o.Instance, "warning",
			"a part of the module host asked for "+o.Name+" as the module "+o.Instance+", which does not run there"))
		return none, refused(errid.HubModuleOther, "the module host runs no module "+o.Instance,
			"a forwarded operation acts as a module of the module host: "+strings.Join(f.modules, ", "),
			"open the port of a module that the module host runs, or give the module a part (module.yaml part: true)")
	}
	if op == module.OpRecord {
		return f.record(ws, o, h)
	}
	p, err := h.Port(o.Instance)
	if err != nil {
		return none, err
	}
	ms, err := module.DecodeAll(o.Messages)
	if err != nil {
		return none, err
	}
	switch op {
	case module.OpRead:
		v, err := p.Read(o.Name, o.Groups...)
		return module.ValueReply(v), err
	case module.OpCount:
		v, err := p.Count(o.Name)
		return module.ValueReply(v), err
	case module.OpWrite:
		return none, p.Write(o.Name, ms...)
	case module.OpChange:
		return none, p.Change(o.Name, o.Groups, func([]msg.Message) ([]msg.Message, error) { return ms, nil })
	case module.OpCall:
		if len(ms) != 1 {
			return none, errors.New("a call takes one ask")
		}
		out, err := p.Call(o.Name, ms[0])
		if err != nil {
			return none, err
		}
		raw, err := module.EncodeAll(out)
		return module.OpReply{Messages: raw}, err
	case module.OpWatch:
		stop, err := p.Watch(o.Name, func(v sio.Value) {
			_ = f.conn.Publish(module.EventSubject(o.ID), mustJSON(module.ValueReply(v)))
		})
		if err == nil {
			f.keep(o.ID, serving{stop: stop})
		}
		return none, err
	case module.OpAnswer:
		f.mu.Lock()
		gone := f.gone // the process that asks for this responder
		f.mu.Unlock()
		name := ws + " " + o.Name
		f.end(func(_ string, s serving) bool { return s.name == name }) // a late word of a process that ended does not keep the new one out
		stop, err := p.Answer(o.Name, func(ask msg.Message) ([]msg.Message, error) {
			return f.ask(o.ID, ask, askLimit(h, o.Name), gone)
		})
		if err == nil {
			f.keep(o.ID, serving{name, stop})
		}
		return none, err
	}
	return none, errors.New("no operation " + op)
}

// ask gives an ask to the responder id of the module host and waits for its answer, or for the end of its process. How long a
// caller waits is the caller's matter; the bus tells when a part is stuck, and the daemon then ends the process.
func (f *forward) ask(id string, ask msg.Message, limit time.Duration, gone chan struct{}) ([]msg.Message, error) {
	b, err := msg.Encode(ask)
	if err != nil {
		return nil, err
	}
	b, err = orGone(gone, func() ([]byte, error) { return f.conn.Request(module.AskSubject(id), b, limit) })
	if errors.Is(err, errGone) {
		return nil, refused(errid.HubModuleStopped, "the module stopped while it answered; ask again", "a module answers each ask it takes",
			"ask again; the hub starts the module again")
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

// errGone: the process that was asked ended before it answered.
var errGone = errors.New("the process ended before it answered")

// orGone gives what ask gives, or errGone once gone closes: nobody answers then, and the ask would wait for its whole time.
func orGone(gone <-chan struct{}, ask func() ([]byte, error)) ([]byte, error) {
	var b []byte
	var err error
	done := make(chan struct{})
	go func() { b, err = ask(); close(done) }()
	select {
	case <-done:
		return b, err
	case <-gone:
		return nil, errGone
	}
}

// askLimit gives how long the hub waits for a part of the module host that answers name on the hub h: a little longer
// than the part may take, so the watch on the responder says first that it is stuck.
func askLimit(h sio.Hub, name string) time.Duration { return stuckAfter(namesOf(h)[name]) + PartWait }

// serves says whether the module host answers name in the workspace ws.
func (f *forward) serves(ws, name string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, s := range f.serving {
		if s.name == ws+" "+name {
			return true
		}
	}
	return false
}

// keep keeps the watch or responder id; an id given twice stops the first.
func (f *forward) keep(id string, s serving) {
	f.end(func(x string, _ serving) bool { return x == id })
	f.mu.Lock()
	defer f.mu.Unlock()
	f.serving[id] = s
}

// end stops each watch and responder that is meant.
func (f *forward) end(meant func(id string, s serving) bool) {
	var stops []func()
	f.mu.Lock()
	maps.DeleteFunc(f.serving, func(id string, s serving) bool {
		if !meant(id, s) {
			return false
		}
		stops = append(stops, s.stop)
		return true
	})
	f.mu.Unlock()
	for _, stop := range stops {
		stop()
	}
}

// reset ends every watch and responder of the module host's process, and the asks it held: the process ended. The
// next one registers its own; without this it is refused as a second responder of each name.
func (f *forward) reset() {
	f.mu.Lock()
	close(f.gone)
	f.gone = make(chan struct{})
	f.mu.Unlock()
	f.end(func(string, serving) bool { return true })
}

// close stops every watch and responder of the module host.
func (f *forward) close() { f.reset() }
