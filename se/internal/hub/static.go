package hub

// Hub off (HUB1.3, DEC17, CR-17): a switch that turns the hub off for the tests. With the hub off, the bus of
// HUB1.2 runs on a static router, a Conn inside the process, and se starts and joins no hub daemon. The port, the
// wiring checks, the defaults, the stamps and the refusals stay the bus's code; only the transport changes.

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
)

// OffEnv is the switch: SE_HUB_OFF=1 turns the hub off (S1). The normal tests set it.
const OffEnv = "SE_HUB_OFF"

// Off says whether env switches the hub off. Only the value 1 does.
func Off(env map[string]string) bool { return env[OffEnv] == "1" }

// Static is a router inside one process: it gives each message to the subscribers of its subject. Delivery is
// synchronous: Publish returns once each subscriber ran. A request runs its responder in a goroutine and gives up after
// the timeout (S4).
type Static struct {
	clock   sio.Clock
	mu      sync.Mutex
	subs    map[string][]*sub     // subject -> subscriptions, in the order they came
	claims  *tally                // the claims (HUB1.7)
	keeps   sync.Mutex            // guards the next two
	buckets map[string]*memBucket // also those of file storage: with the hub off, a process keeps its records to its end
	streams map[string]*memStream
}

// errStaticClosed is the error of a closed connection.
var errStaticClosed = errors.New("the connection to the static router is closed")

// NewStatic gives a router with no subscriptions, whose requests wait for their answers by the clock c (the hub is
// no door, DEC-U63). se's main makes one per process and gives it to every bus in Options.Static (S3); a test
// makes one per case.
func NewStatic(c sio.Clock) *Static {
	return &Static{clock: c, subs: map[string][]*sub{}, claims: newTally()}
}

// Conn gives a new connection to the router.
func (s *Static) Conn() Conn { return &memConn{r: s} }

// OpenStatic loads the wiring of c, refuses to start on a fault, and gives the bus of workspace on router r. It
// starts and joins no hub.
func OpenStatic(r *Static, clock sio.Clock, workspace string, c Contracts, o Options) (*Bus, error) {
	b, err := prepare(clock, workspace, c, o)
	if err != nil {
		return nil, err
	}
	b.off = true
	return b.connect(r.Conn())
}

// sub is one subscription: its connection and its handler.
type sub struct {
	conn  *memConn
	group bool // a responder: one of them gets each request
	fn    func([]byte) []byte
}

// send gives data to the subscribers of subject, as the hub does with a message and with its stream of counts.
func (s *Static) send(subject string, data []byte) {
	s.mu.Lock()
	subs := slices.Clone(s.subs[subject])
	s.mu.Unlock()
	for _, x := range subs {
		x.fn(slices.Clone(data))
	}
}

// memConn is one connection to the static router. Close removes its subscriptions (S5).
type memConn struct {
	r      *Static
	closed bool // guarded by r.mu
}

// subs gives the subscriptions of subject, or the error of a closed connection.
func (c *memConn) subs(subject string) ([]*sub, error) {
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	if c.closed {
		return nil, errStaticClosed
	}
	return slices.Clone(c.r.subs[subject]), nil
}

func (c *memConn) Publish(subject string, data []byte) error {
	if err := c.Flush(); err != nil {
		return err
	}
	c.r.send(subject, data)
	return nil
}

func (c *memConn) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	return c.subscribe(subject, &sub{conn: c, fn: fn})
}

func (c *memConn) Answer(e Endpoint, fn func([]byte) []byte) (func(), error) {
	return c.subscribe(e.Subject, &sub{conn: c, fn: fn, group: true})
}

func (c *memConn) subscribe(subject string, s *sub) (func(), error) {
	if strings.ContainsAny(subject, " *>") {
		return nil, fmt.Errorf("the static router takes no wildcard subject: %q", subject)
	}
	if _, err := c.subs(subject); err != nil {
		return nil, err
	}
	c.r.mu.Lock()
	c.r.subs[subject] = append(c.r.subs[subject], s)
	c.r.mu.Unlock()
	return func() {
		c.r.mu.Lock()
		defer c.r.mu.Unlock()
		c.r.subs[subject] = slices.DeleteFunc(c.r.subs[subject], func(x *sub) bool { return x == s })
	}, nil
}

func (c *memConn) Request(subject string, data []byte, timeout time.Duration) ([]byte, error) {
	subs, err := c.subs(subject)
	if err != nil {
		return nil, err
	}
	if isClaim(subject) { // the hub answers the claims, with the connection as holder
		reply, changed := c.r.claims.answer(subject, data, c.holder())
		if changed != nil {
			c.r.send(changed.subject, changed.data)
		}
		return reply, nil
	}
	got := make(chan []byte, 1)
	go func() { // every subscriber gets the request, as on the real hub, and one responder
		var first []byte
		answered := false
		for _, s := range subs {
			if s.group && answered {
				continue
			}
			answered = answered || s.group
			if r := s.fn(slices.Clone(data)); first == nil {
				first = r
			}
		}
		got <- first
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
	_, err := c.subs("")
	return err
}

// holder names the connection as a holder of claims.
func (c *memConn) holder() string { return fmt.Sprintf("%p", c) }

// Close ends the connection and removes its subscriptions, as the real hub does. The hub drops its claims, as on the
// server's disconnect event.
func (c *memConn) Close() {
	defer func() {
		for _, x := range c.r.claims.drop(c.holder()) {
			c.r.send(x.subject, x.data)
		}
	}()
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	c.closed = true
	for subject, l := range c.r.subs {
		c.r.subs[subject] = slices.DeleteFunc(slices.Clone(l), func(s *sub) bool { return s.conn == c })
	}
}

// Bucket gives the bucket name in the router's memory. It lives as long as the router: the values of a process with
// the hub off outlive a closed bus of that process (HUB1.5 V12).
func (c *memConn) Bucket(name string, _ Storage) (Bucket, error) {
	if err := c.Flush(); err != nil {
		return nil, err
	}
	b, err := once(&c.r.keeps, &c.r.buckets, name, func() (*memBucket, error) {
		return &memBucket{entries: map[string]memEntry{}, watchers: map[string][]*memWatcher{}}, nil
	})
	return memView{b: b, open: c.Flush}, err
}

// Stream gives the stream name in the router's memory. The subjects are the real hub's concern: here every subject is
// taken.
func (c *memConn) Stream(name string, _ []string, l StreamLimits) (Stream, error) {
	if err := c.Flush(); err != nil {
		return nil, err
	}
	st, err := once(&c.r.keeps, &c.r.streams, name, func() (*memStream, error) { return &memStream{}, nil })
	st.mu.Lock()
	st.limit = l.MaxBytes // a later call sets the limits again
	st.mu.Unlock()
	return memStreamView{s: st, open: c.Flush}, err
}
