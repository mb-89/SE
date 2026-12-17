package hub

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

// Serve runs the hub daemon `se hub` in the runtime folder dir: the embedded NATS server on a random loopback
// port, the token book, and the standing file. It returns when done closes, or once no client came for idle; it
// then removes its standing file. Ported from quackitect's StartBus (bus.go) through SP1's probe.
func Serve(dir string, idle time.Duration, done <-chan struct{}) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, _ := os.ReadFile(Real{Dir: dir}.path(bookFile))
	a := &auth{admin: newToken(), sys: newToken(), book: loadBook(b), imported: map[string]bool{}}
	// JetStream keeps the values in memory only (HUB1.5, DEC-U73); no account may store a file. The server still
	// wants a store folder: it gets jsFolder, emptied at each start, so a killed hub leaves nothing for the next.
	store := filepath.Join(dir, jsFolder)
	if err := os.RemoveAll(store); err != nil {
		return err
	}
	if err := os.MkdirAll(store, 0o700); err != nil {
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
	if !ready(s) {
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
	if _, err := nc.Subscribe(registerSubject, func(m *nats.Msg) {
		a.mu.Lock()
		reply, changed := a.book.register(m.Data, newToken)
		var werr error
		if changed {
			werr = writePrivate(dir, bookFile, a.book.bytes())
		}
		if ws := workspaceOf(m.Data); werr == nil && ws != "" {
			werr = a.values(ws)
		}
		a.mu.Unlock()
		if werr != nil {
			return // no answer: the caller's request times out, and no token is given that a restart would lose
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
	tick := time.NewTicker(min(max(idle/10, 10*time.Millisecond), time.Minute))
	defer tick.Stop()
	last := time.Now()
	for {
		select {
		case <-done:
			return nil
		case <-tick.C:
			if s.NumClients() > ownConns { // the hub's own connections do not count
				last = time.Now()
			} else if time.Since(last) >= idle {
				return nil
			}
		}
	}
}

// ownConns is the number of the daemon's own connections: the admin connection and the one to the system account
// (HUB1.7).
const ownConns = 2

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

// auth binds a connection to the account of its token; an unknown token is refused.
type auth struct {
	srv      *server.Server
	admin    string
	sys      string // the token of the daemon's own connection to the system account (HUB1.7)
	mu       sync.Mutex
	book     book
	imported map[string]bool // the workspace accounts that import the claims
}

func (a *auth) Check(c server.ClientAuthentication) bool {
	t := c.GetOpts().Token
	a.mu.Lock()
	acc, ok := a.book.account(t)
	a.mu.Unlock()
	if t == a.admin {
		acc, ok = adminAccount, true
	}
	if t == a.sys && a.sys != "" {
		c.RegisterUser(&server.User{Username: "se-hub-sys", Account: a.srv.SystemAccount()})
		return true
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
