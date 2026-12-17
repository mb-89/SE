package hub

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
)

// Fake is a machine in memory. Spawn starts a hub in memory that keeps accounts apart as the real one does; its
// token book lives on the fake's disk, so it survives a killed hub. The waits run on the clock the fake is given.
type Fake struct {
	mu       sync.Mutex
	clock    sio.Clock
	standing *Standing
	claim    *time.Time
	disk     []byte // workspaces.json
	hubs     []*fakeHub
	spawns   int
	// Silent makes a spawned daemon write no standing file (a daemon that fails to start).
	Silent bool
	// Other runs on each read of the standing file: a test uses it to act as a second caller.
	Other   func(f *Fake)
	locks   map[string]bool // the OS locks of the machine (osdoor.TryLock): the hub lock
	refused []error         // the daemons that stopped at the hub lock
	sup     *Supervisor
}

// tryLock is the machine's TryLock: a lock is held until its unlock.
func (f *Fake) tryLock(path string) (func(), bool, error) {
	if f.locks == nil {
		f.locks = map[string]bool{}
	}
	if f.locks[path] {
		return nil, true, nil
	}
	f.locks[path] = true
	return func() { delete(f.locks, path) }, false, nil
}

// Refused gives the errors of the daemons that stopped at the hub lock.
func (f *Fake) Refused() []error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]error(nil), f.refused...)
}

// NewFake gives a machine in memory with no hub, on clock c.
func NewFake(c sio.Clock) *Fake { return &Fake{clock: c} }

// Spawns counts the daemons the fake started.
func (f *Fake) Spawns() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.spawns
}

// HoldClaim makes another caller hold the start claim, taken at the time at.
func (f *Fake) HoldClaim(at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.claim = &at
}

// Kill ends the hub that runs, as SIGKILL does: its connections end and the standing file stays behind.
func (f *Fake) Kill() {
	f.mu.Lock()
	hubs := append([]*fakeHub(nil), f.hubs...)
	f.mu.Unlock()
	for _, h := range hubs { // end takes f.mu to free the hub lock
		h.end()
	}
}

// Running says whether a hub runs.
func (f *Fake) Running() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, h := range f.hubs {
		if h.isAlive() {
			return true
		}
	}
	return false
}

func (f *Fake) Standing() (Standing, error) {
	if f.Other != nil {
		f.Other(f)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.standing == nil {
		return Standing{}, errors.New("no standing file")
	}
	return *f.standing, nil
}

func (f *Fake) Claim() (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.clock.Now()
	if f.claim != nil && now.Sub(*f.claim) <= claimStale {
		return false, nil
	}
	f.claim = &now
	return true, nil
}

func (f *Fake) Release() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.claim = nil
}

// Spawn starts a hub in memory. It takes the hub lock, reads the book from the fake's disk and writes the
// standing file. A daemon that finds the lock held stops, as the real one does (S1).
func (f *Fake) Spawn() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.spawns++
	unlock, err := lockHub(f.tryLock, "/run")
	if err != nil {
		f.refused = append(f.refused, err)
		return nil // the daemon started and stopped at its lock; the caller does not wait for it
	}
	h := &fakeHub{url: fmt.Sprintf("fake://hub/%d", f.spawns), admin: newToken(), alive: true,
		book: loadBook(f.disk), subs: map[string][]*fakeSub{}, grants: map[string]string{},
		claims: newTally(),
		unlock: func() { f.mu.Lock(); unlock(); f.mu.Unlock() }}
	h.subs[adminAccount+" "+registerSubject] = []*fakeSub{{fn: func(ask []byte) []byte {
		h.mu.Lock()
		reply, changed := h.book.register(ask, newToken)
		h.mu.Unlock()
		if changed {
			f.mu.Lock()
			f.disk = h.book.bytes()
			f.mu.Unlock()
		}
		f.mu.Lock()
		sup := f.sup
		f.mu.Unlock()
		if ws, modules, token, ok := registered(ask, reply); ok && sup != nil {
			h.mu.Lock()
			acc, _ := h.book.account(token)
			h.mu.Unlock()
			if err := sup.Register(ws, acc, modules); err != nil {
				return refusedReply(asRefusal(err, registerSubject, "the hub"))
			}
		}
		return reply
	}}}
	f.hubs = append(f.hubs, h)
	if !f.Silent {
		f.standing = &Standing{URL: h.url, Pid: 1000 + f.spawns, Admin: h.admin}
	}
	return nil
}

