package hub

// The module supervisor (HUB1.4, DEC-U46, DEC-U47). The hub starts every installed, enabled module of the install
// record when it starts, one process per module version per machine. It is the only path to a module: it answers
// each module name in each workspace account and forwards the ask to the module's own account.

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"se/internal/errid"
	"se/internal/hub/known"
	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
)

// VersionOf gives the version of a module program: its declared version, a plus and 8 hex of the SHA-256 of
// the program (S4).
func VersionOf(declared string, program []byte) string {
	sum := sha256.Sum256(program)
	return declared + "+" + hex.EncodeToString(sum[:4])
}

// ModuleAccount gives the account of a module version (S7): MOD_<module>_<version>, with each sign that is no
// letter, digit, - or _ as _.
func ModuleAccount(module, version string) string {
	return "MOD_" + known.OnePart(module, "_") + "_" + known.OnePart(version, "_")
}

// Proc is a started module process.
type Proc = sio.Proc

// Procs is the port that starts module programs.
type Procs = sio.Procs

// SuperviseConfig is what the supervisor needs of the hub.
type SuperviseConfig struct {
	Clock sio.Clock
	Procs Procs
	// Dial gives the hub's own connection into account; it counts as no client.
	Dial func(account string) (Conn, error)
	// Grant lets token connect to account.
	Grant func(token, account string)
	// Read reads a workspace's own install record (S6).
	Read   func(path string) ([]byte, error)
	Record Record
	URL    string // where the hub listens, for the module programs
	Locks  string // the folder of the module version locks
	// Gone is called when a process of a module ended by itself, before the next one starts: what it served on the
	// hub ends with it.
	Gone func(name string)
	// Down hears that a module ended by itself, with its exit text, or could not start. broken: it stays down for now.
	Down func(name, text string, broken bool)
	// Up hears that a module said hello: it serves, for the first time or again.
	Up func(name string)
	// Wait gives the wait that the contracts declare for a request, 0 for none.
	Wait func(name string) time.Duration
}

// The supervisor's times (S11, S13).
const (
	startingWait = 200 * time.Millisecond // a request waits this long for a module that starts
	faultWindow  = time.Minute            // three crashes of the hub within it hold back its next start
	soundRun     = 5 * time.Minute        // a module that ran for so long is sound: its faults before count no more
	brokenFor    = time.Minute            // a broken module waits this long before the next start, and twice as long after each further fault
	brokenMost   = 30 * time.Minute       // the longest of these waits
	brokenDoor   = brokenFor              // that of the module host: no call is checked without it, and its start is much work
	brokenJudge  = 5 * time.Second        // that of a program apart, which judges each call and starts with little work
	maxFaults    = 3
	heldMost     = 10 * time.Second // the longest wait before the next start of a copy that another one holds out
)

// heldWait gives the wait after held starts in a row that found another copy: each try starts a process, which costs a
// laptop with a virus scanner much, and the other copy may stay for long.
func heldWait(held int) time.Duration {
	if held <= 1 {
		return 0
	}
	return min(time.Second<<min(held-1, 8), heldMost)
}

// brokenWait gives the wait of a module after faults in a row: a cause that stays, such as too little memory, costs less each time.
// most is the longest one that the module takes (Component.Most), 0 for brokenMost.
func brokenWait(most time.Duration, faults int) time.Duration {
	return min(brokenFor<<min(faults-maxFaults, 8), cmp.Or(most, brokenMost))
}

// Supervisor runs the module processes of one hub.
type Supervisor struct {
	c       SuperviseConfig
	mu      sync.Mutex
	mods    map[string]*mod // module@version -> its process state
	wss     map[string]*wsState
	stopped bool
}

// mod is one module version: its account, the hub's connection into it, its process and its faults.
type mod struct {
	comp      Component
	account   string
	token     string
	conn      Conn
	run       *run
	faults    int          // the faults in a row, each before a run was sound (soundRun)
	lastExit  string       // the exit text of the last fault
	refusal   *msg.Refusal // a failed handshake or start: no restart until the installer repairs it
	held      int          // how many starts in a row found another copy
	next      time.Time    // when a broken module or a held copy starts again, at the first Tick from then on; zero: none waits
	lastStart time.Duration
}

// run is one process of a module version.
type run struct {
	proc     Proc
	started  time.Time
	ready    chan struct{} // closed at the hello, at a failed handshake, or at the exit
	gone     chan struct{} // closed at the exit
	hello    bool
	done     bool // ready is closed
	stopping bool // the hub stops it: its exit is no fault
	stuck    bool // the hub ended it, for a part of it did not come back
}

