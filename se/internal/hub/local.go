package hub

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"

	sio "se/internal/io"
	"se/internal/io/files"
)

// Local is a machine inside this process, for the tests: each daemon that Spawn starts is the real Serve in a
// goroutine, with a real NATS server that opens no port. The runtime folder is in memory; the store folder of the
// server is on the disk, and it outlives a killed hub, as on a real machine. The waits run on the clock of the doors.
type Local struct {
	Real // the runtime folder and the doors; a test sets the doors that its hubs need before it starts one

	// Record is the path of the install record of the daemons, Idle their idle time and Parts what they run.
	Record string
	Idle   time.Duration
	Parts  []Part
	// Silent makes a spawned daemon take its lock and then do nothing (a daemon that fails to start).
	Silent bool
	// Other runs on each read of the standing file by a caller: a test uses it to act as a second caller.
	Other func(m *Local)
	// supervises gets the supervisor of each daemon before it starts its modules.
	supervises func(s *Supervisor)

	mu      sync.Mutex
	disks   map[string]*files.Fake
	locks   map[string]bool // the OS locks of the machine
	hubs    []*localHub
	refused []error // the daemons that stopped at the hub lock
}

// localDir is the runtime folder of a Local.
const localDir = "/run"

// localHub is one daemon of a Local. A killed one can write no file any more.
type localHub struct {
	url     string
	done    chan struct{}
	ended   chan struct{}
	waits   chan struct{} // closed when the daemon stands and waits for its next tick
	once    sync.Once
	killing sync.Once
	stands  atomic.Bool
	dead    atomic.Bool
	unlock  func() // of a silent daemon

	up         atomic.Pointer[localUp]
	supervises func(s *Supervisor)
}

// localUp is what a daemon has once its server runs: its modules join it before it stands.
type localUp struct {
	srv *server.Server
	acc *auth
}

// NewLocal gives a machine in this process with no hub, on clock c, whose hubs keep their records in the folder store.
// Close ends it.
func NewLocal(c sio.Clock, store string) *Local {
	m := &Local{disks: map[string]*files.Fake{}, locks: map[string]bool{}, Idle: 1000 * time.Hour}
	m.Dir = localDir
	m.Doors = Doors{Files: m.files, Clock: c, Lock: m.tryLock, Store: store}
	m.Doors.files(localDir) // with its owners
	return m
}

// files is the files door of the machine: each folder is one in memory.
func (m *Local) files(dir string, owners map[string]string) sio.Files { return m.Disk(dir, owners) }

// Disk gives the folder dir of the machine, for a test that puts a file there.
func (m *Local) Disk(dir string, owners map[string]string) *files.Fake {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.disks[dir] == nil {
		m.disks[dir] = files.NewFake(files.Rules{Owners: owners})
	}
	return m.disks[dir]
}

// tryLock is the machine's TryLock: a lock is held until its unlock.
func (m *Local) tryLock(path string) (func(), bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.locks[path] {
		return nil, true, nil
	}
	m.locks[path] = true
	return func() { m.mu.Lock(); delete(m.locks, path); m.mu.Unlock() }, false, nil
}

func (m *Local) Standing() (Standing, error) {
	if m.Other != nil {
		m.Other(m)
	}
	return m.Real.Standing()
}

// Spawn starts a daemon and comes back when it stands or has ended. One that finds the lock held stops, as a detached
// one does: its caller does not hear of it (Refused).
func (m *Local) Spawn() error {
	m.mu.Lock()
	h := &localHub{url: fmt.Sprintf("nats://hub-%d", len(m.hubs)+1), done: make(chan struct{}),
		ended: make(chan struct{}), waits: make(chan struct{}), supervises: func(*Supervisor) {}}
	if m.supervises != nil {
		h.supervises = m.supervises
	}
	m.hubs = append(m.hubs, h)
	m.mu.Unlock()
	if m.Silent {
		unlock, err := lockHub(m.tryLock, localDir)
		if err != nil {
			m.refuse(err)
		}
		h.unlock = unlock
		close(h.ended)
		return nil
	}
	d := m.Doors
	d.inside = h
	d.Process = localProcess{pid: 1000 + m.Spawns()}
	d.Clock = localClock{d.Clock, h}
	d.Files = func(dir string, owners map[string]string) sio.Files { return localFiles{m.Doors.Files(dir, owners), h} }
	go func() {
		if err := Serve(localDir, m.Idle, h.done, d, m.Record, m.Parts...); err != nil {
			m.refuse(err)
		}
		close(h.ended)
	}()
	select {
	case <-h.waits:
	case <-h.ended:
	}
	return nil
}

func (m *Local) refuse(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refused = append(m.refused, err)
}

// Refused gives the errors that the daemons ended with, such as that of the hub lock.
func (m *Local) Refused() []error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]error(nil), m.refused...)
}

