package hub

// Hub off (HUB1.3, DEC17, CR-17): a switch that turns the hub off for the benchmark. With the hub off, the bus of
// HUB1.2 runs on a static router, a Conn inside the process, and se starts and joins no hub daemon. The port, the
// wiring checks, the defaults, the stamps and the refusals stay the bus's code; only the transport changes.

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
)

// OffEnv is the switch: SE_HUB_OFF=1 turns the hub off (S1). The benchmark sets it for its run with the hub off.
const OffEnv = "SE_HUB_OFF"

// Off says whether env switches the hub off. Only the value 1 does.
func Off(env map[string]string) bool { return env[OffEnv] == "1" }

// errClosed is the error of a closed connection to the static router.
var errClosed = errors.New("the connection to the static router is closed")

// Static is a router inside one process: it gives each message to the subscribers of its subject. Delivery is
// synchronous; a request runs its responder in a goroutine and gives up after the timeout (S4).
type Static struct {
	mu      sync.Mutex
	subs    map[string][]*staticSub // subject -> subscriptions, in the order they came
	clock   sio.Clock               // a request's wait for its answer (S4)
	buckets memBuckets              // the value buckets of the process (HUB1.5)
	claims  *tally                  // the claims of the process (HUB1.7)
}

type staticSub struct {
	conn *staticConn
	fn   func([]byte) []byte
}

// NewStatic gives a router with no subscriptions, whose requests wait for their answers by the clock c (the hub is
// no door, DEC-U63). se's main makes one per process and gives it to every bus in Options.Static (S3); a test
// makes one per case.
func NewStatic(c sio.Clock) *Static {
	return &Static{subs: map[string][]*staticSub{}, clock: c, claims: newTally()}
}

// Conn gives a new connection to the router.
func (s *Static) Conn() Conn { return &staticConn{r: s} }

// OpenStatic loads the wiring of c, refuses to start on a fault, and gives the bus of workspace on router r. It
// starts and joins no hub.
func OpenStatic(r *Static, clock sio.Clock, workspace string, c Contracts, o Options) (*Bus, error) {
	b, err := NewBus(r.Conn(), clock, workspace, c, o)
	if err != nil {
		return nil, err
	}
	b.off = true
	return b, nil
}

// staticConn is one connection to a static router. Close removes its subscriptions (S5).
type staticConn struct {
	r      *Static
	closed bool // guarded by r.mu
}

// to gives the subscriptions of subject, or errClosed.
func (c *staticConn) to(subject string) ([]*staticSub, error) {
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	if c.closed {
		return nil, errClosed
	}
	return append([]*staticSub(nil), c.r.subs[subject]...), nil
}

func (c *staticConn) Publish(subject string, data []byte) error {
	subs, err := c.to(subject)
	for _, s := range subs {
		s.fn(append([]byte(nil), data...))
	}
	return err
}

func (c *staticConn) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	if strings.ContainsAny(subject, " *>") {
		return nil, fmt.Errorf("the static router takes no wildcard subject: %q", subject)
	}
	s := &staticSub{conn: c, fn: fn}
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	if c.closed {
		return nil, errClosed
	}
	c.r.subs[subject] = append(c.r.subs[subject], s)
	return func() { c.r.drop(subject, func(x *staticSub) bool { return x == s }) }, nil
}

// drop removes the subscriptions of subject that gone selects.
func (r *Static) drop(subject string, gone func(*staticSub) bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	kept := r.subs[subject][:0:0]
	for _, x := range r.subs[subject] {
		if !gone(x) {
			kept = append(kept, x)
		}
	}
	if len(kept) == 0 {
		delete(r.subs, subject)
		return
	}
	r.subs[subject] = kept
}

func (c *staticConn) Request(subject string, data []byte, timeout time.Duration) ([]byte, error) {
	subs, err := c.to(subject)
	if err != nil {
		return nil, err
	}
	if isClaim(subject) { // the router answers the claims, with the connection as holder (HUB1.7)
		reply, changed := c.r.claims.answer(subject, data, fmt.Sprintf("%p", c))
		if changed != nil {
			var a countAnswer
			_ = json.Unmarshal(changed, &a)
			_ = c.Publish(CountSubject(a.Resource), changed)
		}
		return reply, nil
	}
	if len(subs) == 0 {
		return nil, ErrNoResponders
	}
	got := make(chan []byte, 1)
	go func() {
		for _, s := range subs {
			if r := s.fn(append([]byte(nil), data...)); r != nil {
				got <- r
				return
			}
		}
		got <- nil
	}()
	select {
	case r := <-got:
		if r == nil {
			return nil, ErrNoResponders
		}
		return r, nil
	case <-c.r.clock.After(timeout):
		return nil, fmt.Errorf("no answer on %s within %v", subject, timeout)
	}
}

func (c *staticConn) Flush() error {
	_, err := c.to("")
	return err
}

func (c *staticConn) Close() {
	c.r.mu.Lock()
	c.closed = true
	subjects := make([]string, 0, len(c.r.subs))
	for s := range c.r.subs {
		subjects = append(subjects, s)
	}
	c.r.mu.Unlock()
	for _, s := range subjects {
		c.r.drop(s, func(x *staticSub) bool { return x.conn == c })
	}
	for subject, data := range c.r.claims.drop(fmt.Sprintf("%p", c)) { // its claims end with it
		subs, _ := (&staticConn{r: c.r}).to(subject)
		for _, x := range subs {
			x.fn(append([]byte(nil), data...))
		}
	}
}

// Bucket gives the bucket name in the router's memory. It lives as long as the router: the values of a process with
// the hub off outlive a closed bus of that process (HUB1.5 V12).
func (c *staticConn) Bucket(name string) (Bucket, error) {
	if _, err := c.to(""); err != nil {
		return nil, err
	}
	return memView{b: c.r.buckets.get(name), open: func() error { _, err := c.to(""); return err }}, nil
}