// wsState is one registered workspace: its account, its own module folder and the hub's connection into it.
type wsState struct {
	modules string
	record  string          // the text of the record in modules, "" for none: another text is another set of modules
	own     map[string]bool // the module versions that it has from there
	conn    Conn
	names   map[string]provider // the requests that it answers
	served  asked               // what each did; it has a lock of its own, as a reply does not wait for a module that starts
}

// provider is the module that answers a request.
type provider struct {
	name string
	m    *mod // nil: it is disabled
}

// NewSupervisor gives a supervisor that has started nothing yet.
func NewSupervisor(c SuperviseConfig) *Supervisor {
	return &Supervisor{c: c, mods: map[string]*mod{}, wss: map[string]*wsState{}}
}

// Start starts every enabled hub module of the install record, all at once, in no order (S5).
func (s *Supervisor) Start() {
	for _, comp := range s.c.Record.Components {
		if comp.Hub && comp.Enabled {
			_, _ = s.ensure(comp)
		}
	}
}

// ensure gives the state of the module version of comp; the first time, it makes its account and starts it.
func (s *Supervisor) ensure(comp Component) (*mod, error) {
	key := comp.Key()
	s.mu.Lock()
	defer s.mu.Unlock()
	if m, ok := s.mods[key]; ok {
		return m, nil
	}
	if s.stopped {
		return nil, errors.New("the hub stops")
	}
	m := &mod{comp: comp, account: ModuleAccount(comp.Name, comp.Version), token: newToken()}
	s.c.Grant(m.token, m.account)
	conn, err := s.c.Dial(m.account)
	if err != nil {
		return nil, err
	}
	_, err = conn.Subscribe(module.HelloSubject, func(b []byte) []byte { s.hello(m, b); return nil })
	if err == nil { // the server knows it now: a module says hello once, and one that nobody hears is lost
		err = conn.Flush()
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	m.conn = conn
	s.mods[key] = m
	s.start(m)
	return m, nil
}

// start starts a process of m (s.mu held).
func (s *Supervisor) start(m *mod) {
	r := &run{started: s.c.Clock.Now(), ready: make(chan struct{}), gone: make(chan struct{})}
	m.run, m.next = r, time.Time{}
	env := map[string]string{module.NameEnv: m.comp.Name, module.VersionEnv: m.comp.Version,
		module.TokenEnv: m.token, module.URLEnv: s.c.URL, module.LocksEnv: s.c.Locks}
	p, err := s.c.Procs.Start(m.comp.Program, m.comp.Args, env, func(code int, text string) { s.exited(m, r, code, text) })
	if err != nil {
		m.run = nil
		s.refuse(m, refused(errid.HubModuleStart, m.comp.Name+" "+m.comp.Version+" does not start: "+err.Error(),
			"the program of each installed module runs", "run the installer again to repair "+m.comp.Name))
		r.close()
		close(r.gone)
		return
	}
	r.proc = p
}

// Await waits until the process of the module name that starts now serves, or cannot start: at most until it runs for up, and
// at most for most. It does not wait for one that nobody starts.
func (s *Supervisor) Await(name string, up, most time.Duration) {
	var starting []chan struct{}
	left := time.Duration(0)
	s.mu.Lock()
	for _, m := range s.mods {
		if m.comp.Name == name && m.run != nil && !m.run.done {
			starting, left = append(starting, m.run.ready), max(left, up-s.c.Clock.Now().Sub(m.run.started))
		}
	}
	s.mu.Unlock()
	if left = min(left, most); left <= 0 {
		return
	}
	limit := s.c.Clock.After(left)
	for _, ready := range starting {
		select {
		case <-ready:
		case <-limit:
			return
		}
	}
}

// refuse keeps m down for the reason r until the installer repairs it (s.mu held, so the word goes by itself).
func (s *Supervisor) refuse(m *mod, r *msg.Refusal) {
	m.refusal = r
	go s.c.Down(m.comp.Name, r.Cause, true)
}

// kill ends the process of m, if one runs (s.mu not held: its exit takes it).
func (r *run) kill() {
	if r != nil && r.proc != nil {
		r.proc.Kill()
	}
}

// close closes ready once (s.mu held).
func (r *run) close() {
	if !r.done {
		r.done = true
		close(r.ready)
	}
}

// hello takes the hello of m's process: a match makes it ready; another protocol or other names stop it (S10).
func (s *Supervisor) hello(m *mod, b []byte) {
	var h module.Hello
	err := known.Decode(b, &h)
	s.mu.Lock()
	r := m.run
	if r == nil || r.hello || r.stopping {
		s.mu.Unlock()
		return
	}
	want := slices.Sorted(slices.Values(m.comp.Names))
	got := slices.Sorted(slices.Values(h.Names))
	if err != nil || h.Protocol != module.Protocol || h.Module != m.comp.Name || h.Version != m.comp.Version ||
		!slices.Equal(want, got) {
		said := fmt.Sprintf("protocol %d, module %s %s and names %s", h.Protocol, h.Module, h.Version,
			strings.Join(got, ", "))
		if err != nil {
			said = "a hello the hub cannot read (" + err.Error() + ")"
		}
		s.refuse(m, refused(errid.HubModuleHello, fmt.Sprintf("%s %s said hello with %s; the hub speaks protocol %d and the install "+
			"record names %s", m.comp.Name, m.comp.Version, said, module.Protocol, strings.Join(want, ", ")),
			"a module program says the protocol of the hub and the names of its entry in "+RecordFile,
			"run the installer again to repair "+m.comp.Name))
		r.stopping = true
		r.close()
		s.mu.Unlock()
		r.kill()
		return
	}
	r.hello, m.held = true, 0
	m.lastStart = s.c.Clock.Now().Sub(r.started)
	r.close()
	s.mu.Unlock()
	s.c.Up(m.comp.Name)
}

// exited takes the exit of m's process r: an exit the hub did not ask for is a fault, and the hub starts the
// module again at once up to the third fault in a row (S13), then after a wait. A held copy (exit code 4) is no fault. The next process starts
// first: the word of the fault waits for the hub.
func (s *Supervisor) exited(m *mod, r *run, code int, text string) {
	s.mu.Lock()
	r.close()
	close(r.gone)
	if m.run != r || r.stopping || s.stopped {
		s.mu.Unlock()
		return
	}
	m.run = nil
	s.c.Gone(m.comp.Name)
	now := s.c.Clock.Now()
	if code == module.ExitHeld {
		m.held++
		m.next = now.Add(heldWait(m.held))
		s.mu.Unlock()
		return
	}
	switch {
	case r.stuck:
		text = "SE ended it, for a part of it did not come back"
	case text == "":
		text = "exit code " + strconv.Itoa(code)
	}
	m.lastExit = text
	if now.Sub(r.started) >= soundRun {
		m.faults = 0
	}
	m.faults++
	broken := m.broken()
	if broken {
		m.next = now.Add(brokenWait(m.comp.Most, m.faults))
	} else {
		s.start(m)
	}
	s.mu.Unlock()
	s.c.Down(m.comp.Name, text, broken)
}

// End ends the process of the module name, which is stuck with what it got at held: its exit is a fault, so the hub starts it again. first
// runs before that. A process that started after held is another one: it stays, and first does not run.
func (s *Supervisor) End(name string, held time.Time, first func()) {
	s.mu.Lock()
	var runs []*run
	for _, m := range s.mods {
		if m.comp.Name == name && m.run != nil && !m.run.started.After(held) {
			m.run.stuck = true
			runs = append(runs, m.run)
		}
	}
	s.mu.Unlock()
	if len(runs) > 0 {
		first()
	}
	for _, r := range runs {
		r.kill()
	}
}

// broken says whether m failed too often: after a fault it waits until next.
func (m *mod) broken() bool { return m.faults >= maxFaults }

// Register answers the module names in workspace's account. modules is the folder of the workspace's own module
// builds, or "" (S6): for those modules the workspace uses its own version, which the hub starts now. A folder with no
// record has none. A record that changed is read again, and a version that no workspace has any more ends.
func (s *Supervisor) Register(workspace, account, modules string) (err error) {
	var record []byte
	if modules != "" {
		if record, err = s.c.Read(filepath.Join(modules, RecordFile)); errors.Is(err, fs.ErrNotExist) || errors.Is(err, sio.ErrNotFound) {
			record = nil
		} else if err != nil {
			return refused(errid.HubModulesNone, "the record of the workspace's module folder "+modules+" cannot be read: "+err.Error(),
				"a workspace in editable mode names a folder with the install record of its own builds",
				"RUNME setup install in the project builds its modules again")
		}
	}
	s.mu.Lock()
	old := s.wss[workspace]
	s.mu.Unlock()
	if old != nil && old.modules == modules && old.record == string(record) {
		return nil
	}
	var comps []Component
	add := func(c Component) { // a later one takes the place of that of its name
		if i := slices.IndexFunc(comps, func(x Component) bool { return x.Name == c.Name }); c.Hub && i >= 0 {
			comps[i] = c
		} else if c.Hub {
			comps = append(comps, c)
		}
	}
	for _, c := range s.c.Record.Components {
		add(c)
	}
	ours := map[string]bool{}
	if len(record) > 0 {
		own, err := ReadRecord(record)
		if err != nil {
			return refused(errid.HubModulesBroken, "the record of "+modules+" is broken: "+err.Error(),
				"an install record as the installer writes it", "RUNME setup install in the project builds its modules again")
		}
		for _, c := range own.Components {
			ours[c.Key()] = c.Enabled // one that is off keeps no program alive
			add(c)
		}
	}
	conn, err := s.c.Dial(account)
	if err != nil {
		return err
	}
	w := &wsState{modules: modules, record: string(record), own: ours, conn: conn, names: map[string]provider{}}
	defer func() {
		if err != nil {
			conn.Close()
		}
	}()
	for _, comp := range comps {
		var m *mod
		if comp.Enabled {
			if m, err = s.ensure(comp); err != nil {
				return err
			}
		}
		for _, n := range comp.Names {
			subject, err := Subject(workspace, n)
			if err != nil {
				return err
			}
			w.names[n] = provider{comp.Name, m}
			e := Endpoint{Service: comp.Name, Name: n, Subject: subject, Each: true} // one slow module does not hold the asks behind it
			if _, err := conn.Answer(e, func(ask []byte) []byte {
				from := s.c.Clock.Now()
				b := s.forward(workspace, n, comp, m, ask)
				w.served.count(comp.Name, n, s.c.Clock.Now().Sub(from), bytes.HasPrefix(b, []byte(refusedStart)))
				return b
			}); err != nil {
				return err
			}
		}
	}
	if err := conn.Flush(); err != nil { // the client asks on another connection: its first ask finds the names
		return err
	}
	s.mu.Lock()
	for _, p := range w.names {
		if p.m != nil && s.mods[p.m.comp.Key()] != p.m { // another workspace gave this build up meanwhile, and it ended
			s.mu.Unlock()
			conn.Close()
			return s.Register(workspace, account, modules)
		}
	}
	old = s.wss[workspace]
	s.wss[workspace] = w
	unused := s.unused(old)
	s.mu.Unlock()
	if old != nil {
		old.conn.Close()
	}
	for _, m := range unused {
		m.run.kill()
		m.conn.Close()
	}
	return nil
}

// Services gives each request that a module program answers in workspace, by module and name.
func (s *Supervisor) Services(workspace string) []Served {
	s.mu.Lock()
	defer s.mu.Unlock()
	w := s.wss[workspace]
	if w == nil {
		return nil
	}
	out := w.served.all(slices.Collect(maps.Keys(w.names))...)
	for i, x := range out {
		m := w.names[x.Name].m
		out[i].Module, out[i].Now = w.names[x.Name].name, m != nil && m.run != nil && m.run.hello
	}
	return byModule(out)
}

// unused takes out the module versions that the workspace had from its own folder before, as old, and that no workspace and
// no record of the machine has now (s.mu held). Their exit is no fault.
func (s *Supervisor) unused(old *wsState) (out []*mod) {
	if old == nil {
		return nil
	}
	for key := range old.own {
		used := slices.ContainsFunc(s.c.Record.Components, func(c Component) bool { return c.Key() == key })
		for _, w := range s.wss {
			used = used || w.own[key]
		}
		m := s.mods[key]
		if used || m == nil {
			continue
		}
		delete(s.mods, key)
		if m.run != nil {
			m.run.stopping = true
		}
		out = append(out, m)
	}
	return out
}

// forward gives an ask of workspace on name to the module m and gives its reply, or a refusal of the hub: the
// module is disabled, starting, broken, or stopped while it answered (S5, S11, S12, S13).
func (s *Supervisor) forward(workspace, name string, comp Component, m *mod, ask []byte) []byte {
	if m == nil {
		return refusedReply(refused(errid.HubModuleDisabled, comp.Name+" is disabled", "an installed, enabled module answers its names",
			"enable "+comp.Name+", or install it"))
	}
	r, no := s.serving(m)
	if no != nil {
		return refusedReply(no)
	}
	b, err := untilGone(r.gone, func() ([]byte, error) {
		return m.conn.Request(module.Subject(workspace, name), ask, max(wait, s.c.Wait(name)))
	})
	if errors.Is(err, errGone) {
		return refusedReply(refused(errid.HubModuleStopped, comp.Name+" stopped while it answered; ask again",
			"a module answers each ask it takes", "ask again; the hub starts "+comp.Name+" again"))
	}
	if err != nil {
		return refusedReply(asRefusal(err, name, comp.Name))
	}
	return b
}

// serving gives the process of m that said hello, or why there is none. It waits startingWait for one that starts.
func (s *Supervisor) serving(m *mod) (*run, *msg.Refusal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := m.run
	if r != nil && !r.done {
		s.mu.Unlock()
		select {
		case <-r.ready:
		case <-s.c.Clock.After(startingWait):
		}
		s.mu.Lock()
	}
	switch {
	case m.refusal != nil:
		return nil, m.refusal
	case m.broken() && s.c.Clock.Now().Before(m.next):
		return nil, refused(errid.HubModuleBroken, fmt.Sprintf("%s is broken: it failed %d times in a row; last exit: %s", m.comp.Name,
			m.faults, m.lastExit), "a module runs until the hub stops it",
			fmt.Sprintf("ask again in %d min; if it fails again, run the installer again to repair %s", int(math.Ceil(m.next.Sub(s.c.Clock.Now()).Minutes())), m.comp.Name))
	case r == nil || !r.hello: // it can say hello in its last start time, rounded up
		n := max(int(math.Ceil(m.lastStart.Seconds())), 1)
		return nil, refused(errid.HubModuleStarting, fmt.Sprintf("%s is starting, ask again in %d s", m.comp.Name, n),
			"the hub answers at once; a module answers once it has said hello", fmt.Sprintf("ask again in %d s", n))
	}
	return r, nil
}

// Tick starts again the modules whose wait is over: a broken module after its minute, a held copy.
func (s *Supervisor) Tick() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	now := s.c.Clock.Now()
	for _, m := range s.mods {
		if m.refusal != nil || m.next.IsZero() || now.Before(m.next) {
			continue
		}
		s.start(m)
	}
}

