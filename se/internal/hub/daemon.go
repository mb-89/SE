package hub

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/resolve"
)

// hostVersion is the version of the module host in the install record: one module host per hub.
const hostVersion = "1.0.0"

// Serve runs the hub daemon `se hub` in the runtime folder dir: the embedded NATS server on a random loopback
// port, the token book, and the standing file. It returns when done closes, or once no client came for idle; it
// then removes its standing file. It reaches the files, its process, its modules' processes and the clock through d
// (DEC-U63). Ported from quackitect's StartBus (bus.go) through SP1's probe. record is the path of the install
// record components.json; the hub starts its modules (HUB1.4). parts are what the program hands the daemon to run
// beside its modules (AB1.5, DEC-U88): the hub names none of them. It also returns when its program file changes
// (HUB1.10): ErrReplaced for a new build, nil for a removed one. An idle daemon whose door took a session while it
// ended returns ErrWoken: that session was greeted and needs a hub (HUB1.11).
//
// A daemon that hands over (HandsOver) leaves its values in d.Left, holds the start claim, so that no client starts a
// hub in between, and takes nothing with it that the next one needs.
func Serve(dir string, idle time.Duration, done <-chan struct{}, d Doors, record string, parts ...Part) (end error) {
	defer func() { // what stops the hub reaches the person as an error of SE, and not as a word of Go
		if r := (*msg.Refusal)(nil); end != nil && !HandsOver(end) && !errors.As(end, &r) {
			end = refused(errid.HubStartFailed, "the hub does not run: "+end.Error(), "the hub of this machine runs while se is used",
				"do what the cause says; se status starts the hub again")
		}
	}()
	m, files, c := Real{Dir: dir, Doors: d}, d.files(dir), d.Clock
	if _, err := files.Head(folderMark, "se", owner); err != nil { // the lock needs its folder
		return err
	}
	try := d.Lock
	if d.Left == nil || !d.Left.Handed {
		try = func(path string) (func(), bool, error) {
			if m.handing() { // the place is another hub's, which takes over what the last one had
				return nil, true, nil
			}
			return d.Lock(path)
		}
	}
	yield := func() {}
	if d.Yield != nil {
		yield = sync.OnceFunc(d.Yield)
	}
	from := c.Now()
	unlock, err := waitLock(try, dir, c, func() bool { // before the port opens: one hub per machine (S1)
		if c.Now().Sub(from) >= yieldAfter { // the hub that has the lock waits for the port, before it stands
			yield()
		}
		_, err := m.Standing()
		return err == nil
	})
	if err != nil {
		if why := d.Env[WhyEnv]; HubRuns(err) && d.Left != nil && (why != "" || d.Left.Handed) {
			yield()
			m.tell(crash{Why: why, Left: *d.Left})
		}
		return err
	}
	defer unlock()
	words := ""
	if d.Ends != nil { // under the lock: a hub that finds another one takes no word from it
		words = d.Ends.Crashed()
	}
	why := d.Env[WhyEnv]
	young := why == "" && m.diedYoung()
	if young {
		why = crashed
	}
	b, _ := files.Read(bookFile)
	a := &auth{accounts: newAccounts(loadBook(b)), sys: newToken(), version: d.Version, imported: map[string]bool{}}
	// JetStream keeps the values in memory and the records (the log, the local notes) on disk (HUB1.5, LOG1.4 L5). The
	// store folder is not emptied at a start: it holds the records. d.Store names it; without one it is jsFolder in
	// the runtime folder.
	store := d.Store
	if store == "" {
		store = filepath.Join(dir, jsFolder)
		if err := files.Write(jsMark, nil, owner); err != nil { // the files door makes it private to the user
			return err
		}
	}
	s, err := server.NewServer(&server.Options{
		Host: "127.0.0.1", Port: server.RANDOM_PORT, DontListen: d.inside != nil, NoLog: true, NoSigs: true,
		MaxPayload: 8 << 20, CustomClientAuthentication: a,
		JetStream: true, StoreDir: store, JetStreamMaxStore: noLimit, JetStreamMaxMemory: noLimit,
	})
	if err != nil {
		return err
	}
	a.srv = s
	url := s.ClientURL
	if d.inside == nil {
		go s.Start()
	} else { // with no port to serve, the start comes back when the server is ready
		s.Start()
		d.inside.up.Store(&localUp{srv: s, acc: a})
		url = func() string { return d.inside.url }
	}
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
	into := func(account string) (Conn, error) { return into(s, a, account) }
	values := func(ws string) (Conn, error) { return into(accountOf(ws)) }
	var stand Left             // what the daemon has open at a handover
	modules := d.Modules.now() // first: a new one can come at any time
	contracts, installed, err := d.installed()
	if err != nil {
		return err
	}
	ph := &partHost{s: s, a: a, c: contracts, buses: map[string]*Bus{}, again: make(chan stuck, 1), starts: starts{folder: d.Folder}}
	ph.starts.gone = ph.forget
	defer func() { // after every part has ended, and before the server does
		if d.Left != nil && HandsOver(end) {
			dropClients(s) // the standing file is gone: they wait for the next hub, and write no value that is lost
			*d.Left = leave(a.filled(), values, stand)
		}
	}()
	a.mu.Lock()
	for ws := range a.book {
		if err := a.values(ws); err != nil {
			a.mu.Unlock()
			return err
		}
	}
	a.mu.Unlock()
	known := false      // known: something tells which sessions are open
	var reopen []string // what the hub before this one had open
	if d.Left != nil {
		d.Left.take(values)
		known = d.Left.Handed || d.Left.Sessions != nil
		ph.sessions.take(d.Left.Sessions)
		reopen = d.Left.Open
		*d.Left = Left{}
	}
	rec := readRecordFile(d, record)
	if len(d.ModuleHost) > 0 { // the module host runs the modules' parts (MOD1.9.2 H3)
		rec.Components = append(rec.Components, Component{Name: module.HostName, Version: hostVersion,
			Program: d.ModuleHost[0], Args: d.ModuleHost[1:], Hub: true, Enabled: true, Parts: d.ModuleHost[1:], Most: brokenDoor})
		for _, x := range d.Apart {
			rec.Components = append(rec.Components, Component{Name: x.Name, Version: hostVersion,
				Program: d.ModuleHost[0], Args: []string{d.ModuleHost[1], x.Name}, Hub: true, Enabled: true, Parts: []string{x.Module}, Most: brokenJudge})
		}
	}
	rec.Components = append(rec.Components, installed...)
	var fwd forwards // the programs that run parts
	sup := NewSupervisor(SuperviseConfig{Clock: c, Procs: d.Procs, Record: rec,
		URL: url(), Locks: dir, Read: d.read,
		Dial: into, Grant: a.grant, Wait: ph.waitOf,
		Gone: fwd.reset,
		Down: func(name, text string, broken bool) {
			if d.Ends != nil {
				d.Ends.Note(c.Now(), name, text)
			}
			ph.down(name, text, broken)
		},
		Up: func(name string) {
			ph.up(name)
			if name == module.HostName {
				ph.stands() // a new process knows nothing yet
			}
		}})
	ph.hosted, ph.endHost = fwd.serves, sup.End
	defer sup.Stop() // before the server ends: every module stops with the hub (S14)
	if d.inside != nil && d.inside.supervises != nil {
		d.inside.supervises(sup)
	}
	sup.Start()
	ph.register = func(data []byte) []byte {
		return a.register(data, func(changed bool) error {
			if changed {
				if err := files.Write(bookFile, a.book.bytes(), owner); err != nil {
					return err
				}
			}
			if ws := readRegister(data).Workspace; ws != "" {
				return a.values(ws)
			}
			return nil
		}, sup)
	}
	again := func(why string, known bool) {
		if !known { // no module host outlived the crash to tell of the sessions, so one counts as open (HUB1.11)
			ph.sessions.seen("open before the crash", true, c.Now())
		}
		ph.finding(faultFinding(string(errid.HubAgain), ModuleName, "warning", "SE's hub started again by itself: "+why))
	}
	if why = d.noted(why, words); why != "" {
		again(why, known)
	}
	ph.starts.each(servicesPart(d.Version, sup))
	ph.starts.each(ph.machine.starter) // first: every workspace gets the machine findings before a part sees it
	defer ph.close()
	if _, err := (natsConn{nc: nc}).SubscribeEach(registerSubject, func(ask []byte) []byte { // one that opens slowly holds no other
		reply := ph.register(ask)
		if reply != nil {
			// A client's workspace opens with no hook (HUB1.9 F4), before the reply: the client's first ask finds
			// the responders of the parts (SET1.1).
			opens(ask, reply, ph.workspace)
			// The parts of the module host write most values. A call waits for them, and a read of a value does not: a client
			// that came first after a start would read the defaults.
			sup.Await(module.HostName, hostUpWait, waitIn(ask))
			fwd.await(readRegister(ask).Workspace, min(waitIn(ask), module.HostWait))
		}
		return reply
	}); err != nil {
		return err
	}
	there := func(top string) bool { _, err := d.Files(top, nil).List("."); return err == nil }
	if _, err := (natsConn{nc: nc}).Subscribe(crashSubject, func(b []byte) []byte { // a client started this hub first
		var k crash
		if json.Unmarshal(b, &k) != nil {
			return nil
		}
		k.take(values)
		ph.sessions.take(k.Sessions)
		if k.Why != "" {
			why := k.Why
			if words == "" && !young { // else this hub told it at its start
				why = d.noted(why, "")
			}
			again(why, k.Sessions != nil)
		}
		go ph.reopen(k.Open, there)
		return []byte("{}")
	}); err != nil {
		return err
	}
	if err := nc.Flush(); err != nil {
		return err
	}
	me := Standing{URL: url(), Pid: d.Process.Pid(), Admin: a.admin, Since: c.Now().Unix()}
	defer func() { // remove the standing file only while it is still this hub's
		if st, err := m.Standing(); err == nil && st == me {
			_ = files.Remove(standingFile, owner)
		}
	}()
	var touched atomic.Int64 // the last post through a part, in Unix nanoseconds (H11)
	host := Host{Workspace: ph.workspace, Touch: func() { touched.Store(c.Now().UnixNano()) },
		Finding: ph.finding, Clear: ph.clear, Env: d.Env,
		Each: ph.starts.each, Session: func(id string, open bool) { ph.session(id, open, c.Now()) }}
	for _, x := range rec.Components {
		if len(x.Parts) == 0 {
			continue
		}
		hc, err := into(ModuleAccount(x.Name, x.Version))
		if err != nil {
			return err
		}
		defer hc.Close()
		f, err := newForward(hc, host, x.Parts)
		if err != nil {
			return err
		}
		switch {
		case x.Name == module.HostName:
			ph.setTell(func(l Left) { _ = f.conn.Publish(module.StandSubject, mustJSON(l)) })
		case !slices.ContainsFunc(d.Apart, func(a resolve.Apart) bool { return a.Name == x.Name }): // the workspaces whose project names the module
			f.wants = func(top string) bool { return names(d.Files(top, nil), x.Name) }
		}
		defer f.close()
		fwd.add(x.Name, f)
	}
	for _, r := range contracts.Installed.Broken {
		ph.finding(unfit(r))
	}
	var broken []stuck // the parts that are stuck now
	idled := false
	defer func() { // after the door took its last hook, and before the parts and the module host stop
		if idled && ph.sessions.live(c.Now()) {
			end = ErrWoken
		}
		if HandsOver(end) {
			if d.Left != nil {
				_, _ = m.claim(handMark)
			}
			ph.drop(broken) // no ask waits for a part that is stuck
			stand = ph.stand()
			ph.leave()
		}
	}()
	for _, p := range parts {
		stop, err := p(host)
		if err != nil {
			return err
		}
		defer within(partStopWait, stop)
	}
	for _, f := range fwd.all() { // after the daemon's own parts: the parts of the module host ask them at their start (vc/read)
		ph.starts.each(f.starter)
	}
	defer fwd.stopParts(partStopWait) // first of all: the door takes no more hooks, and the rest still answers the last ones
	// Only now does a client find the hub: its first ask finds every part.
	if err := files.Write(standingFile, mustJSON(me), owner); err != nil {
		return err
	}
	lost := m.loses(me)
	m.Release() // of the last daemon, or of a hook that waited no longer: a hub stands, so none is starting
	go ph.reopen(reopen, there)
	tick := min(max(idle/10, 10*time.Millisecond), time.Second)
	w := idleWatch{idle: idle, last: c.Now()}
	pw := newProgramWatch(d.Runs, d.Program, d.Gone) // a new install replaces the program: this daemon stops (HUB1.10)
	for {
		select {
		case <-done:
			return nil
		case s := <-ph.again:
			broken = append(broken, s)
		case <-c.After(tick):
			sup.Tick()
			ph.starts.renewAll()
			if t := time.Unix(0, touched.Load()); t.After(w.last) {
				w.last = t
			}
			if ph.sessions.live(c.Now()) { // an open session of the harness holds the hub (HUB1.11)
				w.last = c.Now()
			}
			if w.done(c.Now(), users(s)) {
				idled = true
				return nil
			}
			if stop, err := pw.check(); stop {
				return err
			}
			if d.Modules.now() != modules {
				return ErrReplaced
			}
			if lost() {
				return ErrLost
			}
		}
		broken = slices.DeleteFunc(broken, stuck.recovered)
		if len(broken) > 0 { // else the tries of this minute are used up: the finding stays, and a later tick tries again
			if _, ok := AgainEnv([]string{againEnv + "=" + d.Env[againEnv]}, broken[0].why, c.Now()); ok {
				go func() { // once the door takes no more hooks: each one that then waits for the stuck part is told
					<-c.After(dropAfter)
					ph.drop(broken)
				}()
				return fmt.Errorf("%w: %s", ErrStuck, broken[0].why)
			}
		}
	}
}

