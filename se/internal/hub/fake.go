package hub

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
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
		if h.alive() {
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
	h := newFakeHub()
	h.url, h.admin, h.book = fmt.Sprintf("fake://hub/%d", f.spawns), newToken(), loadBook(f.disk)
	h.unlock = func() { f.mu.Lock(); unlock(); f.mu.Unlock() }
	h.subs[adminAccount+" "+registerSubject] = []*sub{{fn: func(ask []byte) []byte {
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
		if one.url == url && one.alive() {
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
		if one.alive() {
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
		if h.down {
			return nil, h.closed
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

// fakeHub is a hub of the fake machine: a router whose accounts come from the token book, the admin token and the
// grants of module tokens.
type fakeHub struct {
	*router
	url    string
	admin  string
	book   book              // guarded by router.mu
	grants map[string]string // module token -> module account; guarded by router.mu
	unlock func()
}

// newFakeHub gives a hub in memory with no accounts but the module host's (Forwarded).
func newFakeHub() *fakeHub {
	return &fakeHub{router: newRouter("the fake hub", errors.New("nats: connection closed")), grants: map[string]string{}}
}

// end ends the hub as a kill does: its connections end and its lock goes.
func (h *fakeHub) end() {
	was := h.alive()
	h.router.end()
	if was && h.unlock != nil {
		h.unlock()
	}
}
