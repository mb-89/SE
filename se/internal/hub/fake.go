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
	// Doors hold the build of the programs on this machine (Runs, ID, Program, Stops).
	Doors Doors
	files *memDisk // the file storage of the machine's disk: streams and buckets that outlive a hub (LOG1.4 L6)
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
	if f.files == nil {
		f.files = &memDisk{}
	}
	h.router.disk = f.files
	h.url, h.accounts = fmt.Sprintf("fake://hub/%d", f.spawns), newAccounts(loadBook(f.disk))
	h.unlock = func() { f.mu.Lock(); unlock(); f.mu.Unlock() }
	h.subs[adminAccount+" "+registerSubject] = []*sub{{fn: func(ask []byte) []byte {
		f.mu.Lock()
		sup := f.sup
		f.mu.Unlock()
		return h.register(ask, func(changed bool) error {
			if changed {
				f.mu.Lock()
				f.disk = h.book.bytes()
				f.mu.Unlock()
			}
			return nil
		}, sup)
	}}}
	pw := newProgramWatch(f.Doors, nil)
	pw.Process = fakeProcess(1000 + f.spawns)
	h.subs[adminAccount+" "+placeSubject] = []*sub{{fn: func(ask []byte) []byte {
		b := pw.asked(ask)
		if pw.good != "" { // the real one hands over; here the asker starts the next one
			f.mu.Lock()
			f.standing = nil
			f.mu.Unlock()
			h.end()
		}
		return b
	}}}
	f.hubs = append(f.hubs, h)
	if !f.Silent {
		f.standing = &Standing{URL: h.url, Pid: 1000 + f.spawns, Admin: h.accounts.admin, Build: f.Doors.known()}
	}
	return nil
}

// Mine, Ours and Stop are the ones of the doors.
func (f *Fake) Mine() Build { return f.Doors.Mine() }

func (f *Fake) Ours(o Build) bool { return f.Doors.Ours(o) }

func (f *Fake) Stop(pid int) bool { return f.Doors.Stop(pid) }

// fakeProcess is a process with this number.
type fakeProcess int

func (p fakeProcess) Pid() int                                { return int(p) }
func (fakeProcess) Exe() (string, error)                      { return "/bin/se", nil }
func (fakeProcess) Detached(string, []string, []string) error { return nil }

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
	acc, ok := h.of(token)
	if !ok {
		return nil, ErrUnknownToken
	}
	h.router.mu.Lock()
	defer h.router.mu.Unlock()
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
		h.router.mu.Lock()
		defer h.router.mu.Unlock()
		if h.down {
			return nil, h.closed
		}
		return h.conn(account), nil
	}
	c.Grant = h.grant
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
	*accounts
	url    string
	unlock func()
}

// newFakeHub gives a hub in memory with an empty book (Forwarded).
func newFakeHub() *fakeHub {
	return &fakeHub{router: newRouter("the fake hub", ErrClosed),
		accounts: newAccounts(book{})}
}

// end ends the hub as a kill does: its connections end and its lock goes.
func (h *fakeHub) end() {
	was := h.alive()
	h.router.end()
	if was && h.unlock != nil {
		h.unlock()
	}
}
