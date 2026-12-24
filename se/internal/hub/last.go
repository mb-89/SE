package hub

// A client outlasts its hub: when another daemon takes over (handover.go), or starts after a crash, a command that
// works goes on with that one. The hub that leaves first answers what it took, refuses what comes later with
// hub.leaves, and ends its clients' connections before it reads its values. So the client knows what to do again:
//   - an ask that the hub refused, or never got, goes to the next hub;
//   - an ask that nobody answers yet waits for its responder a moment (startsWait);
//   - an ask that was cut is not asked again: its responder may have done it;
//   - a read or a write of a value is done again: it gives the same;
//   - a swap over two hubs is a lost swap (ErrMoved), as the revisions are others: its caller reads again.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/nats-io/nats.go"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// The errors of a connection whose hub is gone.
var (
	// ErrClosed: the connection has ended, and nothing was sent.
	ErrClosed = errors.New("nats: connection closed")
	// errCut: the connection ended while an ask waited for its answer.
	errCut = errors.New("the hub ended while it waited for the answer")
	// errLeaves: the hub leaves its place and did not take the ask.
	errLeaves = errors.New("the hub leaves its place to another one")
)

// leavesReply is the reply of a hub that leaves.
func leavesReply() []byte {
	return refusedReply(refused(errid.HubLeaves, "the hub leaves its place to a new one", "the new hub answers in a moment",
		"run the command again"))
}

// leaves says whether raw is the reply of a hub that leaves.
func leaves(raw []byte) bool {
	if !bytes.Contains(raw, []byte(errid.HubLeaves.String())) {
		return false
	}
	var r msg.Reply
	return json.Unmarshal(raw, &r) == nil && r.Refused != nil && r.Refused.ID == errid.HubLeaves
}

// leaveWait is how long a hub that leaves works on the asks it took: a hook waits 2 s in all.
const leaveWait = time.Second

// leave makes b refuse each new ask from outside, and waits for the answers to those it took. The daemon's own parts
// ask b with no way over the hub and still get their answers.
func (b *Bus) leave(c sio.Clock) {
	b.mu.Lock()
	b.leaving = true
	b.mu.Unlock()
	for end := c.Now().Add(leaveWait); c.Now().Before(end); c.Sleep(poll) {
		b.mu.Lock()
		n := b.working
		b.mu.Unlock()
		if n == 0 {
			return
		}
	}
}

// begin counts an ask that a responder of b takes; false: b leaves and takes none from outside.
func (b *Bus) begin(outside bool) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.leaving && outside {
		return false
	}
	b.working++
	return true
}

func (b *Bus) end() { b.mu.Lock(); b.working--; b.mu.Unlock() }

// startsWait is how long an ask waits for a responder that starts: a hub is there before the parts of its module host
// are, and that host starts again after a fault.
const startsWait = 2 * time.Second

// lostRest is how long a client asks without a wait, after it waited for a hub or for a part of it in vain. A command can ask
// for each file that it reads: without the rest, each of them would wait. In the rest it takes a hub and a part that are there.
const lostRest = 10 * time.Second

// restAsk is how long an ask waits in the rest of its subject. It is sent all the same: the part can be back, and one that is only
// slow gets a notice that nobody sends again.
const restAsk = 20 * time.Millisecond

// lastTries is how often one operation goes to another hub.
const lastTries = 3

// lasting is a client's Conn that goes on with the next hub.
type lasting struct {
	m     Machine
	clock sio.Clock
	dial  func(until time.Time) (Conn, error) // joins the hub that runs, or starts one and waits for it, at most until then; zero: as long as a start may take

	mu     sync.Mutex // held while the connection changes
	conn   Conn
	url    string // where conn's hub listens
	epoch  int    // counts the hubs
	closed bool   // the client closed it
	subs   map[int]*lastSub
	next   int
	open   map[string]Bucket  // the buckets of conn that are open, by name
	values string             // the bucket of the values, which ends with its hub; "": not opened yet
	fill   func(Bucket) error // fills the bucket of the values with the defaults (seed)
	after  []func()           // what onReconnect gave

	resting sync.Mutex           // guards vain
	vain    map[string]time.Time // what was waited for in vain, and until when a client does not wait for it again
}