// Spawns counts the daemons that were started.
func (m *Local) Spawns() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.hubs)
}

// HoldClaim makes another caller hold the start claim, taken at the time at.
func (m *Local) HoldClaim(at time.Time) {
	_ = m.Disk(localDir, nil).Seed(claimFile, []byte(claimLine(at, "")+"\n"))
}

// running gives the daemon whose server runs, and its server, or nil.
func (m *Local) running() (*localHub, *localUp) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, h := range m.hubs {
		select {
		case <-h.ended:
		default:
			if up := h.up.Load(); up != nil && !h.dead.Load() {
				return h, up
			}
		}
	}
	return nil, nil
}

// Kill ends the hub that runs, as SIGKILL does: its connections end, its lock goes and the standing file stays behind.
func (m *Local) Kill() {
	m.mu.Lock()
	hubs := append([]*localHub(nil), m.hubs...)
	m.mu.Unlock()
	for _, h := range hubs {
		h.killing.Do(func() {
			h.dead.Store(true)
			if up := h.up.Load(); up != nil {
				up.srv.Shutdown()
			}
			if h.unlock != nil {
				h.unlock()
			}
			close(h.done)
		})
		<-h.ended
	}
}

// Close ends the machine.
func (m *Local) Close() { m.Kill() }

// Dial connects to the hub at url with token, through no port.
func (m *Local) Dial(url, token string) (Conn, error) {
	o, err := m.inProcess(url)
	if err != nil {
		return nil, err
	}
	return dial(url, token, o...)
}

// inProcess gives the options of a client of the hub at url, or an error when no such hub runs.
func (m *Local) inProcess(url string) ([]nats.Option, error) {
	if h, up := m.running(); h != nil && h.url == url {
		return []nats.Option{nats.InProcessServer(localServer{up.srv}), nats.Timeout(startWait)}, nil // a loaded machine answers late
	}
	return nil, fmt.Errorf("no hub answers at %s", url)
}

// localServer gives connections to a server in this process that take what the client writes at once, as those of the
// system do. The server's own ones hold each side until the other reads, so a server that refuses a token and a client
// that still writes would wait for each other.
type localServer struct{ *server.Server }

func (s localServer) InProcessConn() (net.Conn, error) {
	c, err := s.Server.InProcessConn()
	if err != nil {
		return nil, err
	}
	l := &localConn{Conn: c, more: make(chan struct{}, 1)}
	go l.send()
	return l, nil
}

// localConn is the client's side of a connection of a localServer.
type localConn struct {
	net.Conn
	mu   sync.Mutex
	out  []byte
	err  error         // the end of the connection
	more chan struct{} // holds a word when there is something to send, or the end
}

func (c *localConn) Write(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return 0, c.err
	}
	c.out = append(c.out, b...)
	c.tell()
	return len(b), nil
}

func (c *localConn) tell() {
	select {
	case c.more <- struct{}{}:
	default:
	}
}

// send writes to the server until the connection ends.
func (c *localConn) send() {
	for range c.more {
		c.mu.Lock()
		out, err := c.out, c.err
		c.out = nil
		c.mu.Unlock()
		if len(out) > 0 {
			if _, werr := c.Conn.Write(out); werr != nil {
				c.end(werr)
				return
			}
		}
		if err != nil {
			_ = c.Conn.Close()
			return
		}
	}
}

func (c *localConn) end(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err == nil {
		c.err = err
	}
	c.tell()
}

// Close sends what was written, then ends the connection.
func (c *localConn) Close() error {
	c.end(net.ErrClosed)
	return nil
}

// into gives a connection of the hub that runs into account, as the daemon has them.
func (m *Local) into(account string) (Conn, error) {
	_, up := m.running()
	if up == nil {
		return nil, errors.New("no hub runs")
	}
	return into(up.srv, up.acc, account)
}

// localProcess is the process of a daemon in this process.
type localProcess struct {
	sio.Process
	pid int
}

func (p localProcess) Pid() int { return p.pid }

// localClock tells when the daemon waits for its next tick.
type localClock struct {
	sio.Clock
	h *localHub
}

func (c localClock) After(d time.Duration) <-chan time.Time {
	at := c.Clock.After(d)
	if c.h.stands.Load() {
		c.h.once.Do(func() { close(c.h.waits) })
	}
	return at
}

// localFiles are the files as one daemon has them.
type localFiles struct {
	sio.Files
	h *localHub
}

// errDead is the error of a door of a killed daemon.
var errDead = errors.New("the process was killed")

func (f localFiles) Write(p string, data []byte, by string) error {
	if f.h.dead.Load() {
		return errDead
	}
	err := f.Files.Write(p, data, by)
	if p == standingFile && err == nil {
		f.h.stands.Store(true)
	}
	return err
}

func (f localFiles) Remove(p, by string) error {
	if f.h.dead.Load() {
		return errDead
	}
	return f.Files.Remove(p, by)
}
