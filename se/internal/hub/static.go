package hub

// The router: messages go from subject to subscriber in the memory of one process. The resident of the machine runs
// every workspace on one router. With the hub off (HUB1.3, DEC17, CR-17), for the benchmark, an se process runs its
// bus on a router of its own, and starts and joins no resident. A test makes one per case.

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
)

// OffEnv is the switch: SE_HUB_OFF=1 turns the hub off (S1). The benchmark sets it for its run with the hub off.
const OffEnv = "SE_HUB_OFF"

// Off says whether env switches the hub off. Only the value 1 does.
func Off(env map[string]string) bool { return env[OffEnv] == "1" }

// Conn is one connection to the router. A bus runs over it.
type Conn interface {
	// Subscribe calls fn with each request on subject; fn's result is its answer when it is not nil.
	Subscribe(subject string, fn func(data []byte) []byte) (stop func(), err error)
	Request(subject string, data []byte, timeout time.Duration) ([]byte, error)
	Flush() error
	Close()
	// Bucket opens the key-value bucket name, or makes it (HUB1.5).
	Bucket(name string) (Bucket, error)
}

// errClosed is the error of a closed connection.
var errClosed = errors.New("the connection to the router is closed")

// Static is the router. A request runs its responder in a goroutine and gives up after the timeout (S4), so a
// responder that hangs holds neither its caller nor the next ask.
type Static struct {
	mu      sync.Mutex
	subs    map[string][]*sub // subject -> subscriptions, in the order they came
	buckets memBuckets        // the values (HUB1.5)
	clock   sio.Clock
}

// NewStatic gives a router with no subscriptions, whose requests wait for their answers by the clock c (the hub is
// no door, DEC-U63). A write calls the watchers at once, in the writer's goroutine.
func NewStatic(c sio.Clock) *Static { return &Static{subs: map[string][]*sub{}, clock: c} }

// newQueued gives the router of the resident: each watcher gets the writes in a goroutine of its own, in order, so a
// watcher that is slow, hangs or fails does not hold the writer.
func newQueued(c sio.Clock) *Static {
	s := NewStatic(c)
	s.buckets.queued = true
	return s
}

// sub is one subscription: its connection and its handler.
type sub struct {
	conn *memConn
	fn   func([]byte) []byte
}

// Conn gives a new connection to the router.
func (s *Static) Conn() Conn { return &memConn{r: s, done: make(chan struct{})} }

// OpenStatic loads the wiring of c, refuses to start on a fault, and gives the bus of workspace on router r.
func OpenStatic(r *Static, clock sio.Clock, workspace string, c Contracts, o Options) (*Bus, error) {
	return NewBus(r.Conn(), clock, workspace, c, o)
}

// memConn is one connection to a router. Close removes its subscriptions (S5).
type memConn struct {
	r      *Static
	closed bool          // guarded by r.mu
	done   chan struct{} // closed with the connection
}

// on gives the subscriptions of subject, or the error of a closed connection.
func (c *memConn) on(subject string) ([]*sub, error) {
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	if c.closed {
		return nil, errClosed
	}
	return slices.Clone(c.r.subs[subject]), nil
}

func (c *memConn) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	if strings.ContainsAny(subject, " *>") {
		return nil, fmt.Errorf("the router takes no wildcard subject: %q", subject)
	}
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	if c.closed {
		return nil, errClosed
	}
	s := &sub{conn: c, fn: fn}
	c.r.subs[subject] = append(c.r.subs[subject], s)
	return func() {
		c.r.mu.Lock()
		defer c.r.mu.Unlock()
		c.r.subs[subject] = slices.DeleteFunc(c.r.subs[subject], func(x *sub) bool { return x == s })
	}, nil
}

func (c *memConn) Request(subject string, data []byte, timeout time.Duration) ([]byte, error) {
	subs, err := c.on(subject)
	if err != nil {
		return nil, err
	}
	if len(subs) == 0 {
		return nil, ErrNoResponders
	}
	got := make(chan []byte, 1)
	go func() {
		for _, s := range subs {
			if r := s.fn(slices.Clone(data)); r != nil {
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

func (c *memConn) Flush() error {
	_, err := c.on("")
	return err
}

// Close ends the connection: its subscriptions and its watches get nothing more.
func (c *memConn) Close() {
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	if c.closed {
		return
	}
	c.closed = true
	close(c.done)
	for key, l := range c.r.subs {
		c.r.subs[key] = slices.DeleteFunc(slices.Clone(l), func(s *sub) bool { return s.conn == c })
	}
}

// Bucket gives the bucket name in the router's memory. It lives as long as the router: a value outlives the bus that
// wrote it (HUB1.5 V12).
func (c *memConn) Bucket(name string) (Bucket, error) {
	if err := c.Flush(); err != nil {
		return nil, err
	}
	return memView{b: c.r.buckets.get(name), open: c.Flush, done: c.done}, nil
}
