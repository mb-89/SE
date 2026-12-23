package module

// The module host (MOD1.9.2, MOD1 D2): a module's part runs in a process of its own and reaches each workspace
// through the hub. The hub forwards: it serves the subjects of this file in the module host's own account and
// does each operation on the workspace's bus as the module's instance (P1). The module host reaches no workspace
// account (HUB1.4).

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/msg"
)

// Host is what a part gets: in the daemon, from the daemon itself; in the module host, from the forwarded
// subjects (Remote). One part runs in either place.
type Host struct {
	// Workspace gives the hub of the workspace whose top folder is top. A workspace the hub has not seen is
	// registered first; false when that fails.
	Workspace func(top string) (sio.Hub, bool)
	// Touch marks a call through the part as activity: the hub does not stop idle under it (AB1.5 H11).
	Touch func()
	// Finding keeps a finding of the machine, such as a taken port (DEC-U81, HUB1.9). The daemon writes its machine
	// findings into every workspace it opens. A finding with the ID of a kept one replaces it.
	Finding func(msg.Finding)
	// Clear removes the machine finding with the ID id from every workspace.
	Clear func(id string)
	// Session tells the daemon that the harness session id is open (true) or ended (false). While a session is open,
	// the daemon does not stop idle (HUB1.11).
	Session func(id string, open bool)
	// Each runs start for each workspace bus the daemon opens, now and later, before the bus is given out (PS3.7).
	// The stop that start gives runs before start runs again for the workspace, whose folder or values are new, and in
	// the daemon also at its end.
	Each func(start func(top string, h sio.Hub) (stop func()))
	// Last runs start once every part of the process has started, and its stop before the stop of any part: a door that
	// takes calls from outside, for the others answer them. nil in the daemon, whose parts take none (MOD1.12).
	Last func(start func() (stop func(), err error))
	// Hand gives data to the program to, which runs other parts of SE, and gives its answer (Take). It waits at most limit, and
	// for a program that starts again as long as that takes; the end of the program ends the wait. nil in the daemon.
	Hand func(to string, data []byte, limit time.Duration) ([]byte, error)
	// Take answers what another program hands to this one. One part of a program takes it. nil in the daemon.
	Take func(fn func(data []byte) []byte) error
	// Env is the environment of the part's process (MOD1.9.2).
	Env map[string]string
	// Memory is what the process remembers of the files of the projects; nil: nothing.
	Memory *files.Memory
}

// IsProject says whether top holds an SE project (C13), by what the process remembers of its files.
func (h Host) IsProject(top string) bool {
	return sio.IsProject(files.Real{Root: top, Memory: h.Memory})
}

// Part is a module's part: its entry point Run(h Host) (MOD1.9.2 H2). stop ends the part with its process.
type Part func(h Host) (stop func(), err error)

// HostName is the name of the module host in the install record and in its account (MOD1.9.2).
const HostName = "modules"

// GuardName is the program that runs the guard and its door (Manifest.Host). It has a process of its own, so that no fault of
// another part, in whatever project, leaves a tool call unchecked.
const GuardName = "guard"

// The subjects of the module host, in its own account.
const (
	// WorkspacesSubject names each workspace the hub opens, as a request: the module host answers once the starters
	// of its parts ran, so a client's first ask finds their responders (PS3.7).
	WorkspacesSubject = "host.workspaces"
	ListSubject       = "host.list"    // the workspaces open now
	OpenSubject       = "host.open"    // opens the workspace of a top folder
	TouchSubject      = "host.touch"   // Host.Touch
	FindingSubject    = "host.finding" // Host.Finding and Host.Clear, as Told
	SessionSubject    = "host.session" // Host.Session
	// StandSubject carries what the hub has open: the module host keeps the last one, and gives it to the hub that it
	// starts after a crash. It means nothing to the module host.
	StandSubject = "host.stand"
	// StopSubject asks the module host to stop its parts, and is answered once they have: the hub is about to end, and what
	// a part took from outside gets its answer first (MOD1.12).
	StopSubject = "host.stop"
	// HandSubject carries a Handed to the hub, and TakeSubject its data to the program that it names.
	HandSubject = "host.hand"
	TakeSubject = "host.take"
)

