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
	Other func(f *Fake)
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
	defer f.mu.Unlock()
	for _, h := range f.hubs {
		h.mu.Lock()
		h.alive = false
		h.mu.Unlock()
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

// Spawn starts a hub in memory. It reads the book from the fake's disk and writes the standing file.
func (f *Fake) Spawn() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.spawns++
	h := &fakeHub{url: fmt.Sprintf("fake://hub/%d", f.spawns), admin: newToken(), alive: true,
		book: loadBook(f.disk), subs: map[string][]*fakeSub{}, claims: newTally()}
	h.subs[adminAccount+" "+registerSubject] = []*fakeSub{{fn: func(ask []byte) []byte {
		reply, changed := h.book.register(ask, newToken)
		if changed {
			f.mu.Lock()
			f.disk = h.book.bytes()
			f.mu.Unlock()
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
	if !ok {
		return nil, ErrUnknownToken
	}
	return &fakeConn{hub: h, account: acc}, nil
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
	buckets memBuckets            // account and bucket name -> bucket
	claims  *tally                // the claims of every account (HUB1.7)
}

type fakeSub struct {
	conn *fakeConn
	fn   func([]byte) []byte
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
	closed  bool
}

func (c *fakeConn) subs(subject string) ([]*fakeSub, error) {
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	if !c.hub.alive || c.closed {
		return nil, errors.New("nats: connection closed")
	}
	return append([]*fakeSub(nil), c.hub.subs[c.account+" "+subject]...), nil
}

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

// Close ends the connection and removes its subscriptions, as the real hub does. The hub drops its claims, as on
// the server's disconnect event.
func (c *fakeConn) Close() {
	defer func() {
		for subject, data := range c.hub.claims.drop(c.holder()) {
			c.hub.everyAccount(subject, data)
		}
	}()
	c.hub.mu.Lock()
	defer c.hub.mu.Unlock()
	c.closed = true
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
