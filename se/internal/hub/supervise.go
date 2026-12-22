package hub

// The module supervisor (HUB1.4, DEC-U46, DEC-U47). The hub starts the program of an installed module when the first
// project names the module in its component list, one process per module version per machine, and keeps it until the
// hub ends: no ask starts a program or reads a file. It is the only path to a module: it answers each module name in
// each workspace account and forwards the ask to the module's own account. A new version of a module takes over alone,
// once it serves.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/resolve"
)

// Component is one module program that the hub starts: the program of an installed module, or the module host.
type Component struct {
	Name    string
	Version string // the declared version, a plus and 8 hex that name the build (VersionOf)
	Program string
	Args    []string // the program's arguments: the module host's parts (MOD1.9.2)
	Names   []string // the requests it answers through the hub
}

// strictDecode decodes b into v and refuses an unknown field.
func strictDecode(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

// VersionOf gives the version of a module program: its declared version, a plus and 8 hex that name the build. stamp is
// the size and the time of the program's file: the program itself, which can be big, is not read.
func VersionOf(declared, stamp string) string {
	sum := sha256.Sum256([]byte(stamp))
	return declared + "+" + hex.EncodeToString(sum[:4])
}

// ModuleAccount gives the account of a module version (S7): MOD_<module>_<version>, with each sign that is no
// letter, digit, - or _ as _.
func ModuleAccount(module, version string) string {
	return "MOD_" + notInName.ReplaceAllString(module, "_") + "_" + notInName.ReplaceAllString(version, "_")
}

// Proc is a started module process.
type Proc = sio.Proc

// Procs is the port that starts module programs (S17): os/exec in the door, goroutines in the fake.
type Procs interface {
	// Start runs program with the variables env. exited is called once, when the process ends, with its exit
	// code and the last lines it wrote to its error stream.
	Start(program string, args []string, env map[string]string, exited func(code int, text string)) (Proc, error)
}

// SuperviseConfig is what the supervisor needs of the hub.
type SuperviseConfig struct {
	Clock sio.Clock
	Procs Procs
	// Dial gives the hub's own connection into account; it counts as no client.
	Dial func(account string) (Conn, error)
	// Grant lets token connect to account.
	Grant func(token, account string)
	// Always are the components that the hub starts at its own start and every workspace uses: the module host.
	Always []Component
	// Own gives the components of a workspace's own module folder (S6).
	Own   func(dir string) ([]Component, error)
	URL   string // where the hub listens, for the module programs
	Locks string // the folder of the module version locks
	// Gone is called when a process of a module ended by itself, before the next one starts: what it served on the
	// hub ends with it. nil: nothing to end.
	Gone func(name string)
	// Down hears that a module ended by itself, with its exit text, or could not start. broken: it stays down for now.
	Down func(name, text string, broken bool)
	// Kept hears that a new version of a module does not serve, with the cause, and that the one before it goes on.
	Kept func(name, text string)
	// Missing hears which modules the workspaces name that are not installed, after each change; nil: nobody.
	Missing func(names []string)
	// Up hears that a module said hello: it serves, for the first time or again.
	Up func(name string)
	// Wait gives the wait that the contracts declare for a request, 0 for none; nil: no request declares one.
	Wait func(name string) time.Duration
}

// The supervisor's times (S11, S13).
const (
	startingWait = 200 * time.Millisecond // a request waits this long for a module that starts
	faultWindow  = time.Minute            // three faults within it make a module broken
	brokenFor    = time.Minute            // a broken module waits this long before the next start
	maxFaults    = 3
)

// Supervisor runs the module processes of one hub.
type Supervisor struct {
	c         SuperviseConfig
	wiring    sync.Mutex // held while the names of the workspaces change; taken before mu
	mu        sync.Mutex
	installed map[string]Component // by name: the installed modules
	mods      map[string]*mod      // module@version -> its process state
	wss       map[string]*wsState
	stopped   bool
}

// mod is one module version: its account, the hub's connection into it, its process and its faults.
type mod struct {
	comp      Component
	account   string
	token     string
	conn      Conn
	run       *run
	faults    []time.Time
	broken    time.Time    // broken until this time; zero when it is not broken
	lastExit  string       // the exit text of the last fault
	refusal   *msg.Refusal // a failed handshake or start: no restart until the installer repairs it
	retry     bool         // a held copy: start again at the next Tick
	lastStart time.Duration
	busy      int  // the asks that it answers now
	retired   bool // no workspace uses it any more: it ends after its last ask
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
}

// wsState is one registered workspace: what it uses, and the hub's connection into its account.
type wsState struct {
	conn    Conn
	modules string               // its own module folder, or ""
	own     map[string]Component // the builds of that folder
	names   []string             // the installed modules that its project names
	spare   []string             // those of names that may be missing
	uses    map[string]*mod      // by module: the version that answers it
	next    map[string]*mod      // by module: a version that takes over once it serves
	stops   map[string]func()    // by request name: ends the hub's answer
}

// NewSupervisor gives a supervisor that has started nothing yet.
func NewSupervisor(c SuperviseConfig) *Supervisor {
	return &Supervisor{c: c, installed: map[string]Component{}, mods: map[string]*mod{}, wss: map[string]*wsState{}}
}

// Start starts the components that the hub always has, all at once, in no order (S5).
func (s *Supervisor) Start() {
	for _, comp := range s.c.Always {
		_, _ = s.ensure(comp)
	}
}

// Installed takes the installed modules as they are now. A module that a workspace names and that is new starts; one
// with another version starts beside the old one, which goes once the new one serves; one that is gone ends. No other
// module hears of it.
func (s *Supervisor) Installed(comps []Component) {
	s.wiring.Lock()
	defer s.wiring.Unlock()
	s.mu.Lock()
	s.installed = map[string]Component{}
	for _, c := range comps {
		s.installed[c.Name] = c
	}
	s.mu.Unlock()
	for ws := range s.wss {
		_ = s.wire(ws) // a program that does not start is told by Down
	}
	s.settle()
}

// ensure gives the state of the module version of comp; the first time, it makes its account and starts it.
func (s *Supervisor) ensure(comp Component) (*mod, error) {
	key := comp.Name + "@" + comp.Version
	s.mu.Lock()
	defer s.mu.Unlock()
	if m, ok := s.mods[key]; ok {
		m.retired = false // a project went back to it before it ended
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
	if _, err := conn.Subscribe(module.HelloSubject, func(b []byte) []byte { s.hello(m, b); return nil }); err != nil {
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
	m.run, m.retry = r, false
	env := map[string]string{module.NameEnv: m.comp.Name, module.VersionEnv: m.comp.Version,
		module.TokenEnv: m.token, module.URLEnv: s.c.URL, module.LocksEnv: s.c.Locks}
	p, err := s.c.Procs.Start(m.comp.Program, m.comp.Args, env, func(code int, text string) { s.exited(m, r, code, text) })
	if err != nil {
		m.run = nil
		m.refusal = refused(m.comp.Name+" "+m.comp.Version+" does not start: "+err.Error(),
			"the program of each installed module runs", "run the installer again to repair "+m.comp.Name)
		r.close()
		close(r.gone)
		s.tellRefused(m)
		return
	}
	r.proc = p
}

// tellRefused tells that m stays down until the installer repairs it (s.mu held, so the word goes by itself).
func (s *Supervisor) tellRefused(m *mod) { go s.down(m, m.refusal.Cause, true) }

// down tells that m ended or does not start. While the version before it still answers, only that is told.
func (s *Supervisor) down(m *mod, text string, broken bool) {
	s.mu.Lock()
	kept := false
	for _, w := range s.wss {
		kept = kept || w.next[m.comp.Name] == m
	}
	s.mu.Unlock()
	switch {
	case kept && s.c.Kept != nil:
		s.c.Kept(m.comp.Name, text)
	case !kept && s.c.Down != nil:
		s.c.Down(m.comp.Name, text, broken)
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
	err := strictDecode(b, &h)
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
		m.refusal = refused(fmt.Sprintf("%s %s said hello with %s; the hub speaks protocol %d and the module.yaml "+
			"names %s", m.comp.Name, m.comp.Version, said, module.Protocol, strings.Join(want, ", ")),
			"a module program says the protocol of the hub and the names that its module.yaml gives",
			"run the installer again to repair "+m.comp.Name)
		r.stopping = true
		r.close()
		s.tellRefused(m)
		p := r.proc
		s.mu.Unlock()
		if p != nil {
			p.Kill()
		}
		return
	}
	r.hello = true
	m.lastStart = s.c.Clock.Now().Sub(r.started)
	r.close()
	s.mu.Unlock()
	if s.c.Up != nil {
		s.c.Up(m.comp.Name)
	}
	s.takeOver(m)
}

// takeOver lets each workspace that waits for m use it, now that it serves, and ends the versions that nobody uses
// then.
func (s *Supervisor) takeOver(m *mod) {
	s.mu.Lock()
	waits := false
	for _, w := range s.wss {
		waits = waits || w.next[m.comp.Name] == m
	}
	s.mu.Unlock()
	if !waits {
		return
	}
	go func() { // a hello is taken on the module's own connection, which must not wait for the wiring
		s.wiring.Lock()
		defer s.wiring.Unlock()
		for ws, w := range s.wss {
			if w.next[m.comp.Name] == m {
				s.mu.Lock()
				w.uses[m.comp.Name] = m
				delete(w.next, m.comp.Name)
				s.mu.Unlock()
				_ = s.answer(ws)
			}
		}
		s.settle()
	}()
}

// exited takes the exit of m's process r: an exit the hub did not ask for is a fault, and the hub starts the
// module again, up to three faults within a minute (S13). A held copy (exit code 4) is no fault.
func (s *Supervisor) exited(m *mod, r *run, code int, text string) {
	if down := s.ended(m, r, code, text); down != nil {
		s.down(m, *down, m.isBroken(s))
	}
}

// isBroken says whether the hub waits before it starts m again.
func (m *mod) isBroken(s *Supervisor) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.c.Clock.Now().Before(m.broken)
}

// ended does the work of exited and gives the exit text of a fault, or nil. The next process starts here, so the
// word of the fault, which waits for the hub, comes after it.
func (s *Supervisor) ended(m *mod, r *run, code int, text string) *string {
	s.mu.Lock()
	defer s.mu.Unlock()
	r.close()
	close(r.gone)
	if m.run != r || r.stopping || s.stopped {
		return nil
	}
	m.run = nil
	if m.retired {
		return nil
	}
	if s.c.Gone != nil {
		s.c.Gone(m.comp.Name)
	}
	if code == module.ExitHeld {
		m.retry = true
		return nil
	}
	now := s.c.Clock.Now()
	if text == "" {
		text = "exit code " + strconv.Itoa(code)
	}
	m.lastExit = text
	m.faults = append(recent(m.faults, now), now)
	if len(m.faults) >= maxFaults {
		m.broken = now.Add(brokenFor)
		return &text
	}
	s.start(m)
	return &text
}

// End ends the process of the module name, which is stuck: its exit is a fault, so the hub starts it again.
func (s *Supervisor) End(name string) {
	s.mu.Lock()
	var procs []Proc
	for _, m := range s.mods {
		if m.comp.Name == name && m.run != nil && m.run.proc != nil {
			procs = append(procs, m.run.proc)
		}
	}
	s.mu.Unlock()
	for _, p := range procs {
		p.Kill()
	}
}

// recent gives the times of ts within the fault window before now.
func recent(ts []time.Time, now time.Time) []time.Time {
	var out []time.Time
	for _, t := range ts {
		if now.Sub(t) < faultWindow {
			out = append(out, t)
		}
	}
	return out
}

// Register answers the module names in the account of the workspace of a. Of the modules in its own module folder the
// workspace uses its own version (S6). What starts by it, starts now. An ask that does not say which modules the
// project names leaves what is known.
func (s *Supervisor) Register(account string, a registerAsk) error {
	workspace, modules, names := a.Workspace, a.Modules, a.Names
	s.wiring.Lock()
	defer s.wiring.Unlock()
	w, known := s.wss[workspace], true
	if w == nil {
		known = false
		conn, err := s.c.Dial(account)
		if err != nil {
			return err
		}
		w = &wsState{conn: conn, uses: map[string]*mod{}, next: map[string]*mod{}, stops: map[string]func(){}}
	}
	if known && w.modules == modules && (names == nil || slices.Equal(names, w.names)) {
		return nil
	}
	own := map[string]Component{}
	if modules != "" {
		comps, err := s.c.Own(modules)
		if err != nil {
			if !known {
				w.conn.Close()
			}
			return refused("the workspace's module folder "+modules+" does not read: "+err.Error(),
				"a workspace in editable mode names a folder of module folders, each with its module.yaml and its program",
				"build the workspace's modules into "+modules+", or register without a module folder")
		}
		for _, c := range comps {
			own[c.Name] = c
		}
	}
	s.mu.Lock()
	w.modules, w.own = modules, own
	if names != nil {
		w.names, w.spare = names, a.Optional
	}
	s.wss[workspace] = w
	s.mu.Unlock()
	err := s.wire(workspace)
	s.settle()
	return err
}

// Named says whether the project of workspace has said which modules it names.
func (s *Supervisor) Named(workspace string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	w := s.wss[workspace]
	return w != nil && w.names != nil
}

// wire gives the workspace ws the versions that it is to use now (s.wiring held). A version that replaces another one
// waits in next until it serves, so no ask is refused for the change.
func (s *Supervisor) wire(ws string) error {
	w := s.wss[ws]
	s.mu.Lock()
	want := map[string]Component{}
	for _, c := range s.c.Always {
		want[c.Name] = c
	}
	for _, n := range w.names {
		if c, ok := s.installed[n]; ok {
			want[n] = c
		}
	}
	for n, c := range w.own {
		want[n] = c
	}
	s.mu.Unlock()
	var errs []error
	for n, c := range want {
		m, err := s.ensure(c)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		s.mu.Lock()
		old := w.uses[n]
		delete(w.next, n)
		if old == nil || old == m || m.serves() || !old.serves() {
			w.uses[n] = m
		} else {
			w.next[n] = m
		}
		s.mu.Unlock()
	}
	s.mu.Lock()
	for n := range w.uses {
		if _, ok := want[n]; !ok {
			delete(w.uses, n)
			delete(w.next, n)
		}
	}
	s.mu.Unlock()
	return errors.Join(append(errs, s.answer(ws))...)
}

// serves says whether the process of m has said hello and runs (s.mu held).
func (m *mod) serves() bool { return m.run != nil && m.run.hello && m.refusal == nil }

// answer makes the hub answer in ws exactly the names of the modules that ws uses (s.wiring held). A name that stays
// keeps its answer: the ask looks for the module when it comes.
func (s *Supervisor) answer(ws string) error {
	w := s.wss[ws]
	names := map[string]bool{}
	s.mu.Lock()
	for _, m := range w.uses {
		for _, n := range m.comp.Names {
			names[n] = true
		}
	}
	s.mu.Unlock()
	for n, stop := range w.stops {
		if !names[n] {
			stop()
			delete(w.stops, n)
		}
	}
	for n := range names {
		if w.stops[n] != nil {
			continue
		}
		subject, err := Subject(ws, n)
		if err != nil {
			return err
		}
		stop, err := answerEach(w.conn, subject, func(ask []byte) []byte { return s.forward(ws, n, ask) })
		if err != nil {
			return err
		}
		w.stops[n] = stop
	}
	return w.conn.Flush() // the client asks on another connection: its first ask finds the names
}

// settle ends the versions that no workspace uses, and tells which modules are missing (s.wiring held).
func (s *Supervisor) settle() {
	s.mu.Lock()
	used := map[*mod]bool{}
	missing := map[string]bool{}
	for _, w := range s.wss {
		for _, m := range w.uses {
			used[m] = true
		}
		for _, m := range w.next {
			used[m] = true
		}
		for _, n := range w.names {
			_, ok := s.installed[n]
			_, own := w.own[n]
			if !ok && !own && !slices.Contains(w.spare, n) {
				missing[n] = true
			}
		}
	}
	for _, c := range s.c.Always {
		if m := s.mods[c.Name+"@"+c.Version]; m != nil {
			used[m] = true
		}
	}
	var over []*mod
	for _, m := range s.mods {
		if !used[m] && !m.retired {
			m.retired = true
			if m.busy == 0 {
				over = append(over, m)
			}
		}
	}
	s.mu.Unlock()
	for _, m := range over {
		s.finish(m)
	}
	if s.c.Missing != nil {
		s.c.Missing(slices.Sorted(maps.Keys(missing)))
	}
}

// finish ends the process of the retired module version m and forgets it.
func (s *Supervisor) finish(m *mod) {
	s.mu.Lock()
	if !m.retired || m.busy > 0 { // it is used again
		s.mu.Unlock()
		return
	}
	if key := m.comp.Name + "@" + m.comp.Version; s.mods[key] == m {
		delete(s.mods, key)
	}
	var p Proc
	if m.run != nil {
		m.run.stopping = true
		p = m.run.proc
	}
	s.mu.Unlock()
	if p != nil {
		p.Kill()
	}
	m.conn.Close()
}

// take gives the module that answers name in workspace now, and counts the ask; let ends the count. A retired module
// ends after its last ask.
func (s *Supervisor) take(workspace, name string) *mod {
	s.mu.Lock()
	defer s.mu.Unlock()
	if w := s.wss[workspace]; w != nil {
		for _, m := range w.uses {
			if slices.Contains(m.comp.Names, name) {
				m.busy++
				return m
			}
		}
	}
	return nil
}

func (s *Supervisor) let(m *mod) {
	s.mu.Lock()
	m.busy--
	over := m.retired && m.busy == 0
	s.mu.Unlock()
	if over {
		s.finish(m)
	}
}

// forward gives an ask of workspace on name to the module that answers it and gives its reply, or a refusal of the
// hub: the module is gone, starting, broken, or stopped while it answered (S11, S12, S13).
func (s *Supervisor) forward(workspace, name string, ask []byte) []byte {
	m := s.take(workspace, name)
	if m == nil {
		return refusedReply(refused("no installed module answers "+name+" now", "an installed module answers its names",
			"name the module in the components of "+resolve.ProjectFile+", and install it"))
	}
	defer s.let(m)
	comp := m.comp
	s.mu.Lock()
	r, ref, broken := m.run, m.refusal, s.c.Clock.Now().Before(m.broken)
	s.mu.Unlock()
	if ref != nil {
		return refusedReply(ref)
	}
	if broken {
		return refusedReply(s.brokenRefusal(m))
	}
	if r == nil {
		return refusedReply(s.starting(m))
	}
	select {
	case <-r.ready:
	default:
		select {
		case <-r.ready:
		case <-s.c.Clock.After(startingWait):
			return refusedReply(s.starting(m))
		}
	}
	s.mu.Lock()
	ref, hello := m.refusal, r.hello
	s.mu.Unlock()
	if ref != nil {
		return refusedReply(ref)
	}
	if !hello {
		return refusedReply(s.starting(m))
	}
	type result struct {
		b   []byte
		err error
	}
	res := make(chan result, 1)
	most := wait
	if s.c.Wait != nil {
		most = max(most, s.c.Wait(name))
	}
	go func() {
		b, err := m.conn.Request(module.Subject(workspace, name), ask, most)
		res <- result{b, err}
	}()
	stopped := refused(comp.Name+" stopped while it answered; ask again",
		"a module answers each ask it takes", "ask again; the hub starts "+comp.Name+" again")
	select {
	case x := <-res:
		if x.err == nil {
			return x.b
		}
		select {
		case <-r.gone:
			return refusedReply(stopped)
		default:
		}
		return refusedReply(asRefusal(x.err, name, comp.Name))
	case <-r.gone:
		return refusedReply(stopped)
	}
}

// starting is the refusal of a module that has not said hello: ask again in its last start time, rounded up.
func (s *Supervisor) starting(m *mod) *msg.Refusal {
	s.mu.Lock()
	n := int(math.Ceil(m.lastStart.Seconds()))
	s.mu.Unlock()
	n = max(n, 1)
	return refused(fmt.Sprintf("%s is starting, ask again in %d s", m.comp.Name, n),
		"the hub answers at once; a module answers once it has said hello", fmt.Sprintf("ask again in %d s", n))
}

// brokenRefusal is the refusal of a module that failed three times within a minute.
func (s *Supervisor) brokenRefusal(m *mod) *msg.Refusal {
	s.mu.Lock()
	defer s.mu.Unlock()
	return refused(fmt.Sprintf("%s is broken: it failed %d times within a minute; last exit: %s", m.comp.Name,
		len(m.faults), m.lastExit), "a module runs until the hub stops it",
		"ask again in a minute; if it fails again, run the installer again to repair "+m.comp.Name)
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
		if m.run != nil || m.refusal != nil || m.retired {
			continue
		}
		if m.retry {
			s.start(m)
		} else if !m.broken.IsZero() && !now.Before(m.broken) {
			m.broken, m.faults = time.Time{}, nil
			s.start(m)
		}
	}
}

// Stop stops every module and closes the hub's connections (S14).
func (s *Supervisor) Stop() {
	s.mu.Lock()
	s.stopped = true
	var procs []Proc
	var conns []Conn
	for _, m := range s.mods {
		if m.run != nil && m.run.proc != nil {
			m.run.stopping = true
			procs = append(procs, m.run.proc)
		}
		conns = append(conns, m.conn)
	}
	for _, w := range s.wss {
		conns = append(conns, w.conn)
	}
	s.mu.Unlock()
	for _, p := range procs {
		p.Kill()
	}
	for _, c := range conns {
		c.Close()
	}
}

// Faults gives the faults of a module version within the last minute.
func (s *Supervisor) Faults(name, version string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.mods[name+"@"+version]
	if !ok {
		return 0
	}
	return len(recent(m.faults, s.c.Clock.Now()))
}

// answerEach answers subject with fn; on a connection that can, each message runs in a goroutine of its own,
// so one slow module does not hold the asks behind it.
func answerEach(c Conn, subject string, fn func([]byte) []byte) (func(), error) {
	if e, ok := c.(interface {
		answerEach(string, func([]byte) []byte) (func(), error)
	}); ok {
		return e.answerEach(subject, fn)
	}
	return c.Answer(subject, fn)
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

// registered reads a register ask and its reply: the workspace, its own module folder, the modules that its project
// names (nil: it says nothing) and the token given.
func registered(ask, reply []byte) (a registerAsk, token string, ok bool) {
	var r msg.Reply
	if json.Unmarshal(ask, &a) != nil || json.Unmarshal(reply, &r) != nil || r.Refused != nil {
		return a, "", false
	}
	token, _ = r.Answer.(string)
	return a, token, token != ""
}

// The user names of the hub's connections that are no clients (S14).
const (
	hubUser    = "se-hub:" // the hub's own connection into an account
	moduleUser = "mod:"    // a module's connection to its account
)
