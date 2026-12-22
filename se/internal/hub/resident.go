package hub

// The resident of the machine, `se hub`: one process that runs every part of every module on one router in memory.
// Its state is the values of the workspaces, the open sessions and the machine findings. A new build takes over
// with that state and with the listening socket, so a post in the gap waits and is not lost.

import (
	"encoding/json"
	"maps"
	"sync"
	"sync/atomic"
	"time"

	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
)

// drain is how long a resident that hands over waits for the posts that run.
const drain = 2 * time.Second

// ReplaceRule is the rule of the finding of a new build that did not get ready: the old one goes on.
const ReplaceRule = "hub.replace.failed"

// State is what a resident hands to its successor.
type State struct {
	Port     int                          `json:"port"`
	Token    string                       `json:"token"`
	Tops     []string                     `json:"tops"`
	Values   map[string]map[string][]byte `json:"values"`
	Sessions map[string]time.Time         `json:"sessions"`
	Findings map[string]msg.Finding       `json:"findings"`
}

// Take is the successor's side of a handover. State says that this process is warm, and waits for the state.
// Serving says that it serves.
type Take struct {
	State   func() ([]byte, error)
	Serving func()
}

// resident is the running process.
type resident struct {
	d        Doors
	c        Contracts
	router   *Static
	parts    *partSet
	touched  atomic.Int64 // the last post, in Unix nanoseconds (H11)
	sessions sessions
	machine  findings
	mu       sync.Mutex
	hooks    map[string]*Bus // workspace -> the bus of the door's own routes
	own      map[string]*Bus // workspace -> the bus of the machine findings
	clients  map[string]project
}

// project is the clients' bus of a workspace, with the wiring of its se.yaml.
type project struct {
	yaml string
	bus  *Bus
	err  error
}

// Serve runs the resident `se hub` in the runtime folder dir, with the parts ps. It returns when done closes, once no
// post came for idle, or when its program file changes (HUB1.10): it then hands over to the new build and gives nil;
// ErrReplaced says that the new build must be started, as the handover failed. take is set for the successor.
func Serve(dir string, idle time.Duration, done <-chan struct{}, d Doors, ps []NamedPart, take *Take) error {
	c, err := Embedded() // compiled once, before the state comes: the successor is warm (DEC-U84)
	if err != nil {
		return err
	}
	var from *State
	if take != nil {
		b, err := take.State()
		if err != nil {
			return err
		}
		from = &State{}
		if err := json.Unmarshal(b, from); err != nil {
			return err
		}
	}
	files := d.files(dir)
	// The files door makes the private runtime folder with the first file written there: a resident that a hook
	// started finds none.
	if err := files.Write(madeFile, nil, owner); err != nil {
		return err
	}
	unlock, err := lockHub(d.Lock, dir) // one resident per runtime folder (S1)
	if err != nil {
		return err
	}
	unlock = sync.OnceFunc(unlock)
	defer unlock()
	r := newResident(d, c)
	r.touch()
	if from != nil {
		r.router.buckets.load(from.Values)
		r.sessions.last, r.machine.list = from.Sessions, from.Findings
	}
	r.parts.start(ps)
	defer r.stop()
	door, err := d.Door(r.host(), r.serve, from)
	if err != nil {
		return err
	}
	defer door.Close()
	me := Standing{Pid: d.Process.Pid()}
	me.Port, me.Token = door.At()
	if err := files.Write(standingFile, mustJSON(me), owner); err != nil {
		return err
	}
	defer func() { // remove the standing file only while it is still this resident's
		if st, err := (Real{Dir: dir, Doors: d}).Standing(); err == nil && st == me {
			_ = files.Remove(standingFile, owner)
		}
	}()
	if from != nil {
		take.Serving()
		for _, top := range from.Tops {
			r.open(top)
		}
	}
	return r.wait(idle, done, func() error { return r.handOver(door, unlock) })
}

// newResident gives a resident with no part and no door.
func newResident(d Doors, c Contracts) *resident {
	r := &resident{d: d, c: c, router: newQueued(d.Clock), hooks: map[string]*Bus{}, own: map[string]*Bus{},
		clients: map[string]project{}}
	r.parts = &partSet{clock: d.Clock, host: r.host(), bus: func(ws string, fault func(string)) (*Bus, error) {
		return r.bus(ws, c, Options{Fault: fault})
	}}
	return r
}

// host gives the Host of the door and of every part.
func (r *resident) host() module.Host {
	return module.Host{Workspace: r.workspace, Touch: r.touch, Env: r.d.Env,
		Finding: func(f msg.Finding) { r.finding(func(l map[string]msg.Finding) { l[f.ID] = f }) },
		Clear:   func(id string) { r.finding(func(l map[string]msg.Finding) { delete(l, id) }) },
		Session: func(id string, open bool) { r.sessions.seen(id, open, r.d.Clock.Now()) }}
}

func (r *resident) touch() { r.touched.Store(r.d.Clock.Now().UnixNano()) }

// bus gives a new bus of the workspace ws.
func (r *resident) bus(ws string, c Contracts, o Options) (*Bus, error) {
	return NewBus(r.router.Conn(), r.d.Clock, ws, c, o)
}