// The operations on a workspace's bus: host.<op>.<workspace>.
const (
	OpRead     = "read"
	OpCount    = "count"
	OpWrite    = "write"
	OpChange   = "change"
	OpWatch    = "watch"
	OpUnwatch  = "unwatch"
	OpCall     = "call"
	OpAnswer   = "answer"
	OpUnanswer = "unanswer"
	// OpRecord is an operation on the records of the workspace (sio.Recorder): Op.Name is one of the Record names.
	OpRecord = "record"
)

// The operations on the records.
const (
	RecordOpen   = "open" // makes what is not there
	RecordGet    = "get"
	RecordPut    = "put"
	RecordDelete = "delete"
	RecordKeys   = "keys"
	RecordAppend = "append"
	RecordRead   = "read" // the lines come as Lines on EventSubject(Op.ID)
)

// Lines are a piece of the lines that a read of a stream gives. End says that it is the last one; Error why it is.
type Lines struct {
	Lines []string `json:"lines,omitempty"`
	End   bool     `json:"end,omitempty"`
	Error string   `json:"error,omitempty"`
}

// Ops gives the operations the hub forwards.
func Ops() []string {
	return []string{OpRead, OpCount, OpWrite, OpChange, OpWatch, OpUnwatch, OpCall, OpAnswer, OpUnanswer, OpRecord}
}

// OpSubject gives the subject of op in workspace: host.<op>.<workspace>.
func OpSubject(op, workspace string) string { return "host." + op + "." + workspace }

// EventSubject is where the hub publishes the values of the watch id.
func EventSubject(id string) string { return "host.event." + id }

// AskSubject is where the hub asks the responder id for its answer.
func AskSubject(id string) string { return "host.ask." + id }

// HostWait is how long the module host waits for the hub's answer: longer than a part's call (hub.PartWait).
const HostWait = 3 * time.Second

// Op is the ask of an operation: the instance whose port acts, the name, the groups of a set, the messages and the
// id of a watch or a responder.
type Op struct {
	Instance string            `json:"instance"`
	Name     string            `json:"name"`
	Groups   []string          `json:"groups,omitempty"`
	Messages []json.RawMessage `json:"messages,omitempty"`
	ID       string            `json:"id,omitempty"`
	Records  *sio.RecordNames  `json:"records,omitempty"` // of OpRecord, with its key and data
	Key      string            `json:"key,omitempty"`
	Data     []byte            `json:"data,omitempty"`
}

// OpReply is the answer of an operation, and the value of a watch: the messages, the flags of a value, and the
// refusal or the error.
type OpReply struct {
	Messages []json.RawMessage `json:"messages,omitempty"`
	Counts   map[string]int    `json:"counts,omitempty"`
	Provided bool              `json:"provided,omitempty"`
	Unknown  bool              `json:"unknown,omitempty"`
	Missing  []string          `json:"missing,omitempty"`
	Fixture  string            `json:"fixture,omitempty"`
	Data     []byte            `json:"data,omitempty"` // of OpRecord, with the number of the entry, the keys, and None: no such key
	Number   uint64            `json:"number,omitempty"`
	Keys     []string          `json:"keys,omitempty"`
	None     bool              `json:"none,omitempty"`
	Refused  *msg.Refusal      `json:"refused,omitempty"`
	Error    string            `json:"error,omitempty"`
}

// Opened names a workspace: its top folder and its name. Run counts the starts of its parts: a higher one starts them
// again, as the folder or the values of the workspace are new. Waits are the waits that the contracts declare for the
// requests of the workspace, by name; a request that declares none is not in it.
type Opened struct {
	Top       string                   `json:"top"`
	Workspace string                   `json:"workspace"`
	Run       int                      `json:"run,omitempty"`
	Waits     map[string]time.Duration `json:"waits,omitempty"`
	Each      []string                 `json:"each,omitempty"` // the requests whose asks run beside each other
}

// Handed is what one program of SE hands to another (Host.Hand). It is of no workspace: a hook can come from any folder.
type Handed struct {
	To    string        `json:"to"`
	Data  []byte        `json:"data"`
	Limit time.Duration `json:"limit"`
}

