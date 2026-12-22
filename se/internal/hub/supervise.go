package hub

// The module supervisor (HUB1.4, DEC-U46, DEC-U47). The hub starts every installed, enabled module of the install
// record when it starts, one process per module version per machine. It is the only path to a module: it answers
// each module name in each workspace account and forwards the ask to the module's own account.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"
	"path/filepath"
	"se/internal/resolve"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
)

// Component is one module program the hub starts: the program of an installed module (MOD1.11), or the module host.
type Component struct {
	Name    string   // the module's element
	Version string   // the declared version, a plus and 8 hex of the program's SHA-256 (S4)
	Program string   // the program's path
	Args    []string // the program's arguments: the module host's parts (MOD1.9.2)
	Hub     bool     // the hub starts it
	Names   []string // the standard names it answers through the hub
	Enabled bool
}

// ComponentsOf reads the installed module folders of fsys, the folder dir of the machine, and gives the program of
// each module that has one (MOD1.11). A module without a program is no component: it is only wiring. A broken
// manifest or a missing program file is an error that names the module.
func ComponentsOf(fsys fs.FS, dir string) ([]Component, error) {
	ms, err := resolve.Installed(fsys, dir)
	if err != nil {
		return nil, err
	}
	var out []Component
	for _, m := range ms {
		if m.Program == nil {
			continue
		}
		file := path.Join(m.Element, m.Program.File)
		b, err := fs.ReadFile(fsys, file)
		if err != nil {
			if b, err = fs.ReadFile(fsys, file+".exe"); err != nil {
				return nil, refused("the module "+m.Element+" names the program "+m.Program.File+", and the folder has none",
					"an installed module's folder holds its program", "run the installer again to repair "+m.Element)
			}
			file += ".exe"
		}
		out = append(out, Component{Name: m.Element, Version: VersionOf(m.Program.Version, b),
			Program: filepath.Join(filepath.FromSlash(dir), filepath.FromSlash(file)), Args: m.Program.Args, Hub: true,
			Names: m.Program.Names, Enabled: true})
	}
	return out, nil
}