func (f *Fake) Dial(url, token string) (Conn, error) {
	f.mu.Lock()
	var h *fakeHub
	for _, one := range f.hubs {
		if one.url == url && one.isAlive() {
			h = one
		}
	}
	f.mu.Unlock()
	if h == nil {
		return nil, fmt.Errorf("no hub answers at %s", url)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	acc, ok := h.book.account(token)
	if token == h.admin {
		acc, ok = adminAccount, true
	}
	if a, granted := h.grants[token]; granted {
		acc, ok = a, true
	}
	if !ok {
		return nil, ErrUnknownToken
	}
	return h.conn(acc), nil
}

// Supervise gives the supervisor of the hub that runs, as the daemon makes it: the hub's own connections, the
// grants of module tokens and the hub's address are the fake's. The register of a workspace reaches it.
func (f *Fake) Supervise(c SuperviseConfig) *Supervisor {
	f.mu.Lock()
	var h *fakeHub
	for _, one := range f.hubs {
		if one.isAlive() {
			h = one
		}
	}
	f.mu.Unlock()
	if h == nil {
		panic("no hub runs")
	}
	c.Dial = func(account string) (Conn, error) {
		h.mu.Lock()
		defer h.mu.Unlock()
		if !h.alive {
			return nil, errors.New("nats: connection closed")
		}
		return h.conn(account), nil
	}
	c.Grant = func(token, account string) {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.grants[token] = account
	}
	c.URL = h.url
	s := NewSupervisor(c)
	f.mu.Lock()
	f.sup = s
	f.mu.Unlock()
	return s
}

// newToken gives 32 random bytes in hex (HUB1 D3).
func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

type fakeHub struct {
	mu      sync.Mutex
	url     string
	admin   string
	alive   bool
	book    book
	subs    map[string][]*fakeSub // account and subject -> subscriptions
	wild    []*fakeSub            // subscriptions with a wildcard
	grants  map[string]string     // module token -> module account
	buckets memBuckets            // account and bucket name -> bucket
	claims  *tally                // the claims of every account (HUB1.7)
	conns   []*fakeConn
	unlock  func()
}

type fakeSub struct {
	fn      func([]byte) []byte
	conn    *fakeConn // a wildcard subscription: its connection, account, pattern and handler
	account string
	pattern string
	any     func(subject string, data []byte) []byte
}

// conn gives a new connection into account (h.mu held).
func (h *fakeHub) conn(account string) *fakeConn {
	c := &fakeConn{hub: h, account: account, done: make(chan struct{})}
	h.conns = append(h.conns, c)
	return c
}

// end ends the hub as a kill does: its connections end and its lock goes.
func (h *fakeHub) end() {
	h.mu.Lock()
	was := h.alive
	h.alive = false
	conns := h.conns
	h.conns = nil
	h.mu.Unlock()
	for _, c := range conns {
		c.Close()
	}
	if was && h.unlock != nil {
		h.unlock()
	}
}

// matches says whether the subject matches the pattern, with * for one part and > for the rest.
func matches(pattern, subject string) bool {
	p, s := strings.Split(pattern, "."), strings.Split(subject, ".")
	for i, part := range p {
		if part == ">" {
			return len(s) > i
		}
		if i >= len(s) || (part != "*" && part != s[i]) {
			return false
		}
	}
	return len(p) == len(s)
}

func (h *fakeHub) isAlive() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.alive
}

// fakeConn is a connection to a hub in memory. Delivery is synchronous: Publish returns once each subscriber ran.
type fakeConn struct {
	hub     *fakeHub
	account string
	closed  bool          // guarded by hub.mu
	done    chan struct{} // closed with the connection
}

func (c *fakeConn) subs(subject string) ([]*fakeSub, error) {
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	if !c.hub.alive || c.closed {
		return nil, errors.New("nats: connection closed")
	}
	out := append([]*fakeSub(nil), c.hub.subs[c.account+" "+subject]...)
	for _, w := range c.hub.wild {
		if w.account == c.account && matches(w.pattern, subject) {
			any := w.any
			out = append(out, &fakeSub{fn: func(b []byte) []byte { return any(subject, b) }})
		}
	}
	return out, nil
}

