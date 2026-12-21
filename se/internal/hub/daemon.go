package hub

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"

	sio "se/internal/io"
	"se/internal/module"
)

// hostVersion is the version of the module host in the install record: one module host per hub.
const hostVersion = "1.0.0"

// Serve runs the hub daemon `se hub` in the runtime folder dir: the embedded NATS server on a random loopback
// port, the token book, and the standing file. It returns when done closes, or once no client came for idle; it
// then removes its standing file. It reaches the files, its process, its modules' processes and the clock through d
// (DEC-U63). Ported from quackitect's StartBus (bus.go) through SP1's probe. modules is the folder of the installed
// module folders (~/.se/modules, MOD1.11): every module the hub starts comes from there, and a component list names it.
// The hub starts the programs of the modules that a project names (HUB1.4). At its own start it starts the parts of
// the modules on the default list. parts are the parts that the program can run in the daemon, each with its module
// (AB1.5, DEC-U88): the hub names none of them. It also returns when its program file changes (HUB1.10):
// ErrReplaced for a new build, nil for a removed one.
func Serve(dir string, idle time.Duration, done <-chan struct{}, d Doors, modules string, parts ...ModulePart) error {
	boot, hosted, err := bootModules(d.folder(modules), modules)
	if err != nil {
		return err
	}
	if len(hosted) == 0 {
		d.ModuleHost = nil // no installed module has a part: there is nothing to host
	}
	files, c := d.files(dir), d.Clock
	// The files door makes the private runtime folder and its store folder with the first file written there.
	if err := files.Write(jsMark, nil, owner); err != nil {
		return err
	}
	unlock, err := lockHub(d.Lock, dir) // before the port opens: one hub per machine (S1)
	if err != nil {
		return err
	}
	defer unlock()
	b, _ := files.Read(bookFile)
	a := &auth{accounts: newAccounts(loadBook(b)), sys: newToken(), imported: map[string]bool{}}
	// JetStream keeps the values in memory only (HUB1.5, DEC-U73); no account may store a file. The server still
	// wants a store folder: it gets jsFolder, emptied at each start, so a killed hub leaves nothing for the next.
	store := filepath.Join(dir, jsFolder)
	if err := emptyFolder(files, jsFolder); err != nil {
		return err
	}
	s, err := server.NewServer(&server.Options{
		Host: "127.0.0.1", Port: server.RANDOM_PORT, NoLog: true, NoSigs: true,
		MaxPayload: 8 << 20, CustomClientAuthentication: a,
		JetStream: true, StoreDir: store, JetStreamMaxStore: 0,
	})
	if err != nil {
		return err
	}
	a.srv = s
	go s.Start()
	defer func() { s.Shutdown(); s.WaitForShutdown() }()
	if !ready(s, c) {
		return errors.New("the hub did not get ready in " + startWait.String())
	}
	nc, err := nats.Connect(s.ClientURL(), nats.Token(a.admin), nats.InProcessServer(s))
	if err != nil {
		return err
	}
	defer nc.Close()
	stopClaims, err := serveClaims(s, nc, a.sys)
	if err != nil {
		return err
	}
	defer stopClaims()
	a.mu.Lock()
	for ws := range a.book {
		if err := a.values(ws); err != nil {
			a.mu.Unlock()
			return err
		}
	}
	a.mu.Unlock()
	var always []Component
	if len(d.ModuleHost) > 0 { // the module host runs the modules' parts (MOD1.9.2 H3)
		always = append(always, Component{Name: module.HostName, Version: hostVersion,
			Program: d.ModuleHost[0], Args: slices.Concat(d.ModuleHost[1:], hosted), Hub: true, Enabled: true})
	}
	sup := NewSupervisor(SuperviseConfig{Clock: c, Procs: d.Procs, Always: always,
		URL: s.ClientURL(), Locks: dir, Folder: d.folder, Installed: modules,
		Dial: func(account string) (Conn, error) { // the hub's own connection: it counts as no client (S14)
			c, err := nats.Connect(s.ClientURL(), nats.UserInfo(hubUser+account, a.admin), nats.Name(hubUser),
				nats.InProcessServer(s))
			if err != nil {
				return nil, err
			}
			return natsConn{nc: c}, nil
		},
		Grant: a.grant})
	defer sup.Stop() // before the server ends: every module stops with the hub (S14)
	sup.Start()
	register := func(data []byte) []byte {
		return a.register(data, func(changed bool) error {
			if changed {
				if err := files.Write(bookFile, a.book.bytes(), owner); err != nil {
					return err
				}
			}
			if ws := workspaceOf(data); ws != "" {
				return a.values(ws)
			}
			return nil
		}, sup)
	}
	ph := &partHost{s: s, a: a, register: register, buses: map[string]*Bus{},
		contracts: func() (Contracts, error) { return NewContracts(d.folder(modules), modules) }}
	ph.starts.each(ph.machine.starter) // first: every workspace gets the machine findings before a part sees it
	defer ph.close()
	if _, err := nc.Subscribe(registerSubject, func(m *nats.Msg) {
		if reply := register(m.Data); reply != nil {
			// A client's workspace opens with no hook (HUB1.9 F4), before the reply: the client's first ask finds
			// the responders of the parts (SET1.1).
			opens(m.Data, reply, ph.workspace)
			_ = m.Respond(reply)
		}
	}); err != nil {
		return err
	}
	if err := nc.Flush(); err != nil {
		return err
	}
	me := Standing{URL: s.ClientURL(), Pid: d.Process.Pid(), Admin: a.admin}
	if err := files.Write(standingFile, mustJSON(me), owner); err != nil {
		return err
	}
	defer func() { // remove the standing file only while it is still this hub's
		if st, err := (Real{Dir: dir, Doors: d}).Standing(); err == nil && st == me {
			_ = files.Remove(standingFile, owner)
		}
	}()
	var touched atomic.Int64 // the last post through a part, in Unix nanoseconds (H11)
	host := Host{Workspace: ph.workspace, Touch: func() { touched.Store(c.Now().UnixNano()) },
		Finding: ph.finding, Clear: ph.clear, Env: d.Env,
		Each: ph.starts.each, Session: func(id string, open bool) { ph.sessions.seen(id, open, c.Now()) }}
	if len(d.ModuleHost) > 0 {
		hc, err := nats.Connect(s.ClientURL(), nats.UserInfo(hubUser+ModuleAccount(module.HostName, hostVersion),
			a.admin), nats.Name(hubUser), nats.InProcessServer(s))
		if err != nil {
			return err
		}
		defer hc.Close()
		f, err := newForward(natsConn{nc: hc}, host)
		if err != nil {
			return err
		}
		defer f.close()
		ph.starts.each(f.starter)
	}
	for _, p := range parts {
		if !boot[p.Module] {
			continue
		}
		stop, err := p.Run(host)
		if err != nil {
			return err
		}
		defer stop()
	}
	tick := min(max(idle/10, 10*time.Millisecond), time.Second)
	w := idleWatch{idle: idle, last: c.Now()}
	pw := newProgramWatch(d.Program) // a new install replaces the program: this daemon stops (HUB1.10)
	for {
		select {
		case <-done:
			return nil
		case <-c.After(tick):
			sup.Tick()
			if t := time.Unix(0, touched.Load()); t.After(w.last) {
				w.last = t
			}
			if ph.sessions.live(c.Now()) { // an open session of the harness holds the hub (HUB1.11)
				w.last = c.Now()
			}
			if w.done(c.Now(), users(s)) {
				return nil
			}
			if stop, err := pw.check(); stop {
				return err
			}
		}
	}
}