// Stop stops every module and closes the hub's connections (S14).
func (s *Supervisor) Stop() {
	s.mu.Lock()
	s.stopped = true
	var runs []*run
	var conns []Conn
	for _, m := range s.mods {
		if m.run != nil {
			m.run.stopping = true
			runs = append(runs, m.run)
		}
		conns = append(conns, m.conn)
	}
	for _, w := range s.wss {
		conns = append(conns, w.conn)
	}
	s.mu.Unlock()
	for _, r := range runs {
		r.kill()
	}
	for _, c := range conns {
		c.Close()
	}
}

// idleWatch is the hub's idle stop (HUB1.1): only workspace connections count as clients (S14).
type idleWatch struct {
	idle time.Duration
	last time.Time
}

// done says whether the hub has stood idle long enough, given the users of its connections at now.
func (w *idleWatch) done(now time.Time, users []string) bool {
	if workspaceClients(users) > 0 {
		w.last = now
		return false
	}
	return now.Sub(w.last) >= w.idle
}

// workspaceClients counts the workspace connections among users: the hub's own connections, the admin's and
// the modules' do not count.
func workspaceClients(users []string) int {
	n := 0
	for _, u := range users {
		if strings.HasPrefix(u, "ws-") {
			n++
		}
	}
	return n
}

// registered reads a register ask and its reply: the workspace, its own module folder, which is the one below its top folder
// when the ask names no other, and the token given.
func registered(ask, reply []byte) (workspace, modules, token string, ok bool) {
	a := readRegister(ask)
	if a.Modules == "" && a.Top != "" {
		a.Modules = filepath.Join(a.Top, filepath.FromSlash(OwnModules))
	}
	token = tokenIn(reply)
	return a.Workspace, a.Modules, token, token != ""
}

// The user names of the hub's connections that are no clients (S14).
const (
	hubUser    = "se-hub:" // the hub's own connection into an account
	moduleUser = "mod:"    // a module's connection to its account
)

// RecordEnv sets the path of the install record (tests); else the hub reads components.json of the installed SE.
const RecordEnv = "SE_COMPONENTS"