// Add serves a subject with wildcards (module.Endpoints): fn gets the subject of each message.
func (c *fakeConn) Add(_, subject string, fn func(subject string, data []byte) []byte) error {
	if _, err := c.subs(""); err != nil {
		return err
	}
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	c.hub.wild = append(c.hub.wild, &fakeSub{conn: c, account: c.account, pattern: subject, any: fn})
	return nil
}

// Closed is closed when the connection ends (module.Endpoints).
func (c *fakeConn) Closed() <-chan struct{} { return c.done }

func (c *fakeConn) Publish(subject string, data []byte) error {
	subs, err := c.subs(subject)
	for _, s := range subs {
		s.fn(append([]byte(nil), data...))
	}
	return err
}

func (c *fakeConn) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	if strings.ContainsAny(subject, " *>") {
		return nil, fmt.Errorf("the fake hub takes no wildcard subject: %q", subject)
	}
	if _, err := c.subs(subject); err != nil {
		return nil, err
	}
	s := &fakeSub{conn: c, fn: fn}
	key := c.account + " " + subject
	c.hub.mu.Lock()
	c.hub.subs[key] = append(c.hub.subs[key], s)
	c.hub.mu.Unlock()
	return func() {
		c.hub.mu.Lock()
		defer c.hub.mu.Unlock()
		l := c.hub.subs[key]
		for i := range l {
			if l[i] == s {
				c.hub.subs[key] = append(l[:i:i], l[i+1:]...)
				return
			}
		}
	}, nil
}

func (c *fakeConn) Request(subject string, data []byte, _ time.Duration) ([]byte, error) {
	subs, err := c.subs(subject)
	if err != nil {
		return nil, err
	}
	if isClaim(subject) && c.account != adminAccount { // the hub answers the claims, with the connection as holder
		reply, changed := c.hub.claims.answer(subject, data, c.holder())
		if changed != nil {
			var a countAnswer
			_ = json.Unmarshal(changed, &a)
			c.hub.everyAccount(CountSubject(a.Resource), changed)
		}
		return reply, nil
	}
	for _, s := range subs {
		if r := s.fn(append([]byte(nil), data...)); r != nil {
			return r, nil
		}
	}
	return nil, ErrNoResponders
}

func (c *fakeConn) Flush() error {
	_, err := c.subs("")
	return err
}

// holder names the connection as a holder of claims: its account and its identity.
func (c *fakeConn) holder() string { return fmt.Sprintf("%s.%p", c.account, c) }

// everyAccount gives data to the subscribers of subject in every account, as the hub's exported count stream does.
func (h *fakeHub) everyAccount(subject string, data []byte) {
	h.mu.Lock()
	var subs []*fakeSub
	for key, l := range h.subs {
		if strings.HasSuffix(key, " "+subject) {
			subs = append(subs, l...)
		}
	}
	h.mu.Unlock()
	for _, s := range subs {
		s.fn(append([]byte(nil), data...))
	}
}

// Close ends the connection and removes its subscriptions, the wildcard ones too, as the real hub does. The hub
// drops its claims, as on the server's disconnect event.
func (c *fakeConn) Close() {
	defer func() {
		for subject, data := range c.hub.claims.drop(c.holder()) {
			c.hub.everyAccount(subject, data)
		}
	}()
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	if c.closed {
		return
	}
	c.closed = true
	close(c.done)
	left := c.hub.wild[:0]
	for _, w := range c.hub.wild {
		if w.conn != c {
			left = append(left, w)
		}
	}
	c.hub.wild = left
	for key, l := range c.hub.subs {
		kept := l[:0:0]
		for _, s := range l {
			if s.conn != c {
				kept = append(kept, s)
			}
		}
		c.hub.subs[key] = kept
	}
}

// Bucket gives the bucket name of the connection's account, in the hub's memory: a killed hub loses it (DEC-U73).
func (c *fakeConn) Bucket(name string) (Bucket, error) {
	if _, err := c.subs(""); err != nil {
		return nil, err
	}
	return memView{b: c.hub.buckets.get(c.account + " " + name), open: func() error { _, err := c.subs(""); return err }}, nil
}