// into gives the hub's own connection into account: it counts as no client (S14).
func into(s *server.Server, a *auth, account string) (Conn, error) {
	c, err := nats.Connect(s.ClientURL(), nats.UserInfo(hubUser+account, a.admin), nats.Name(hubUser),
		nats.InProcessServer(s))
	if err != nil {
		return nil, err
	}
	return natsConn{nc: c, services: &services{version: a.version}}, nil
}

// filled gives the workspaces that have values here, also those that came over and that nobody used since.
func (a *auth) filled() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []string
	for ws := range a.book {
		if acc, err := a.srv.LookupAccount(accountOf(ws)); err == nil && acc.JetStreamUsage().Streams > 0 {
			out = append(out, ws)
		}
	}
	return out
}

// dropClients ends the connection of each client of the server.
func dropClients(s *server.Server) {
	z, err := s.Connz(&server.ConnzOptions{Limit: 1 << 16, Username: true})
	if err != nil {
		return
	}
	for _, c := range z.Conns {
		if c.Name != hubUser && strings.HasPrefix(c.Account, "ws-") {
			_ = s.DisconnectClientByID(c.Cid)
		}
	}
}

// dropAfter is how long the bus of a stuck part stays open when the daemon leaves: closed at once, it would tell each
// hook that the door still takes that nobody checked it, where the next daemon would check it.
const dropAfter = 100 * time.Millisecond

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

