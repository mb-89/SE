package hub

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

// Serve runs the hub daemon `se hub` in the runtime folder dir: the embedded NATS server on a random loopback
// port, the token book, and the standing file. It returns when done closes, or once no client came for idle; it
// then removes its standing file. Ported from quackitect's StartBus (bus.go) through SP1's probe. record is the
// path of the install record components.json; the hub starts its modules (HUB1.4).
func Serve(dir string, idle time.Duration, done <-chan struct{}, record string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, _ := os.ReadFile(Real{Dir: dir}.path(bookFile))
	a := &auth{admin: newToken(), book: loadBook(b)}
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
			if s.NumClients() > 1 { // the hub's own connection is one
				last = time.Now()
			} else if time.Since(last) >= idle {
				return nil
			}
		}
	}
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

// auth binds a connection to the account of its token; an unknown token is refused.
type auth struct {
	srv   *server.Server
	admin string
	mu    sync.Mutex
	book  book
}

func (a *auth) Check(c server.ClientAuthentication) bool {
	t := c.GetOpts().Token
	a.mu.Lock()
	acc, ok := a.book.account(t)
	a.mu.Unlock()
	if t == a.admin {
		acc, ok = adminAccount, true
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
