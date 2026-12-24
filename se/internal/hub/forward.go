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
	"se/internal/module/host"
	"se/internal/msg"
	"se/internal/resolve"
)

// forwards are the forwards of the programs that run parts, in the order of their start: the module host, and a program for
// each installed module.
type forwards struct {
	mu   sync.Mutex
	list []*forward
}

func (s *forwards) add(name string, f *forward) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f.name, s.list = name, append(s.list, f)
}

func (s *forwards) all() []*forward { s.mu.Lock(); defer s.mu.Unlock(); return slices.Clone(s.list) }

// reset is forward.reset for the component name.
func (s *forwards) reset(name string) {
	for _, f := range s.all() {
		if f.name == name {
			f.reset()
		}
	}
}

// await waits until the parts of each program started in the workspace ws, at most for most: a program that just came says hello before that.
func (s *forwards) await(ws string, most time.Duration) {
	var wg sync.WaitGroup
	for _, f := range s.all() {
		f.mu.Lock()
		o, open := f.wss[ws]
		f.mu.Unlock()
		if open && most > 0 {
			wg.Go(func() { _, _ = f.conn.Request(module.WorkspacesSubject, mustJSON(o), most) })
		}
	}
	wg.Wait()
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

// works asks the program of the component name whether it works in the folder of w. A program that is stuck as a whole does not answer.
func (s *forwards) works(name string, w module.Works) bool {
	for _, f := range s.all() {
		if f.name == name {
			b, err := f.conn.Request(module.WorksSubject, mustJSON(w), PartWait)
			return err == nil && string(b) == "yes"
		}
	}
	return false
}

// names says whether the project of the files f names the installed module under components in its se.yaml.
func names(f sio.Files, module string) bool {
	b, err := f.Read(sio.ProjectFile)
	return err == nil && slices.Contains(resolve.Named(b), module)
}

// unfit gives the finding of a module that is left out for the reason r.
func unfit(r *msg.Refusal) msg.Finding {
	return host.FindingOf(string(errid.HubModuleUnfit), r.Cause, r)
}

// forward serves the module host's account conn for the daemon's host h.
type forward struct {
	name    string // of the component
	conn    Conn
	host    Host
	modules []string              // the modules that the module host runs: an operation acts as one of them
	wants   func(top string) bool // says whether the parts start in the workspace of top; nil: in each
	mu      sync.Mutex
	wss     map[string]module.Opened // the workspaces open now, by name
	runs    map[string]int           // workspace -> how often its starters ran
	kept    map[string]keeping       // the watches and the responders, by id
	records openRecords
	gone    chan struct{} // closed when the module host's process ended
	ended   bool          // the module host was asked to stop its parts
}

// keeping is a watch or a responder of the module host: its stop, and the workspace and the name of a responder.
type keeping struct {
	stop    func()
	answers string
}

// newForward serves the subjects of the module host, which runs modules, on conn, for the daemon's host h; the starter of each
// workspace comes from f.starter, which the caller gives h.Each.
func newForward(conn Conn, h Host, modules []string) (*forward, error) {
	f := &forward{conn: conn, host: h, modules: modules, wss: map[string]module.Opened{}, runs: map[string]int{},
		kept: map[string]keeping{}, gone: make(chan struct{})}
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
	f.mu.Lock()
	f.ended = true
	f.mu.Unlock()
	_, _ = f.conn.Request(module.StopSubject, nil, limit)
}

// list gives the workspaces open now.
func (f *forward) list() []module.Opened {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Collect(maps.Values(f.wss))
}

// openTop opens the workspace of the top folder the ask names.
func (f *forward) openTop(b []byte) []byte {
	var o module.Opened
	if json.Unmarshal(b, &o) == nil && o.Top != "" {
		if h, ok := f.host.Workspace(o.Top); ok {
			at := openedAt(o.Top, h)
			f.mu.Lock()
			at.Run = f.runs[at.Workspace]
			f.mu.Unlock()
			return mustJSON(at)
		}
	}
	return mustJSON(module.Opened{})
}

// openedAt names the workspace of top to the module host, with what the contracts of its hub h say of the requests.
func openedAt(top string, h sio.Hub) module.Opened {
	o := module.Opened{Top: top, Workspace: Workspace(top), Waits: map[string]time.Duration{}}
	if k, ok := h.(keptBus); ok {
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
// and waits for its starters. With no module host the ask ends at once. The stop stops the parts there too: a folder that is gone, as a
// worktree is after its work, may not come back.
func (f *forward) starter(top string, h sio.Hub) func() {
	if f.wants != nil && !f.wants(top) {
		return nil
	}
	o := openedAt(top, h)
	ws := o.Workspace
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
	f.runs[ws]++
	o.Run = f.runs[ws]
	f.wss[ws] = o
	f.mu.Unlock()
	_, _ = f.conn.Request(module.WorkspacesSubject, mustJSON(o), module.HostWait)
	return func() {
		f.mu.Lock()
		f.runs[ws]++
		gone, ended := module.Opened{Top: top, Workspace: ws, Run: f.runs[ws], Gone: true}, f.ended
		f.mu.Unlock()
		if !ended { // first: the parts end their watches and responders through these subjects
			_, _ = f.conn.Request(module.WorkspacesSubject, mustJSON(gone), module.HostWait)
		}
		f.mu.Lock()
		delete(f.wss, ws)
		f.mu.Unlock()
		for _, s := range stops {
			s()
		}
		f.records.drop(ws)
	}
}

// handler gives the handler of op on the bus h of the workspace ws.
func (f *forward) handler(op, ws string, h sio.Hub) func([]byte) []byte {
	return func(b []byte) []byte {
		var o module.Op
		err := json.Unmarshal(b, &o)
		var r module.OpReply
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
func (f *forward) do(op, ws string, o module.Op, h sio.Hub) (none module.OpReply, err error) {
	if op == module.OpUnwatch || op == module.OpUnanswer {
		f.drop(func(id string, _ keeping) bool { return id == o.ID })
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
		return valueReply(p.Read(o.Name, o.Groups...))
	case module.OpCount:
		return valueReply(p.Count(o.Name))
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
		return none, f.keep(o.ID, "", stop, err)
	case module.OpAnswer:
		f.mu.Lock()
		gone := f.gone // the process that asks for this responder
		f.mu.Unlock()
		answers := ws + " " + o.Name
		f.drop(func(_ string, k keeping) bool { return k.answers == answers }) // a late word of a process that ended does not keep the new one out
		stop, err := p.Answer(o.Name, func(ask msg.Message) ([]msg.Message, error) {
			b, err := msg.Encode(ask)
			if err != nil {
				return nil, err
			}
			// How long a caller waits is the caller's matter; the bus tells when a part is stuck, and the daemon then ends the
			// process.
			raw, err := untilGone(gone, func() ([]byte, error) { return f.conn.Request(module.AskSubject(o.ID), b, askLimit(h, o.Name)) })
			if errors.Is(err, errGone) {
				return nil, refused(errid.HubModuleStopped, "the module stopped while it answered; ask again", "a module answers each ask it takes",
					"ask again; the hub starts the module again")
			}
			if err != nil {
				return nil, err
			}
			r, err := module.ReadReply(raw)
			if err != nil {
				return nil, err
			}
			return module.DecodeAll(r.Messages)
		})
		return none, f.keep(o.ID, answers, stop, err)
	}
	return none, errors.New("no operation " + op)
}

// valueReply gives the reply of a read.
func valueReply(v sio.Value, err error) (module.OpReply, error) {
	if err != nil {
		return module.OpReply{}, err
	}
	return module.ValueReply(v), nil
}

// errGone is the error of untilGone.
var errGone = errors.New("the program ended while it had the ask")

// untilGone gives the answer of ask, which asks a program, or errGone when the program ends first.
func untilGone(gone <-chan struct{}, ask func() ([]byte, error)) ([]byte, error) {
	type result struct {
		b   []byte
		err error
	}
	got := make(chan result, 1)
	go func() {
		b, err := ask()
		got <- result{b, err}
	}()
	select {
	case r := <-got:
		if r.err != nil {
			select {
			case <-gone: // the error is that of its end
				return nil, errGone
			default:
			}
		}
		return r.b, r.err
	case <-gone:
		return nil, errGone
	}
}

// askLimit gives how long the hub waits for a part of the module host that answers name on the hub h: longer than the part may
// take while it works, so the watch on the responder says first that it is stuck. The end of its program ends the wait too.
func askLimit(h sio.Hub, name string) time.Duration {
	var n msg.Name
	if k, ok := h.(keptBus); ok {
		n = k.b.names[name]
	}
	return stuckAfter(n) + slowMost + PartWait
}

// serves says whether the module host answers name in the workspace ws.
func (f *forward) serves(ws, name string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, k := range f.kept {
		if k.answers == ws+" "+name {
			return true
		}
	}
	return false
}

// keep keeps the stop of the watch or responder id, which started without err; an id given twice stops the first.
func (f *forward) keep(id, answers string, stop func(), err error) error {
	if err != nil {
		return err
	}
	f.drop(func(old string, _ keeping) bool { return old == id })
	f.mu.Lock()
	f.kept[id] = keeping{stop: stop, answers: answers}
	f.mu.Unlock()
	return nil
}

// drop ends the watches and responders that fit says yes to.
func (f *forward) drop(fit func(id string, k keeping) bool) {
	f.mu.Lock()
	var stops []func()
	for id, k := range f.kept {
		if fit(id, k) {
			stops = append(stops, k.stop)
			delete(f.kept, id)
		}
	}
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
	f.drop(func(string, keeping) bool { return true })
}

// close stops every watch and responder of the module host.
func (f *forward) close() { f.reset() }
