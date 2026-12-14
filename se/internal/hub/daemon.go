package hub

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"

	"se/internal/io/clock"
	"se/internal/io/osdoor"
)

// Serve runs the hub daemon `se hub` in the runtime folder dir: the embedded NATS server on a random loopback
// port, the token book, and the standing file. It returns when done closes, or once no client came for idle; it
// then removes its standing file. Ported from quackitect's StartBus (bus.go) through SP1's probe. record is the
// path of the install record components.json; the hub starts its modules (HUB1.4).
func Serve(dir string, idle time.Duration, done <-chan struct{}, record string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	unlock, err := lockHub(osdoor.Real{}.TryLock, dir) // before the port opens: one hub per machine (S1)
	if err != nil {
		return err
	}
	defer unlock()
	b, _ := os.ReadFile(Real{Dir: dir}.path(bookFile))
	a := &auth{admin: newToken(), book: loadBook(b), grants: map[string]string{}}
	s, err := server.NewServer(&server.Options{
		Host: "127.0.0.1", Port: server.RANDOM_PORT, NoLog: true, NoSigs: true,
		MaxPayload: 8 << 20, CustomClientAuthentication: a,
	})
	if err != nil {
		return err
	}
	a.srv = s
	go s.Start()
	defer func() { s.Shutdown(); s.WaitForShutdown() }()
	if !ready(s) {
		return errors.New("the hub did not get ready in " + startWait.String())
	}
	nc, err := nats.Connect(s.ClientURL(), nats.Token(a.admin), nats.InProcessServer(s))
	if err != nil {
		return err
	}
	defer nc.Close()
	sup := NewSupervisor(SuperviseConfig{Clock: clock.Real{}, Procs: &RealProcs{}, Record: readRecordFile(record),
		URL: s.ClientURL(), Locks: dir, Read: os.ReadFile,
		Dial: func(account string) (Conn, error) { // the hub's own connection: it counts as no client (S14)
			c, err := nats.Connect(s.ClientURL(), nats.UserInfo(hubUser+account, a.admin), nats.Name(hubUser),
				nats.InProcessServer(s))
			if err != nil {
				return nil, err
			}
			return natsConn{c}, nil
		},
		Grant: func(token, account string) { a.mu.Lock(); a.grants[token] = account; a.mu.Unlock() }})
	defer sup.Stop() // before the server ends: every module stops with the hub (S14)
	sup.Start()
	if _, err := nc.Subscribe(registerSubject, func(m *nats.Msg) {
		a.mu.Lock()
		reply, changed := a.book.register(m.Data, newToken)
		var werr error
		if changed {
			werr = writePrivate(dir, bookFile, a.book.bytes())
		}
		a.mu.Unlock()
		if werr != nil {
			return // no answer: the caller's request times out, and no token is given that a restart would lose
		}
		if ws, modules, token, ok := registered(m.Data, reply); ok {
			a.mu.Lock()
			acc, _ := a.book.account(token)
			a.mu.Unlock()
			if err := sup.Register(ws, acc, modules); err != nil {
				reply = refusedReply(asRefusal(err, registerSubject, "the hub"))
			}
		}
		_ = m.Respond(reply)
	}); err != nil {
		return err
	}
	if err := nc.Flush(); err != nil {
		return err
	}
	me := Standing{URL: s.ClientURL(), Pid: os.Getpid(), Admin: a.admin}
	if err := writePrivate(dir, standingFile, mustJSON(me)); err != nil {
		return err
	}
	defer func() { // remove the standing file only while it is still this hub's
		if st, err := (Real{Dir: dir}).Standing(); err == nil && st == me {
			_ = os.Remove(Real{Dir: dir}.path(standingFile))
		}
	}()
	tick := time.NewTicker(min(max(idle/10, 10*time.Millisecond), time.Second))
	defer tick.Stop()
	w := idleWatch{idle: idle, last: time.Now()}
	for {
		select {
		case <-done:
			return nil
		case <-tick.C:
			sup.Tick()
			if w.done(time.Now(), users(s)) {
				return nil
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

// readRecordFile reads the install record at path; no record, or a broken one, gives no modules: the hub runs
// without them, and the installer repairs the record.
func readRecordFile(path string) Record {
	if path == "" {
		return Record{}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Record{}
	}
	r, err := ReadRecord(b)
	if err != nil {
		return Record{}
	}
	return r
}

// ready polls the server every 200 µs: ReadyForConnections sleeps 25 ms between its looks (SP1 finding).
func ready(s *server.Server) bool {
	end := time.Now().Add(startWait)
	for time.Now().Before(end) {
		if s.ReadyForConnections(time.Millisecond) {
			return true
		}
		time.Sleep(200 * time.Microsecond)
	}
	return false
}

// auth binds a connection to the account of its token; an unknown token is refused. A module token goes to its
// module account (S7); the hub's own connections name their account and give the admin token as password.
type auth struct {
	srv    *server.Server
	admin  string
	mu     sync.Mutex
	book   book
	grants map[string]string // module token -> module account
}

func (a *auth) Check(c server.ClientAuthentication) bool {
	o := c.GetOpts()
	t := o.Token
	a.mu.Lock()
	acc, ok := a.book.account(t)
	if g, granted := a.grants[t]; granted && t != "" {
		acc, ok = g, true
	}
	a.mu.Unlock()
	if t == a.admin {
		acc, ok = adminAccount, true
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

// mustJSON gives v as JSON; v is a plain struct.
func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