// strictDecode decodes b into v and refuses an unknown field.
func strictDecode(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

// VersionOf gives the version of a module program: its declared version, a plus and 8 hex of the SHA-256 of
// the program (S4).
func VersionOf(declared string, program []byte) string {
	sum := sha256.Sum256(program)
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
	// Folder reads the folder dir of installed module folders (MOD1.11): each <module>/module.yaml. The hub starts the
	// programs of the modules that a workspace's project names, and the programs of a workspace's own builds (S6).
	Folder func(dir string) fs.FS
	// Installed is the folder of the machine's installed modules, ~/.se/modules (P2).
	Installed string
	// Always are the components the hub starts at its own start, whatever the projects name: the module host.
	Always []Component
	URL    string // where the hub listens, for the module programs
	Locks  string // the folder of the module version locks
	// Gone is called when a process of a module ended by itself, before the next one starts: what it served on the
	// hub ends with it. nil: nothing to end.
	Gone func(name string)
	// Down hears that a module ended by itself, with its exit text, or could not start. broken: it stays down for now.
	Down func(name, text string, broken bool)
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
	faults    []time.Time
	broken    time.Time    // broken until this time; zero when it is not broken
	lastExit  string       // the exit text of the last fault
	refusal   *msg.Refusal // a failed handshake or start: no restart until the installer repairs it
	retry     bool         // a held copy: start again at the next Tick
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
}

// wsState is one registered workspace: its account, its own module folder and the hub's connection into it.
type wsState struct {
	key  string // the folder of its own modules and the components of its project
	conn Conn
}

// NewSupervisor gives a supervisor that has started nothing yet.
func NewSupervisor(c SuperviseConfig) *Supervisor {
	return &Supervisor{c: c, mods: map[string]*mod{}, wss: map[string]*wsState{}}
}

// Start starts every enabled hub module of the install record, all at once, in no order (S5).
func (s *Supervisor) Start() {
	for _, comp := range s.c.Always {
		if comp.Hub && comp.Enabled {
			_, _ = s.ensure(comp)
		}
	}
}

// ensure gives the state of the module version of comp; the first time, it makes its account and starts it.
func (s *Supervisor) ensure(comp Component) (*mod, error) {
	key := comp.Name + "@" + comp.Version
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
func (s *Supervisor) tellRefused(m *mod) {
	if s.c.Down != nil {
		go s.c.Down(m.comp.Name, m.refusal.Cause, true)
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
			"a module program says the protocol of the hub and the names its module.yaml gives it",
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
}

// exited takes the exit of m's process r: an exit the hub did not ask for is a fault, and the hub starts the
// module again, up to three faults within a minute (S13). A held copy (exit code 4) is no fault.
func (s *Supervisor) exited(m *mod, r *run, code int, text string) {
	if down := s.ended(m, r, code, text); down != nil && s.c.Down != nil {
		s.c.Down(m.comp.Name, *down, m.isBroken(s))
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

// Register answers the module names in workspace's account. modules is the folder of the workspace's own module
// builds, or "" (S6): for those modules the workspace uses its own version, which the hub starts now. components are
// the installed modules the workspace's project names (MOD1.11): the hub starts their programs, and the module host's.
func (s *Supervisor) Register(workspace, account, modules string, components []string) error {
	key := modules + "\x00" + strings.Join(components, ",")
	s.mu.Lock()
	if w, ok := s.wss[workspace]; ok && w.key == key {
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()
	comps := map[string]Component{}
	var order []string
	add := func(c Component) {
		if !c.Hub {
			return
		}
		if _, ok := comps[c.Name]; !ok {
			order = append(order, c.Name)
		}
		comps[c.Name] = c
	}
	for _, c := range s.c.Always {
		add(c)
	}
	if len(components) > 0 {
		installed, err := ComponentsOf(s.c.Folder(s.c.Installed), s.c.Installed)
		if err != nil {
			return err
		}
		for _, name := range components {
			i := slices.IndexFunc(installed, func(c Component) bool { return c.Name == name })
			if i < 0 {
				continue // a module without a program is only wiring; a module not installed is the resolver's refusal
			}
			add(installed[i])
		}
	}
	if modules != "" {
		own, err := ComponentsOf(s.c.Folder(modules), modules)
		if err != nil {
			return refused("the module folders of "+modules+" do not read: "+err.Error(),
				"a workspace in editable mode names a folder of installed module folders, as the installer writes them",
				"build the workspace's modules into "+modules+", or register without a module folder")
		}
		for _, c := range own {
			add(c)
		}
	}
	conn, err := s.c.Dial(account)
	if err != nil {
		return err
	}
	for _, name := range order {
		comp := comps[name]
		var m *mod
		if comp.Enabled {
			if m, err = s.ensure(comp); err != nil {
				conn.Close()
				return err
			}
		}
		for _, n := range comp.Names {
			subject, err := Subject(workspace, n)
			if err != nil {
				conn.Close()
				return err
			}
			n := n
			if _, err := answerEach(conn, subject, func(ask []byte) []byte { return s.forward(workspace, n, comp, m, ask) }); err != nil {
				conn.Close()
				return err
			}
		}
	}
	if err := conn.Flush(); err != nil { // the client asks on another connection: its first ask finds the names
		conn.Close()
		return err
	}
	s.mu.Lock()
	old := s.wss[workspace]
	s.wss[workspace] = &wsState{key: key, conn: conn}
	s.mu.Unlock()
	if old != nil {
		old.conn.Close()
	}
	return nil
}

// forward gives an ask of workspace on name to the module m and gives its reply, or a refusal of the hub: the
// module is disabled, starting, broken, or stopped while it answered (S5, S11, S12, S13).
func (s *Supervisor) forward(workspace, name string, comp Component, m *mod, ask []byte) []byte {
	if m == nil {
		return refusedReply(refused(comp.Name+" is disabled", "an installed, enabled module answers its names",
			"enable "+comp.Name+", or install it"))
	}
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
		if m.run != nil || m.refusal != nil {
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

// registered reads a register ask and its reply: the workspace, its own module folder, the installed modules its
// project names and the token given.
func registered(ask, reply []byte) (workspace, modules string, components []string, token string, ok bool) {
	var a struct {
		Workspace  string   `json:"workspace"`
		Modules    string   `json:"modules"`
		Components []string `json:"components"`
	}
	var r msg.Reply
	if json.Unmarshal(ask, &a) != nil || json.Unmarshal(reply, &r) != nil || r.Refused != nil {
		return "", "", nil, "", false
	}
	token, _ = r.Answer.(string)
	return a.Workspace, a.Modules, a.Components, token, token != ""
}

// The user names of the hub's connections that are no clients (S14).
const (
	hubUser    = "se-hub:" // the hub's own connection into an account
	moduleUser = "mod:"    // a module's connection to its account
)

// ModulesEnv sets the folder of the installed module folders (tests); else the hub reads ~/.se/modules (MOD1.11 P2).
const ModulesEnv = "SE_MODULES"

// InstalledDir gives the folder of the installed module folders of the machine (MOD1.11 P2): ModulesEnv, else
// .se/modules in the home folder. The installer, a program outside SE, writes it.
func InstalledDir(env map[string]string) string {
	if d := env[ModulesEnv]; d != "" {
		return d
	}
	home := env["HOME"]
	if home == "" {
		home = env["USERPROFILE"]
	}
	return filepath.Join(home, ".se", "modules")
}
