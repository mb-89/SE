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
	"se/internal/module/host"
	"se/internal/msg"
)

// Host and Part are what a part of a module knows of the process it runs in.
type (
	Host = host.Host
	Part = host.Part
)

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
	// StopSubject asks the module host to stop its parts, and is answered once they have: the hub is about to end, and what
	// a part took from outside gets its answer first (MOD1.12).
	StopSubject = "host.stop"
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

// Session is the message on SessionSubject.
type Session struct {
	ID   string `json:"id"`
	Open bool   `json:"open"`
}

// Link is the module host's connection to its account: the hub's Conn has these methods.
type Link interface {
	Publish(subject string, data []byte) error
	// Subscribe calls fn with each message on subject. A request gets fn's result as its answer when it is not nil.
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

// ReadReply reads a reply, and gives its error.
func ReadReply(b []byte) (r OpReply, err error) {
	if err := json.Unmarshal(b, &r); err != nil {
		return OpReply{}, err
	}
	return r, r.Err()
}

// Remote gives the Host of a module host from its link to its account (P1). env is the process environment.
func Remote(l Link, env map[string]string) Host {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	r := &remote{l: l, opens: map[string]*openPlace{}, prefix: hex.EncodeToString(b)}
	return Host{
		Workspace: r.workspace,
		Touch:     func() { _ = l.Publish(TouchSubject, nil) },
		Finding:   func(f msg.Finding) { b, _ := json.Marshal(f); _ = l.Publish(FindingSubject, b) },
		Clear:     func(id string) { _ = l.Publish(ClearSubject, []byte(id)) },
		Session: func(id string, open bool) { // with an answer: a hub that ends knows of it before the parts have stopped
			_, _ = l.Request(SessionSubject, mustJSON(Session{ID: id, Open: open}), HostWait)
		},
		Each: r.each,
		Env:  env,
	}
}

// remote is the module host's side of Host.
type remote struct {
	l      Link
	mu     sync.Mutex // held for a moment only: no starter runs under it
	starts []Starter
	opens  map[string]*openPlace // the workspaces open now, by name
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
	return remoteHub{r: r, ws: o}, true
}

// each adds start and runs it for each workspace open now and later. The first call listens for the
// workspaces, then asks for those open already.
func (r *remote) each(start func(top string, h sio.Hub) func()) {
	r.mu.Lock()
	r.starts = append(r.starts, start)
	opens := slices.Collect(maps.Values(r.opens))
	r.mu.Unlock()
	var wg sync.WaitGroup // beside each other: a start with many projects takes no longer than with one
	defer wg.Wait()
	for _, w := range opens {
		wg.Go(func() { r.start(w) })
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
				wg.Go(func() { r.opened(o) })
			}
		}
	})
}

// openPlace is a workspace in the module host.
type openPlace struct {
	now     Opened     // the last word of the hub (remote.mu held)
	mu      sync.Mutex // held while its starters or its stops run
	run     int        // the run of the starters that ran
	started Started
}

// opened runs every starter for the workspace o, once for each run of it.
func (r *remote) opened(o Opened) {
	r.mu.Lock()
	w := r.opens[o.Workspace]
	if o.Workspace == "" || w != nil && o.Run <= w.now.Run {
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
	host.AtMost(HostWait, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		r.mu.Lock()
		o, starts := w.now, slices.Clone(r.starts)
		r.mu.Unlock()
		if o.Run != w.run {
			w.started.Stop()
			w.run = o.Run
		}
		w.started.Run(starts, o.Top, remoteHub{r: r, ws: o})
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
	return ReadReply(b)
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
				fn(v)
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
		if broke := host.Caught(func() { ms, err = fn(ask) }); broke != nil { // one bad ask ends no other part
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
		if _, err := l.Subscribe(StandSubject, func(b []byte) []byte { stand.Store(&b); return []byte("{}") }); err != nil {
			return nil, err
		}
		h := Remote(l, s.Env)
		var last []func() (func(), error)
		h.Last = func(start func() (func(), error)) { last = append(last, start) }
		var mu sync.Mutex // the parts start beside the look at the connection
		var stops []func()
		over := false
		stopAll := sync.OnceFunc(func() { // who comes second waits for the first
			mu.Lock()
			all := stops
			over = true
			mu.Unlock()
			for _, stop := range slices.Backward(all) {
				stop()
			}
		})
		add := func(stop func(), err error) error {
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
			return nil
		}
		started := make(chan error, 1)
		go func() {
			started <- func() error {
				for _, n := range names {
					if err := add(parts[n](h)); err != nil {
						return err
					}
				}
				for _, start := range last {
					if err := add(start()); err != nil {
						return err
					}
				}
				if _, err := l.Subscribe(StopSubject, func([]byte) []byte { stopAll(); return []byte("{}") }); err != nil {
					return err
				}
				return e.Publish(HelloSubject, mustJSON(hello))
			}()
		}()
		stop := func() { host.AtMost(StopWait, stopAll) }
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