// The keys of vain, beside the subjects of the requests that were not answered in time.
const (
	noHubCame = "a hub"
	noPart    = "a part for " // and the subject
	hubStuck  = "the values of the hub"
)

// rests says whether a wait for what was in vain just now.
func (l *lasting) rests(what string) bool {
	l.resting.Lock()
	defer l.resting.Unlock()
	return l.clock.Now().Before(l.vain[what])
}

// inVain notes that a wait for what was in vain.
func (l *lasting) inVain(what string) {
	l.resting.Lock()
	defer l.resting.Unlock()
	if l.vain == nil {
		l.vain = map[string]time.Time{}
	}
	l.vain[what] = l.clock.Now().Add(lostRest)
}

// late says whether err is the end of a wait for an answer.
func late(err error) bool {
	return errors.Is(err, nats.ErrTimeout) || errors.Is(err, context.DeadlineExceeded)
}

// errSilent: the hub did not answer in time a moment ago, and was not asked again.
var errSilent = errors.New("the hub did not answer in time a moment ago")

// lastSub is a subscription, a responder or a watch: how it starts on a connection, and its stop there.
type lastSub struct {
	start func() (func(), error)
	stop  func()
}

// lastingOver gives the lasting connection that dial makes.
func lastingOver(m Machine, c sio.Clock, dial func(until time.Time) (Conn, error)) (*lasting, error) {
	l := &lasting{m: m, clock: c, dial: dial, subs: map[int]*lastSub{}}
	return l, l.join()
}

// join dials, again when the hub it found left in that moment (l.mu held, or l not yet given out). With no hub, l
// keeps its ended connection, which refuses each operation: the next one dials again.
func (l *lasting) join() (err error) {
	var until time.Time
	if l.rests(noHubCame) {
		until = l.clock.Now()
	}
	for range lastTries {
		was := l.at()
		var conn Conn
		if conn, err = l.dial(until); err == nil {
			l.conn = conn
			if c, ok := conn.(interface{ At() string }); ok { // it knows its hub: the standing file can be the next one's by now
				l.url = c.At()
			} else {
				l.url = l.at()
			}
			return nil
		}
		if was == "" || l.at() == was {
			break
		}
	}
	if until.IsZero() {
		l.inVain(noHubCame)
	}
	return err
}

// at gives where the hub of the standing file listens; "" for none.
func (l *lasting) at() string {
	st, err := l.m.Standing()
	if err != nil {
		return ""
	}
	return st.URL
}

// now gives the connection and its epoch.
func (l *lasting) now() (Conn, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.conn, l.epoch
}

// moved says whether the hub of the connection has left: its standing file is gone, or another one's.
func (l *lasting) moved() bool {
	return l.at() != l.url
}

// do runs op, and again on the next hub while again says that its error is of a hub that left.
func (l *lasting) do(op func(c Conn, epoch int) error, again func(error) bool) error {
	for try := 0; ; try++ {
		c, epoch := l.now()
		err := op(c, epoch)
		if err == nil || try == lastTries || !again(err) {
			return err
		}
		if l.follow(epoch) != nil {
			return err
		}
	}
}

// follow goes from the hub of epoch to the next one, unless another caller did. It goes over whole or not at all: when
// something does not start there, the next operation follows again.
func (l *lasting) follow(epoch int) error {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return ErrClosed
	}
	if l.epoch != epoch {
		l.mu.Unlock()
		return nil
	}
	for end := l.clock.Now().Add(2 * leaveWait); !l.moved() && l.conn.Flush() == nil && l.clock.Now().Before(end); {
		l.clock.Sleep(poll) // it still answers what it took
	}
	l.conn.Close()
	l.open = nil
	if err := l.renew(); err != nil {
		l.conn.Close()
		l.mu.Unlock()
		return err
	}
	l.epoch++
	after := slices.Clone(l.after)
	l.mu.Unlock()
	for _, fn := range after {
		fn()
	}
	return nil
}