// Told is a finding that a part tells, or the id of one that it clears. Both go over one subject: over two, a clear could
// arrive before its finding, which then stays.
type Told struct {
	Finding msg.Finding `json:"finding,omitzero"`
	Clear   string      `json:"clear,omitempty"`
}

// Session is the message on SessionSubject.
type Session struct {
	ID   string `json:"id"`
	Open bool   `json:"open"`
}

// Link is the module host's connection to its account: the hub's Conn has these methods.
type Link interface {
	Publish(subject string, data []byte) error
	Subscribe(subject string, fn func(data []byte) []byte) (stop func(), err error)
	Request(subject string, data []byte, timeout time.Duration) ([]byte, error)
}

// SubscribeEach subscribes to subject with fn; on a link that can, each message runs in a goroutine of its own, so a slow
// one does not hold those behind it.
func SubscribeEach(l Link, subject string, fn func(data []byte) []byte) (stop func(), err error) {
	if e, ok := l.(interface {
		SubscribeEach(string, func([]byte) []byte) (func(), error)
	}); ok {
		return e.SubscribeEach(subject, fn)
	}
	return l.Subscribe(subject, fn)
}

// EncodeAll writes ms as raw JSON messages.
func EncodeAll(ms []msg.Message) ([]json.RawMessage, error) {
	out := make([]json.RawMessage, 0, len(ms))
	for _, m := range ms {
		b, err := msg.Encode(m)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

// DecodeAll reads raw JSON messages.
func DecodeAll(raw []json.RawMessage) ([]msg.Message, error) {
	out := make([]msg.Message, 0, len(raw))
	for _, b := range raw {
		m, err := msg.Decode(b)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// ErrorReply gives the reply of err: a *msg.Refusal as it is, any other error as its text.
func ErrorReply(err error) OpReply {
	var r *msg.Refusal
	if errors.As(err, &r) {
		return OpReply{Refused: r}
	}
	return OpReply{Error: err.Error()}
}

// Err gives the error of a reply, or nil.
func (r OpReply) Err() error {
	if r.None {
		return sio.ErrNoKey
	}
	if r.Refused != nil {
		return r.Refused
	}
	if r.Error != "" {
		return errors.New(r.Error)
	}
	return nil
}

// Remote gives the Host of a module host from its link to its account (P1). env is the process environment.
func Remote(l Link, env map[string]string) Host {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	r := &remote{l: l, opens: map[string]*openPlace{}, prefix: hex.EncodeToString(b)}
	return Host{
		Workspace: r.workspace,
		Touch:     func() { _ = l.Publish(TouchSubject, nil) },
		Finding:   func(f msg.Finding) { _ = l.Publish(FindingSubject, mustJSON(Told{Finding: f})) },
		Clear:     func(id string) { _ = l.Publish(FindingSubject, mustJSON(Told{Clear: id})) },
		Session: func(id string, open bool) { // with an answer: a hub that ends knows of it before the parts have stopped
			_, _ = l.Request(SessionSubject, mustJSON(Session{ID: id, Open: open}), HostWait)
		},
		Each: r.each,
		Hand: r.hand,
		Take: func(fn func([]byte) []byte) error { _, err := SubscribeEach(l, TakeSubject, fn); return err },
		Env:  env,
	}
}

// hand asks the hub to give data to the program to.
func (r *remote) hand(to string, data []byte, limit time.Duration) ([]byte, error) {
	b, err := r.l.Request(HandSubject, mustJSON(Handed{To: to, Data: data, Limit: limit}), limit+HostWait)
	if err != nil {
		return nil, err
	}
	var a OpReply
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, err
	}
	return a.Data, a.Err()
}

// remote is the module host's side of Host.
type remote struct {
	l      Link
	mu     sync.Mutex // held for a moment only: no starter runs under it
	starts []func(top string, h sio.Hub) func()
	opens  map[string]*openPlace // the workspaces open now, by name
	once   sync.Once
	prefix string       // makes the ids of this process unique on the machine
	ids    atomic.Int64 // numbers the watches and responders
}

// newID gives a new id for a watch or a responder.
func (r *remote) newID() string { return r.prefix + "-" + strconv.FormatInt(r.ids.Add(1), 10) }

// workspace asks the hub to open the workspace of top, and waits for the parts of this process there: a hook that comes first
// meets the guard.
func (r *remote) workspace(top string) (sio.Hub, bool) {
	if top == "" {
		return nil, false
	}
	b, err := r.l.Request(OpenSubject, mustJSON(Opened{Top: top}), HostWait)
	var o Opened
	if err != nil || json.Unmarshal(b, &o) != nil || o.Workspace == "" {
		return nil, false
	}
	r.mu.Lock()
	w := r.opens[o.Workspace]
	r.mu.Unlock()
	if w != nil {
		AtMost(partsWait, func() { r.start(w) }) // it ends once each part has started there
	}
	return remoteHub{r: r, ws: o}, true
}

// partsWait is how long who asks for a workspace waits for the parts that start in it: a hook waits 2 s in all.
const partsWait = 1500 * time.Millisecond

// each adds start and runs it for each workspace open now and later. It waits for none of those open now, which start side by
// side: with many projects the door would open late (workspace). The first call listens for the
// workspaces, then asks for those open already.
func (r *remote) each(start func(top string, h sio.Hub) func()) {
	r.mu.Lock()
	r.starts = append(r.starts, start)
	opens := slices.Collect(maps.Values(r.opens))
	r.mu.Unlock()
	for _, w := range opens {
		go r.start(w)
	}
	r.once.Do(func() {
		_, _ = r.l.Subscribe(WorkspacesSubject, func(b []byte) []byte {
			var o Opened
			if json.Unmarshal(b, &o) == nil {
				r.opened(o)
			}
			return []byte("{}")
		})
		b, err := r.l.Request(ListSubject, nil, HostWait)
		var os []Opened
		if err == nil && json.Unmarshal(b, &os) == nil {
			for _, o := range os {
				if w := r.place(o); w != nil {
					go r.start(w)
				}
			}
		}
	})
}

// openPlace is a workspace in the module host.
type openPlace struct {
	now   Opened     // the last word of the hub (remote.mu held)
	mu    sync.Mutex // held while its starters or its stops run
	run   int        // the run of the starters that ran
	ran   int        // how many of remote.starts ran in it
	stops []func()
}

// opened runs every starter for the workspace o, once for each run of it.
func (r *remote) opened(o Opened) {
	if w := r.place(o); w != nil {
		r.start(w)
	}
}

// place takes the word o of the hub and gives its workspace; nil: it says nothing new.
func (r *remote) place(o Opened) *openPlace {
	r.mu.Lock()
	defer r.mu.Unlock()
	w := r.opens[o.Workspace]
	if o.Workspace == "" || w != nil && o.Run <= w.now.Run {
		return nil
	}
	if w == nil {
		w = &openPlace{}
		r.opens[o.Workspace] = w
	}
	w.now = o
	return w
}

// start runs the starters that did not run in the last run of the workspace w; those of an older run stop first. It
// waits for them as long as the hub does: a project on a disk that does not answer holds no other project.
func (r *remote) start(w *openPlace) {
	AtMost(HostWait, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		r.mu.Lock()
		o, starts := w.now, slices.Clone(r.starts)
		r.mu.Unlock()
		if o.Run != w.run {
			for _, stop := range slices.Backward(w.stops) {
				r.guarded(o.Top, "stops", stop)
			}
			w.stops, w.ran, w.run = nil, 0, o.Run
		}
		for ; w.ran < len(starts); w.ran++ {
			r.guarded(o.Top, "starts", func() {
				if stop := starts[w.ran](o.Top, remoteHub{r: r, ws: o}); stop != nil {
					w.stops = append(w.stops, stop)
				}
			})
		}
	})
}

// guarded runs fn, in which a part starts or stops in the project at top. A panic of it ends there, and the hub hears of it:
// the parts after it, and those of the other projects, run in this process too.
func (r *remote) guarded(top, does string, fn func()) {
	err := Caught(fn)
	if err == nil {
		return
	}
	_ = r.l.Publish(FindingSubject, mustJSON(Told{Finding: Broke(does, top, err)}))
}

// Broke gives the finding of a part that broke with err at what it does in the project at top.
func Broke(does, top string, err error) msg.Finding {
	rule := string(errid.HubPartPanic)
	return msg.Finding{ID: rule + "@" + does + "@" + top, Rule: rule, Severity: "critical",
		Cause:       "a part of SE broke as it " + does + " in " + top + ": " + err.Error(),
		Expectation: "each part of SE serves each project while SE runs", Remedy: "report this text as a fault of SE; if it stays, run RUNME setup repair",
		Link: "se help " + rule}
}

// remoteHub is a workspace's hub through the forwarded subjects.
type remoteHub struct {
	r  *remote
	ws Opened
}

func (h remoteHub) Port(instance string) (sio.HubPort, error) {
	return remotePort{r: h.r, ws: h.ws, instance: instance}, nil
}

func (remoteHub) Close() {}

// remotePort is an instance's port in a workspace through the forwarded subjects.
type remotePort struct {
	r        *remote
	ws       Opened
	instance string
}

// do asks the hub for op and gives its reply. A call waits longer than the hub waits for the answer.
func (p remotePort) do(op string, o Op) (OpReply, error) {
	o.Instance = p.instance
	wait := HostWait
	if op == OpCall {
		wait += p.ws.Waits[o.Name]
	}
	b, err := p.r.l.Request(OpSubject(op, p.ws.Workspace), mustJSON(o), wait)
	if err != nil {
		return OpReply{}, err
	}
	var r OpReply
	if err := json.Unmarshal(b, &r); err != nil {
		return OpReply{}, err
	}
	return r, r.Err()
}

func (p remotePort) Write(name string, ms ...msg.Message) error {
	return p.write(OpWrite, Op{Name: name}, ms)
}

// write asks the hub for op with ms.
func (p remotePort) write(op string, o Op, ms []msg.Message) error {
	raw, err := EncodeAll(ms)
	if err != nil {
		return err
	}
	o.Messages = raw
	_, err = p.do(op, o)
	return err
}

func (p remotePort) Change(name string, groups []string, fn func([]msg.Message) ([]msg.Message, error)) error {
	v, err := p.Read(name, groups...)
	if err != nil {
		return err
	}
	ms, err := fn(v.Messages)
	if err != nil {
		return err
	}
	return p.write(OpChange, Op{Name: name, Groups: groups}, ms)
}

func (p remotePort) Read(name string, groups ...string) (sio.Value, error) {
	return p.value(OpRead, Op{Name: name, Groups: groups})
}

func (p remotePort) Count(name string) (sio.Value, error) { return p.value(OpCount, Op{Name: name}) }

// value asks the hub for op and gives the value in its reply.
func (p remotePort) value(op string, o Op) (sio.Value, error) {
	r, err := p.do(op, o)
	if err != nil {
		return sio.Value{}, err
	}
	return valueOf(o.Name, r)
}

func (p remotePort) Call(name string, ask msg.Message) ([]msg.Message, error) {
	raw, err := EncodeAll([]msg.Message{ask})
	if err != nil {
		return nil, err
	}
	r, err := p.do(OpCall, Op{Name: name, Messages: raw})
	if err != nil {
		return nil, err
	}
	return DecodeAll(r.Messages)
}

func (p remotePort) Watch(name string, fn func(sio.Value)) (func(), error) {
	return p.serve(name, OpWatch, OpUnwatch, EventSubject, false, func(b []byte) []byte {
		var r OpReply
		if json.Unmarshal(b, &r) == nil {
			if v, err := valueOf(name, r); err == nil {
				p.r.guarded(p.ws.Top, "reads "+name, func() { fn(v) })
			}
		}
		return nil
	})
}

func (p remotePort) Answer(name string, fn func(ask msg.Message) ([]msg.Message, error)) (func(), error) {
	return p.serve(name, OpAnswer, OpUnanswer, AskSubject, slices.Contains(p.ws.Each, name), func(b []byte) []byte {
		ask, err := msg.Decode(b)
		if err != nil {
			return mustJSON(ErrorReply(err))
		}
		var ms []msg.Message
		if broke := Caught(func() { ms, err = fn(ask) }); broke != nil { // one bad ask ends no other part
			err = broke
		}
		if err != nil {
			return mustJSON(ErrorReply(err))
		}
		raw, err := EncodeAll(ms)
		if err != nil {
			return mustJSON(ErrorReply(err))
		}
		return mustJSON(OpReply{Messages: raw})
	})
}

// serve subscribes handle to the subject of a new id, then asks the hub for op on name with that id. Its stop asks
// for undo and ends the subscription. each runs the messages beside each other.
func (p remotePort) serve(name, op, undo string, subject func(id string) string, each bool,
	handle func([]byte) []byte) (func(), error) {
	id := p.r.newID()
	subscribe := p.r.l.Subscribe
	if each {
		subscribe = func(s string, fn func([]byte) []byte) (func(), error) { return SubscribeEach(p.r.l, s, fn) }
	}
	stopSub, err := subscribe(subject(id), handle)
	if err != nil {
		return nil, err
	}
	if _, err := p.do(op, Op{Name: name, ID: id}); err != nil {
		stopSub()
		return nil, err
	}
	return func() { _, _ = p.do(undo, Op{Name: name, ID: id}); stopSub() }, nil
}

// valueOf gives the value of name in the reply r.
func valueOf(name string, r OpReply) (sio.Value, error) {
	ms, err := DecodeAll(r.Messages)
	if err != nil {
		return sio.Value{}, err
	}
	return sio.Value{Name: name, Messages: ms, Counts: r.Counts, Provided: r.Provided, Unknown: r.Unknown, Missing: r.Missing, Fixture: r.Fixture}, nil
}

// ValueReply gives the reply that carries the value v.
func ValueReply(v sio.Value) OpReply {
	raw, err := EncodeAll(v.Messages)
	if err != nil {
		return ErrorReply(err)
	}
	return OpReply{Messages: raw, Counts: v.Counts, Provided: v.Provided, Unknown: v.Unknown, Missing: v.Missing, Fixture: v.Fixture}
}

// RunHost is the module host's main (MOD1.9.2): lock, join the hub as the module HostName, start the named parts
// with a Host from the forwarded subjects, say hello, and wait for the end of the connection. A name that parts
// lacks ends it. It gives the exit code as Run does.
//
// orphan (nil: none) is called when the hub ended and left this process: a hub that ends in order ends it first. It
// gets the last word of StandSubject.
func RunHost(s Sys, parts map[string]Part, names []string, orphan func(stand []byte)) int {
	for _, n := range names {
		if parts[n] == nil {
			return ExitNoHub
		}
	}
	var stand atomic.Pointer[[]byte]
	code := join(s, func(e Endpoints, hello Hello) (func(), error) {
		l, ok := e.(Link)
		if !ok {
			return nil, errors.New("the connection of the module host is no Link")
		}
		if _, err := l.Subscribe(StandSubject, func(b []byte) []byte { stand.Store(&b); return []byte("{}") }); err != nil {
			return nil, err
		}
		h := Remote(l, s.Env)
		var last []func() (func(), error)
		h.Last = func(start func() (func(), error)) { last = append(last, start) }
		var stops []func()
		stopAll := sync.OnceFunc(func() {
			for _, stop := range slices.Backward(stops) {
				stop()
			}
		})
		add := func(stop func(), err error) error {
			if err == nil {
				stops = append(stops, stop)
			}
			return err // the parts that started end with the process
		}
		for _, n := range names {
			if err := add(parts[n](h)); err != nil {
				return nil, err
			}
		}
		for _, start := range last {
			if err := add(start()); err != nil {
				return nil, err
			}
		}
		if _, err := l.Subscribe(StopSubject, func([]byte) []byte { stopAll(); return []byte("{}") }); err != nil {
			return stopAll, err
		}
		return stopAll, e.Publish(HelloSubject, mustJSON(hello))
	})
	if code == 0 && orphan != nil {
		var b []byte
		if p := stand.Load(); p != nil {
			b = *p
		}
		orphan(b)
	}
	return code
}