// open opens the workspace of top: the machine findings, and every part in it. It gives its name.
func (r *resident) open(top string) string {
	ws := Workspace(top)
	r.mu.Lock()
	if r.own[ws] == nil {
		if b, err := r.bus(ws, r.c, Options{}); err == nil {
			r.own[ws] = b
			r.write(b, r.machine.change(func(map[string]msg.Finding) {}))
		}
	}
	r.mu.Unlock()
	r.parts.open(opened{top, ws})
	return ws
}

// workspace gives the hub of the workspace of top for the door's routes, and opens the workspace first.
func (r *resident) workspace(top string) (sio.Hub, bool) {
	if top == "" {
		return nil, false
	}
	ws := r.open(top)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.hooks[ws] == nil {
		b, err := r.bus(ws, r.c, Options{Wait: PartWait})
		if err != nil {
			return nil, false
		}
		r.hooks[ws] = b
	}
	return partHub{r.hooks[ws]}, true
}

// serve answers one operation of a client (client.go).
func (r *resident) serve(op string, body []byte) []byte {
	if op == opPing {
		return []byte("{}")
	}
	var a ask
	if err := json.Unmarshal(body, &a); err != nil {
		return mustJSON(failed(err))
	}
	if a.Top == "" {
		return mustJSON(failed(refused("the ask on "+op+" names no workspace", "the top folder of the project in `top`",
			"send the top folder")))
	}
	ws := r.open(a.Top)
	p := r.project(a.Top, ws)
	if p.err != nil {
		return mustJSON(failed(p.err))
	}
	return mustJSON(answerOf(op, a, p.bus))
}

// project gives the clients' bus of ws: its wiring is checked again when the project's se.yaml changed, as the file
// may move ports (components.se.connect), and any error refuses every ask (MOD1.2).
func (r *resident) project(top, ws string) project {
	b, _ := r.d.read(top + "/se.yaml") // no file: the wiring of the built-in modules
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.clients[ws]
	if ok && p.yaml == string(b) {
		return p
	}
	p = project{yaml: string(b)}
	c, err := r.c.ForProject(b)
	if err == nil {
		p.bus, err = r.bus(ws, c, Options{})
	}
	p.err = err
	r.clients[ws] = p
	return p
}

// finding changes the machine findings and writes them into every open workspace.
func (r *resident) finding(fn func(map[string]msg.Finding)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ms := r.machine.change(fn)
	for _, b := range r.own {
		r.write(b, ms)
	}
}

// write makes ms the value MachineFindings on b. A failed write leaves the old value: the next change writes again.
func (r *resident) write(b *Bus, ms []msg.Message) {
	if p, err := b.Port(hubPort); err == nil {
		_ = p.Write(MachineFindings, ms...)
	}
}

// wait holds the resident until one of its ends. replace hands it over.
func (r *resident) wait(idle time.Duration, done <-chan struct{}, replace func() error) error {
	c := r.d.Clock
	tick := min(max(idle/10, 10*time.Millisecond), time.Second)
	pw := newProgramWatch(r.d.Program) // a new install replaces the program (HUB1.10)
	for {
		select {
		case <-done:
			return nil
		case <-c.After(tick):
		}
		r.parts.tick()
		if c.Now().Sub(time.Unix(0, r.touched.Load())) >= idle && !r.sessions.live(c.Now()) {
			return nil
		}
		stop, err := pw.check()
		full := r.d.Memory != nil && r.d.Memory() > memoryLimit
		if stop && err == nil {
			return nil // the program is gone: SE was removed
		}
		if !stop && !full {
			continue
		}
		if err := replace(); err == nil || r.parts.stopped() {
			return err
		}
		pw = newProgramWatch(r.d.Program) // the new build did not get ready: this one goes on
	}
}

// memoryLimit is the memory at which the resident hands over to a fresh copy of itself: one process has one memory,
// so a part that keeps too much can only be stopped with the process.
const memoryLimit = 1 << 30

// handOver starts the new build and gives it the socket and the state. An error before the parts stop leaves this
// resident as it was.
func (r *resident) handOver(door Door, unlock func()) error {
	if r.d.Succeed == nil {
		r.parts.stop()
		return ErrReplaced
	}
	next, err := r.d.Succeed(door)
	if err != nil {
		r.host().Finding(msg.Finding{ID: ReplaceRule, Rule: ReplaceRule, Severity: "warning",
			Cause:       "the new build of se did not get ready: " + err.Error() + "; the old one goes on",
			Expectation: "a new build starts, and takes over the state and the port", Remedy: "RUNME setup repair",
			Link: "se help " + ReplaceRule})
		return err
	}
	_ = door.Pause(drain) // a post that runs longer is lost
	tops := r.parts.tops()
	r.stop()
	s := State{Tops: tops, Values: r.router.buckets.dump()}
	s.Port, s.Token = door.At()
	r.sessions.mu.Lock()
	s.Sessions = maps.Clone(r.sessions.last)
	r.sessions.mu.Unlock()
	r.machine.change(func(l map[string]msg.Finding) { s.Findings = maps.Clone(l) })
	unlock()
	if next.Give(mustJSON(s)) != nil {
		return ErrReplaced
	}
	return nil
}

// stop ends the parts and closes the buses.
func (r *resident) stop() {
	r.parts.stop()
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, m := range []map[string]*Bus{r.hooks, r.own} {
		for _, b := range m {
			b.Close()
		}
	}
	for _, p := range r.clients {
		if p.bus != nil {
			p.bus.Close()
		}
	}
}