// renew joins the next hub, fills the bucket of the values and starts there what runs (l.mu held).
func (l *lasting) renew() error {
	if err := l.join(); err != nil {
		return err
	}
	if l.values != "" && l.fill != nil {
		bk, err := l.raw(l.values, Memory)
		if err == nil {
			err = l.fill(bk)
		}
		if err != nil {
			return err
		}
	}
	for _, s := range l.subs {
		stop, err := s.start()
		if err != nil {
			return err
		}
		s.stop = stop
	}
	return nil
}

// raw gives the bucket of the connection (l.mu held).
func (l *lasting) raw(name string, st Storage) (Bucket, error) {
	if bk := l.open[name]; bk != nil {
		return bk, nil
	}
	bk, err := l.conn.Bucket(name, st)
	if err != nil {
		return nil, err
	}
	if l.open == nil {
		l.open = map[string]Bucket{}
	}
	if l.open[name] = bk; st == Memory {
		l.values = name
	}
	return bk, nil
}

// keep starts a subscription on the hub, and on each next one, until its stop.
func (l *lasting) keep(start func() (func(), error)) (func(), error) {
	s := &lastSub{start: start}
	id := 0
	err := l.do(func(Conn, int) (err error) {
		l.mu.Lock()
		defer l.mu.Unlock()
		if s.stop, err = start(); err == nil {
			l.next++
			id = l.next
			l.subs[id] = s
		}
		return err
	}, l.again)
	if err != nil {
		return nil, err
	}
	return func() {
		l.mu.Lock()
		delete(l.subs, id)
		stop := s.stop
		l.mu.Unlock()
		stop()
	}, nil
}

// again says that an operation which gives the same when it is done twice goes to the next hub.
func (l *lasting) again(err error) bool {
	if errors.Is(err, sio.ErrNoKey) || errors.Is(err, ErrMoved) {
		return false
	}
	return errors.Is(err, ErrClosed) || errors.Is(err, errCut) || l.moved()
}

func (l *lasting) Publish(subject string, data []byte) error {
	return l.do(func(c Conn, _ int) error { return c.Publish(subject, data) }, func(err error) bool { return errors.Is(err, ErrClosed) })
}

func (l *lasting) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	return l.keep(func() (func(), error) { return l.conn.Subscribe(subject, fn) })
}

func (l *lasting) Answer(Endpoint, func([]byte) []byte) (func(), error) { return nil, errNoServer }

func (l *lasting) Request(subject string, data []byte, timeout time.Duration) (raw []byte, err error) {
	if l.rests(subject) {
		timeout = min(timeout, restAsk)
	}
	err = l.do(func(c Conn, _ int) (err error) {
		most := min(timeout, startsWait)
		if l.rests(noPart + subject) {
			most = 0
		}
		for end := l.clock.Now().Add(most); ; l.clock.Sleep(10 * poll) {
			raw, err = c.Request(subject, data, timeout)
			if !errors.Is(err, ErrNoResponders) || l.moved() {
				break
			}
			if !l.clock.Now().Before(end) {
				if most > 0 {
					l.inVain(noPart + subject)
				}
				break
			}
		}
		if late(err) && !l.rests(subject) {
			l.inVain(subject)
		}
		if err == nil && leaves(raw) {
			return errLeaves
		}
		return err
	}, func(err error) bool { // never one that a responder may have
		return errors.Is(err, ErrClosed) || errors.Is(err, errLeaves) || errors.Is(err, ErrNoResponders) && l.moved()
	})
	if errors.Is(err, errLeaves) {
		return raw, nil // no next hub came: the refusal says it
	}
	return raw, err
}

func (l *lasting) Flush() error {
	return l.do(func(c Conn, _ int) error { return c.Flush() }, l.again)
}

func (l *lasting) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	l.conn.Close()
}

// onReconnect runs fn after each change to a next hub (claims.go).
func (l *lasting) onReconnect(fn func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.after = append(l.after, fn)
}

func (l *lasting) Bucket(name string, st Storage) (Bucket, error) {
	b := &lastBucket{l: l, name: name, st: st, read: map[string]int{}}
	return b, b.do(func(Bucket, int) error { return nil })
}

