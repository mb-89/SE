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

	sio "se/internal/io"
	"se/internal/io/clock"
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

// The subjects of the module host, in its own account.
const (
	// WorkspacesSubject names each workspace the hub opens, as a request: the module host answers once the starters
	// of its parts ran, so a client's first ask finds their responders (PS3.7).
	WorkspacesSubject = "host.workspaces"
	ListSubject       = "host.list"    // the workspaces open now
	OpenSubject       = "host.open"    // opens the workspace of a top folder
	TouchSubject      = "host.touch"   // Host.Touch
	FindingSubject    = "host.finding" // Host.Finding
	ClearSubject      = "host.clear"   // Host.Clear
	SessionSubject    = "host.session" // Host.Session
	// StandSubject carries what the hub has open: the module host keeps the last one, and gives it to the hub that it
	// starts after a crash. It means nothing to the module host.
	StandSubject = "host.stand"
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
)

// Ops gives the operations the hub forwards.
func Ops() []string {
	return []string{OpRead, OpCount, OpWrite, OpChange, OpWatch, OpUnwatch, OpCall, OpAnswer, OpUnanswer}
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
	r := &remote{l: l, opens: map[string]*openPlace{}, few: make(chan struct{}, startsAtOnce), prefix: hex.EncodeToString(b)}
	return Host{
		Workspace: r.workspace,
		Touch:     func() { _ = l.Publish(TouchSubject, nil) },
		Finding:   func(f msg.Finding) { b, _ := json.Marshal(f); _ = l.Publish(FindingSubject, b) },
		Clear:     func(id string) { _ = l.Publish(ClearSubject, []byte(id)) },
		Session: func(id string, open bool) {
			b, _ := json.Marshal(Session{ID: id, Open: open})
			_ = l.Publish(SessionSubject, b)
		},
		Each: r.each,
		Env:  env,
	}
}

// remote is the module host's side of Host.
type remote struct {
	l      Link
	mu     sync.Mutex // held for a moment only: no starter runs under it
	starts []func(top string, h sio.Hub) func()
	opens  map[string]*openPlace // the workspaces open now, by name
	few    chan struct{}         // startsAtOnce
	once   sync.Once
	prefix string       // makes the ids of this process unique on the machine
	ids    atomic.Int64 // numbers the watches and responders
}

// newID gives a new id for a watch or a responder.
func (r *remote) newID() string { return r.prefix + "-" + strconv.FormatInt(r.ids.Add(1), 10) }

// workspace asks the hub to open the workspace of top.
func (r *remote) workspace(top string) (sio.Hub, bool) {
	if top == "" {
		return nil, false
	}
	b, err := r.l.Request(OpenSubject, mustJSON(Opened{Top: top}), HostWait)
	var o Opened
	if err != nil || json.Unmarshal(b, &o) != nil || o.Workspace == "" {
		return nil, false
	}
	r.opened(o) // its parts here can still start: with many projects the others come behind it
	return remoteHub{r: r, ws: o}, true
}

// startsAtOnce is how many of the workspaces that are open already start at the same time: a call opens its own beside them, and gets its verdict
// before the other projects are there.
const startsAtOnce = 3

// each adds start and runs it for each workspace open now and later. The first call listens for the
// workspaces, then asks for those open already. It waits for none of them: a door that opens after all parts would wait for all projects.
func (r *remote) each(start func(top string, h sio.Hub) func()) {
	r.mu.Lock()
	r.starts = append(r.starts, start)
	opens := slices.Collect(maps.Values(r.opens))
	r.mu.Unlock()
	behind := func(start func()) {
		go func() {
			r.few <- struct{}{}
			defer func() { <-r.few }()
			start()
		}()
	}
	for _, w := range opens {
		behind(func() { r.start(w) })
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
				behind(func() { r.opened(o) })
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

// opened runs every starter for the workspace o, once for each run of it, and comes back when they ran, whoever began them.
func (r *remote) opened(o Opened) {
	r.mu.Lock()
	w := r.opens[o.Workspace]
	if o.Workspace == "" || w != nil && o.Run < w.now.Run {
		r.mu.Unlock()
		return
	}
	if w == nil {
		w = &openPlace{}
		r.opens[o.Workspace] = w
	}
	w.now = o
	r.mu.Unlock()
	r.start(w)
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
				stop()
			}
			w.stops, w.ran, w.run = nil, 0, o.Run
		}
		for ; w.ran < len(starts); w.ran++ {
			if stop := starts[w.ran](o.Top, remoteHub{r: r, ws: o}); stop != nil {
				w.stops = append(w.stops, stop)
			}
		}
	})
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
	return p.serve(name, OpWatch, OpUnwatch, EventSubject, func(b []byte) []byte {
		var r OpReply
		if json.Unmarshal(b, &r) == nil {
			if v, err := valueOf(name, r); err == nil {
				fn(v)
			}
		}
		return nil
	})
}