// users gives the user of each connection of the server: the hub's own (by its name), a module's (by its
// account), the admin's, or the workspace account of a client.
func users(s *server.Server) []string {
	z, err := s.Connz(&server.ConnzOptions{Limit: 1 << 16, Username: true}) // Username fills the account
	if err != nil {
		return []string{"ws-unknown"} // keeps the hub up: an error must not stop it under a client
	}
	out := make([]string, 0, len(z.Conns))
	for _, c := range z.Conns {
		switch {
		case c.Name == hubUser:
			out = append(out, hubUser+c.Account)
		case strings.HasPrefix(c.Account, "MOD_"):
			out = append(out, moduleUser+c.Account)
		default:
			out = append(out, c.Account)
		}
	}
	return out
}

// emptyFolder removes everything in the folder dir of files and keeps the folder: a file at once, a folder after
// its contents. A file is no folder to list, so its List fails and it is removed as it is.
func emptyFolder(files sio.Files, dir string) error {
	names, err := files.List(dir)
	if err != nil {
		return nil // nothing to empty: a missing folder, or a file the caller removes
	}
	for _, n := range names {
		p := dir + "/" + n
		if err := emptyFolder(files, p); err != nil {
			return err
		}
		if err := files.Remove(p, owner); err != nil {
			return err
		}
	}
	return nil
}

// ready polls the server every 200 µs: ReadyForConnections sleeps 25 ms between its looks (SP1 finding).
func ready(s *server.Server, c sio.Clock) bool {
	end := c.Now().Add(startWait)
	for c.Now().Before(end) {
		if s.ReadyForConnections(time.Millisecond) {
			return true
		}
		c.Sleep(200 * time.Microsecond)
	}
	return false
}

// auth binds a connection to the account of its token; an unknown token is refused. A module token goes to its
// module account (S7); the hub's own connections name their account and give the admin token as password.
type auth struct {
	*accounts // its mu also guards imported
	srv       *server.Server
	sys       string          // the token of the daemon's own connection to the system account (HUB1.7)
	imported  map[string]bool // the workspace accounts that import the claims
}

func (a *auth) Check(c server.ClientAuthentication) bool {
	o := c.GetOpts()
	t := o.Token
	acc, ok := a.of(t)
	if t == a.sys && a.sys != "" {
		c.RegisterUser(&server.User{Username: "se-hub-sys", Account: a.srv.SystemAccount()})
		return true
	}
	if own, found := strings.CutPrefix(o.Username, hubUser); found && o.Password == a.admin && own != "" {
		acc, ok = own, true
	}
	if !ok {
		return false
	}
	account, _ := a.srv.LookupOrRegisterAccount(acc)
	c.RegisterUser(&server.User{Username: acc, Account: account})
	return true
}

// values turns on JetStream for the account of workspace ws, once. It runs outside the server's auth callback.
// The caller holds a.mu.
func (a *auth) values(ws string) error {
	acc, _ := a.srv.LookupOrRegisterAccount(accountOf(ws))
	if !a.imported[acc.Name] {
		if err := importClaims(a.srv, acc); err != nil {
			return err
		}
		a.imported[acc.Name] = true
	}
	if acc.JetStreamEnabled() {
		return nil
	}
	// The limits: memory only, no file store (HUB1.5 V2, DEC-U73).
	return acc.EnableJetStream(map[string]server.JetStreamAccountLimits{"": {MaxMemory: -1, MaxStore: 0,
		MaxStreams: -1, MaxConsumers: -1}})
}

// mustJSON gives v as JSON; v is a plain struct.
func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