// readRecordFile reads the install record at path; no record, or a broken one, gives no modules: the hub runs
// without them, and the installer repairs the record.
func readRecordFile(d Doors, path string) Record {
	if path == "" {
		return Record{}
	}
	b, _ := d.read(path)
	r, _ := ReadRecord(b)
	return r
}

// waitIn gives how long the client that asks can wait for the module host: hostUpWait where it does not say it.
func waitIn(ask []byte) time.Duration {
	d, err := time.ParseDuration(readRegister(ask).Wait)
	if err != nil {
		return hostUpWait
	}
	return d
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
	version   string          // the version of SE, for the services
	imported  map[string]bool // the workspace accounts that import the claims
}

func (a *auth) Check(c server.ClientAuthentication) bool {
	o := c.GetOpts()
	t := o.Token
	acc, ok := a.of(t)
	var may *server.Permissions
	if strings.HasPrefix(acc, "ws-") { // a client asks and does not answer: only the hub hears a request (MOD1 D15)
		may = &server.Permissions{Subscribe: &server.SubjectPermission{Deny: []string{Requests}}}
	}
	if t == a.sys && a.sys != "" {
		c.RegisterUser(&server.User{Username: "se-hub-sys", Account: a.srv.SystemAccount()})
		return true
	}
	if own, found := strings.CutPrefix(o.Username, hubUser); found && o.Password == a.admin && own != "" {
		acc, ok, may = own, true, nil
	}
	if !ok {
		return false
	}
	account, _ := a.srv.LookupOrRegisterAccount(acc)
	c.RegisterUser(&server.User{Username: acc, Account: account, Permissions: may})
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
	// The limits: memory for the values; up to MaxStore on disk for the records (HUB1.5 V2, LOG1.4 L5).
	return acc.EnableJetStream(map[string]server.JetStreamAccountLimits{"": {MaxMemory: -1, MaxStore: MaxStore,
		MaxStreams: -1, MaxConsumers: -1}})
}

// rest frees what the server holds for the workspace ws, unless a client is still there. Its records stay on the disk, and values
// brings it back.
func (a *auth) rest(ws string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if slices.Contains(users(a.srv), accountOf(ws)) {
		return
	}
	if acc, err := a.srv.LookupAccount(accountOf(ws)); err == nil && acc.JetStreamEnabled() {
		_ = acc.DisableJetStream()
	}
}

// mustJSON gives v as JSON; v is a plain struct.
func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
