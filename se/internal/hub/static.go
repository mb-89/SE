package hub

// Hub off (HUB1.3, DEC17, CR-17): a switch that turns the hub off for the benchmark. With the hub off, the bus of
// HUB1.2 runs on a static router, a Conn inside the process, and se starts and joins no hub daemon. The port, the
// wiring checks, the defaults, the stamps and the refusals stay the bus's code; only the transport changes.
//
// The static router and the hub of the fake machine (fake.go) are one router in memory: the static router keeps all
// its connections in one account, and its requests wait for their answers by a clock.

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go/micro"

	sio "se/internal/io"
)

// OffEnv is the switch: SE_HUB_OFF=1 turns the hub off (S1). The benchmark sets it for its run with the hub off.
const OffEnv = "SE_HUB_OFF"

// Off says whether env switches the hub off. Only the value 1 does.
func Off(env map[string]string) bool { return env[OffEnv] == "1" }

// Static is a router inside one process: it gives each message to the subscribers of its subject. Delivery is
// synchronous; a request runs its responder in a goroutine and gives up after the timeout (S4).
type Static struct{ *router }

// NewStatic gives a router with no subscriptions, whose requests wait for their answers by the clock c (the hub is
// no door, DEC-U63). se's main makes one per process and gives it to every bus in Options.Static (S3); a test
// makes one per case.
func NewStatic(c sio.Clock) *Static {
	r := newRouter("the static router", errors.New("the connection to the static router is closed"))
	r.clock = c
	return &Static{r}
}

// Conn gives a new connection to the router.
func (s *Static) Conn() Conn {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn("")
}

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

// router routes messages in memory, by account and subject. Delivery is synchronous: Publish returns once each
// subscriber ran.
type router struct {
	mu      sync.Mutex
	name    string            // names the router in the refusal of a wildcard subject
	closed  error             // the error of a closed connection
	down    bool              // the hub was killed: every connection is closed
	subs    map[string][]*sub // account and subject -> subscriptions, in the order they came
	wild    []*sub            // subscriptions with a wildcard
	conns   []*memConn        // the open connections
	ends    []*memEnd         // the endpoints of the micro services (HUB1.6)
	buckets memBuckets        // the value buckets (HUB1.5)
	disk    *memDisk          // the file storage: the fake machine keeps it across a stopped hub (LOG1.4 L6)
	claims  *tally            // the claims of every account (HUB1.7)
	clock   sio.Clock         // set: a request runs its responder in a goroutine and waits by it (S4)
}

func newRouter(name string, closed error) *router {
	return &router{name: name, closed: closed, subs: map[string][]*sub{}, claims: newTally(), disk: &memDisk{}}
}

// sub is one subscription: its connection and its handler; a wildcard subscription has its pattern and a handler
// of the subject.
type sub struct {
	conn    *memConn
	group   bool // a responder: one of them gets each request
	fn      func([]byte) []byte
	pattern string
	any     func(subject string, data []byte) []byte
}

// conn gives a new connection into account (r.mu held).
func (r *router) conn(account string) *memConn {
	c := &memConn{r: r, account: account, done: make(chan struct{})}
	r.conns = append(r.conns, c)
	return c
}

// end ends the router as a kill of its hub does: its connections end.
func (r *router) end() {
	r.mu.Lock()
	r.down = true
	conns := slices.Clone(r.conns)
	r.mu.Unlock()
	for _, c := range conns {
		c.Close()
	}
}

// alive says whether the router's hub runs.
func (r *router) alive() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return !r.down
}