func (p remotePort) Answer(name string, fn func(ask msg.Message) ([]msg.Message, error)) (func(), error) {
	return p.serve(name, OpAnswer, OpUnanswer, AskSubject, func(b []byte) []byte {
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
// for undo and ends the subscription.
func (p remotePort) serve(name, op, undo string, subject func(id string) string,
	handle func([]byte) []byte) (func(), error) {
	id := p.r.newID()
	stopSub, err := p.r.l.Subscribe(subject(id), handle)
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

// StopWait is how long the parts of a program may take to stop: the door answers the hooks that it took, which wait 2 s at most, and is closed before
// the next hub opens it.
const StopWait = 5 * time.Second

// The waits of a module host at its start and at its end.
const (
	heldFor   = 3 * time.Second // for the lock that the host of the last hub holds
	heldPause = 50 * time.Millisecond
	lostFor   = time.Second // for the end of the connection, which a part can see first
)

// errLost ends the start of a module host whose hub went.
var errLost = errors.New("the hub ended while the parts of the module host started")

// lost says whether the hub of the connection e is gone, nil for one that did not answer: then nobody but this host starts the next one. A hub
// that lives starts the host again.
func lost(e Endpoints) bool {
	if e == nil {
		return true
	}
	select {
	case <-e.Closed():
		return true
	case <-clock.Real{}.After(lostFor):
		return false
	}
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
	var there Endpoints // the connection to the hub; nil: it did not answer
	asked := false      // whether this host had the lock and asked for the hub
	try, dial, c := s.TryLock, s.Dial, clock.Real{}
	s.TryLock = func(path string) (unlock func(), held bool, err error) { // the host of the last hub can still end; while this one waits, it is there for the hub
		end := c.Now().Add(heldFor)
		for unlock, held, err = try(path); held && c.Now().Before(end); unlock, held, err = try(path) {
			c.Sleep(heldPause)
		}
		return unlock, held, err
	}
	s.Dial = func(url, token, service, version string) (Endpoints, error) {
		asked = true
		e, err := dial(url, token, service, version)
		if err == nil {
			there = e
		}
		return e, err
	}
	code := join(s, func(e Endpoints, hello Hello) (func(), error) {
		l, ok := e.(Link)
		if !ok {
			return nil, errors.New("the connection of the module host is no Link")
		}
		if _, err := l.Subscribe(StandSubject, func(b []byte) []byte { stand.Store(&b); return nil }); err != nil {
			return nil, err
		}
		h := Remote(l, s.Env)
		var mu sync.Mutex // the parts start beside the look at the connection
		var stops []func()
		over := false
		stopAll := func() {
			mu.Lock()
			all := stops
			over = true
			mu.Unlock()
			for _, stop := range slices.Backward(all) {
				stop()
			}
		}
		started := make(chan error, 1)
		go func() {
			started <- func() error {
				for _, n := range names {
					stop, err := parts[n](h)
					if err != nil {
						return err
					}
					mu.Lock()
					late := over
					if !late {
						stops = append(stops, stop)
					}
					mu.Unlock()
					if late {
						stop()
						return errLost
					}
				}
				return e.Publish(HelloSubject, mustJSON(hello))
			}()
		}()
		stop := func() { AtMost(StopWait, stopAll) }
		select {
		case err := <-started:
			return stop, err
		case <-e.Closed(): // the hub went: a part that still starts can wait for its answers for long
			return stop, errLost
		}
	})
	if orphan != nil && (code == 0 || code == ExitNoHub && asked && lost(there)) {
		var b []byte
		if p := stand.Load(); p != nil {
			b = *p
		}
		orphan(b)
	}
	return code
}