// lastBucket is a bucket that goes on with the next hub.
type lastBucket struct {
	l    *lasting
	name string
	st   Storage
	mu   sync.Mutex
	read map[string]int // key -> the epoch of the revision that a caller got last
}

func (b *lastBucket) do(op func(bk Bucket, epoch int) error) error {
	if b.l.rests(hubStuck) {
		return errSilent
	}
	err := b.l.do(func(Conn, int) error {
		b.l.mu.Lock()
		bk, err := b.l.raw(b.name, b.st)
		epoch := b.l.epoch
		b.l.mu.Unlock()
		if err != nil {
			return err
		}
		return op(bk, epoch)
	}, b.l.again)
	if late(err) {
		b.l.inVain(hubStuck)
	}
	return err
}

// saw notes that a caller got a revision of key from the hub of epoch.
func (b *lastBucket) saw(key string, epoch int) { b.mu.Lock(); b.read[key] = epoch; b.mu.Unlock() }

func (b *lastBucket) Get(key string) (data []byte, rev uint64, err error) {
	err = b.do(func(bk Bucket, epoch int) (err error) {
		b.saw(key, epoch)
		data, rev, err = bk.Get(key)
		return err
	})
	return data, rev, err
}

func (b *lastBucket) Put(key string, data []byte) (rev uint64, err error) {
	err = b.do(func(bk Bucket, epoch int) (err error) {
		b.saw(key, epoch)
		rev, err = bk.Put(key, data)
		return err
	})
	return rev, err
}

func (b *lastBucket) Swap(key string, data []byte, rev uint64) (now uint64, err error) {
	err = b.do(func(bk Bucket, epoch int) (err error) {
		b.mu.Lock()
		same := b.read[key] == epoch
		b.mu.Unlock()
		if !same { // rev is of another hub
			return ErrMoved
		}
		now, err = bk.Swap(key, data, rev)
		return err
	})
	return now, err
}

func (b *lastBucket) Delete(key string) error {
	return b.do(func(bk Bucket, _ int) error { return bk.Delete(key) })
}

func (b *lastBucket) Keys() ([]string, error) { return got(b, Bucket.Keys) }

func (b *lastBucket) Under(key string) (map[string][]byte, error) {
	return got(b, func(bk Bucket) (map[string][]byte, error) { return bk.Under(key) })
}

func (b *lastBucket) All() (map[string][]byte, error) { return got(b, Bucket.All) }

// got gives what read gives of the bucket b on the hub of now.
func got[T any](b *lastBucket, read func(Bucket) (T, error)) (out T, err error) {
	err = b.do(func(bk Bucket, _ int) (err error) { out, err = read(bk); return err })
	return out, err
}

func (b *lastBucket) Watch(key string, fn func([]byte)) (func(), error) {
	return b.l.keep(func() (func(), error) {
		bk, err := b.l.raw(b.name, b.st)
		if err != nil {
			return nil, err
		}
		return bk.Watch(key, fn)
	})
}

// Stream gives a stream that goes on with the next hub: the disk keeps its entries.
func (l *lasting) Stream(name string, subjects []string, limits StreamLimits) (Stream, error) {
	s := lastStream{l, func(c Conn) (Stream, error) { return c.Stream(name, subjects, limits) }}
	return s, s.do(func(Stream) error { return nil })
}

// lastStream is a stream of a lasting connection: each act opens it on the hub of now.
type lastStream struct {
	l    *lasting
	open func(Conn) (Stream, error)
}

// do runs op on the hub of now, and on the next one when nothing was sent: an entry is written once.
func (s lastStream) do(op func(Stream) error) error {
	return s.l.do(func(c Conn, _ int) error {
		st, err := s.open(c)
		if err != nil {
			return err
		}
		return op(st)
	}, func(err error) bool { return errors.Is(err, ErrClosed) })
}

func (s lastStream) Append(subject, data string) (seq uint64, err error) {
	err = s.do(func(st Stream) (err error) { seq, err = st.Append(subject, data); return err })
	return seq, err
}

func (s lastStream) Read(subject string, fn func(data string) error) error {
	return s.do(func(st Stream) error { return st.Read(subject, fn) })
}