// everyAccount gives data to the subscribers of subject in every account, as the hub's exported count stream does.
func (r *router) everyAccount(c counted) {
	r.mu.Lock()
	var subs []*sub
	for key, l := range r.subs {
		if strings.HasSuffix(key, " "+c.subject) {
			subs = append(subs, l...)
		}
	}
	r.mu.Unlock()
	for _, s := range subs {
		s.fn(slices.Clone(c.data))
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

// memConn is one connection to a router, in one account. Close removes its subscriptions (S5).
type memConn struct {
	r       *router
	account string
	client  bool          // a client of a workspace: it hears no request
	closed  bool          // guarded by r.mu
	done    chan struct{} // closed with the connection
}

// subs gives the subscriptions of subject in the connection's account, or the error of a closed connection.
func (c *memConn) subs(subject string) ([]*sub, error) {
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	if c.r.down || c.closed {
		return nil, c.r.closed
	}
	out := slices.Clone(c.r.subs[c.account+" "+subject])
	for _, w := range c.r.wild {
		if w.conn.account == c.account && matches(w.pattern, subject) {
			any := w.any
			out = append(out, &sub{fn: func(b []byte) []byte { return any(subject, b) }})
		}
	}
	return out, nil
}

// Add serves a subject with wildcards (module.Endpoints): fn gets the subject of each message.
func (c *memConn) Add(_, subject string, fn func(subject string, data []byte) []byte) error {
	if _, err := c.subs(""); err != nil {
		return err
	}
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	c.r.wild = append(c.r.wild, &sub{conn: c, pattern: subject, any: fn})
	return nil
}

// Closed is closed when the connection ends (module.Endpoints).
func (c *memConn) Closed() <-chan struct{} { return c.done }

func (c *memConn) Publish(subject string, data []byte) error {
	subs, err := c.subs(subject)
	for _, s := range subs {
		s.fn(slices.Clone(data))
	}
	return err
}

func (c *memConn) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	return c.subscribe(subject, &sub{conn: c, fn: fn})
}

// AddService refuses a request of a workspace to a client, as the permissions of the real server do (HUB1.6 M10).
func (c *memConn) AddService(e Endpoint, fn func([]byte) []byte) (func(), error) {
	if c.client && matches(Requests, e.Subject) {
		return nil, errNotHeard
	}
	stop, err := c.subscribe(e.Subject, &sub{conn: c, fn: fn, group: true})
	if err != nil {
		return nil, err
	}
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	i := slices.IndexFunc(c.r.ends, func(x *memEnd) bool { return x.conn == c && x.Service == e.Service && x.Subject == e.Subject })
	if i < 0 {
		i = len(c.r.ends)
		c.r.ends = append(c.r.ends, &memEnd{conn: c})
	}
	end := c.r.ends[i]
	end.Endpoint = e
	end.running++
	return func() {
		stop()
		c.r.mu.Lock()
		defer c.r.mu.Unlock()
		end.running--
	}, nil
}

// memEnd is an endpoint of a micro service in memory. One whose responder stopped stays, as on the real hub.
type memEnd struct {
	Endpoint
	conn    *memConn
	running int // its responders
}

// Services gives what each micro service of the account says of itself, in the form of package micro.
func (c *memConn) Services(kind string, got func([]byte)) (func(), error) {
	if _, err := c.subs(""); err != nil {
		return nil, err
	}
	type of struct {
		conn *memConn
		name string
	}
	infos, stats, order := map[of]*micro.Info{}, map[of]*micro.Stats{}, []of{}
	c.r.mu.Lock()
	for _, e := range c.r.ends {
		if e.conn.account != c.account {
			continue
		}
		k := of{e.conn, e.Service}
		if infos[k] == nil {
			id := micro.ServiceIdentity{Name: e.Service, ID: e.conn.holder(), Version: semantic(e.Version), Metadata: e.metadata()}
			infos[k] = &micro.Info{ServiceIdentity: id, Type: micro.InfoResponseType}
			stats[k] = &micro.Stats{ServiceIdentity: id, Type: micro.StatsResponseType}
			order = append(order, k)
		}
		name := strings.ReplaceAll(e.Name, "/", "-")
		infos[k].Endpoints = append(infos[k].Endpoints, micro.EndpointInfo{Name: name, Subject: e.Subject, QueueGroup: answerers,
			Metadata: map[string]string{"name": e.Name}})
		stats[k].Endpoints = append(stats[k].Endpoints, &micro.EndpointStats{Name: name, Subject: e.Subject, QueueGroup: answerers,
			Data: mustJSON(e.Counts.now(e.running == 0))})
	}
	c.r.mu.Unlock()
	for _, k := range order {
		if kind == servicesInfo {
			got(mustJSON(infos[k]))
		} else {
			got(mustJSON(stats[k]))
		}
	}
	return func() {}, nil
}

func (c *memConn) subscribe(subject string, s *sub) (func(), error) {
	if strings.ContainsAny(subject, " *>") {
		return nil, fmt.Errorf("%s takes no wildcard subject: %q", c.r.name, subject)
	}
	if _, err := c.subs(subject); err != nil {
		return nil, err
	}
	if c.client && matches(Requests, subject) { // the real server says it later, and delivers nothing
		return func() {}, nil
	}
	key := c.account + " " + subject
	c.r.mu.Lock()
	c.r.subs[key] = append(c.r.subs[key], s)
	c.r.mu.Unlock()
	return func() {
		c.r.mu.Lock()
		defer c.r.mu.Unlock()
		c.r.subs[key] = slices.DeleteFunc(c.r.subs[key], func(x *sub) bool { return x == s })
	}, nil
}

func (c *memConn) Request(subject string, data []byte, timeout time.Duration) ([]byte, error) {
	subs, err := c.subs(subject)
	if err != nil {
		return nil, err
	}
	if isClaim(subject) && c.account != adminAccount { // the hub answers the claims, with the connection as holder
		reply, changed := c.r.claims.answer(subject, data, c.holder())
		if changed != nil {
			c.r.everyAccount(*changed)
		}
		return reply, nil
	}
	ask := func() (first []byte) { // every subscriber gets the request, as on the real hub, and one responder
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
		return first
	}
	var r []byte
	if c.r.clock == nil {
		r = ask()
	} else {
		got := make(chan []byte, 1)
		go func() { got <- ask() }()
		select {
		case r = <-got:
		case <-c.r.clock.After(timeout):
			return nil, fmt.Errorf("no answer on %s within %v", subject, timeout)
		}
	}
	if r == nil {
		return nil, ErrNoResponders
	}
	return r, nil
}

func (c *memConn) Flush() error {
	_, err := c.subs("")
	return err
}

// holder names the connection as a holder of claims: its account and its identity.
func (c *memConn) holder() string { return fmt.Sprintf("%s.%p", c.account, c) }

// Close ends the connection and removes its subscriptions, the wildcard ones too, as the real hub does. The hub
// drops its claims, as on the server's disconnect event.
func (c *memConn) Close() {
	defer func() {
		for _, x := range c.r.claims.drop(c.holder()) {
			c.r.everyAccount(x)
		}
	}()
	c.r.mu.Lock()
	defer c.r.mu.Unlock()
	if c.closed {
		return
	}
	c.closed = true
	close(c.done)
	mine := func(s *sub) bool { return s.conn == c }
	c.r.wild = slices.DeleteFunc(c.r.wild, mine)
	for key, l := range c.r.subs {
		c.r.subs[key] = slices.DeleteFunc(slices.Clone(l), mine)
	}
	c.r.ends = slices.DeleteFunc(c.r.ends, func(e *memEnd) bool { return e.conn == c })
	c.r.conns = slices.DeleteFunc(c.r.conns, func(x *memConn) bool { return x == c })
}

// Bucket gives the bucket name of the connection's account, in the router's memory. A bucket of Memory lives as long
// as the router: a killed hub loses it (DEC-U73), and the values of a process with the hub off outlive a closed bus
// of that process (HUB1.5 V12). A bucket of File lives as long as the router's disk, which the fake machine keeps
// across a stopped hub (LOG1.4 L6).
func (c *memConn) Bucket(name string, st Storage) (Bucket, error) {
	if _, err := c.subs(""); err != nil {
		return nil, err
	}
	b := &c.r.buckets
	if st == File {
		b = &c.r.disk.buckets
	}
	return memView{b: b.get(c.account + " " + name), open: c.Flush}, nil
}

// Stream gives the stream name of the connection's account: file storage, so the fake machine keeps it across a
// stopped hub (LOG1.4 L6). The subjects are the real hub's concern: here every subject is taken.
func (c *memConn) Stream(name string, subjects []string, l StreamLimits) (Stream, error) {
	if _, err := c.subs(""); err != nil {
		return nil, err
	}
	return memStreamView{s: c.r.disk.streams.get(c.account+" "+name, l), open: c.Flush}, nil
}
