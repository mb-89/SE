package hub

import (
	"errors"
	"sync"
	"time"

	"github.com/nats-io/nats.go"

	"se/internal/io/clock"
	"se/internal/module"
)

// FakeProgram is a module program in memory: its main, which gets its process and gives the exit code.
type FakeProgram func(p *FakeProc) int

// FakeProcs is the Procs port in memory (S17): a program runs its main in a goroutine, with locks
// in memory and the machine's hub. A test crashes or kills a process at a point it chooses.
type FakeProcs struct {
	mu       sync.Mutex
	machine  *Local
	programs map[string]FakeProgram
	procs    []*FakeProc
}

// NewFakeProcs gives the processes of the machine m, with no programs.
func NewFakeProcs(m *Local) *FakeProcs {
	return &FakeProcs{machine: m, programs: map[string]FakeProgram{}}
}

// Program installs the program path.
func (f *FakeProcs) Program(path string, main FakeProgram) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.programs[path] = main
}

// Hold holds the lock at path, as another copy would; Free frees it.
func (f *FakeProcs) Hold(path string) { _, _, _ = f.machine.tryLock(path) }

// Free frees the lock at path.
func (f *FakeProcs) Free(path string) { f.machine.free(path) }

func (f *FakeProcs) Start(program string, args []string, env map[string]string, exited func(code int, text string)) (Proc, error) {
	f.mu.Lock()
	main, ok := f.programs[program]
	if !ok {
		f.mu.Unlock()
		return nil, errors.New("no program " + program)
	}
	p := &FakeProc{Program: program, Args: args, Env: env, Pid: 2000 + len(f.procs), procs: f, exited: exited,
		dead: make(chan struct{})}
	f.procs = append(f.procs, p)
	f.mu.Unlock()
	go func() { p.end(main(p), "") }()
	return p, nil
}

// Started counts the processes of program that were started; "" counts all.
func (f *FakeProcs) Started(program string) int {
	return f.count(program, func(*FakeProc) bool { return true })
}

// Live counts the processes of program that run; "" counts all.
func (f *FakeProcs) Live(program string) int {
	return f.count(program, func(p *FakeProc) bool { return !p.ended })
}

// count counts the processes of program ("" for all) that also fit.
func (f *FakeProcs) count(program string, fit func(*FakeProc) bool) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, p := range f.procs {
		if (program == "" || p.Program == program) && fit(p) {
			n++
		}
	}
	return n
}

// Last gives the last process of program that was started, or nil.
func (f *FakeProcs) Last(program string) *FakeProc {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.procs) - 1; i >= 0; i-- {
		if f.procs[i].Program == program {
			return f.procs[i]
		}
	}
	return nil
}

// FakeProc is one process in memory.
type FakeProc struct {
	Program string
	Args    []string
	Env     map[string]string
	Pid     int
	procs   *FakeProcs
	exited  func(int, string)
	once    sync.Once
	dead    chan struct{}
	ended   bool // guarded by procs.mu
	code    int
	conns   []module.Endpoints
	left    []func() // each waits until the hub knows that a connection is gone
	locks   []string
}

// Sys gives the process's machine as the module SDK sees it: its variables, the locks, the hub.
func (p *FakeProc) Sys() module.Sys {
	return module.Sys{Env: p.Env, Pid: p.Pid,
		TryLock: func(path string) (func(), bool, error) {
			_, held, err := p.procs.machine.tryLock(path)
			if !held {
				p.procs.mu.Lock()
				p.locks = append(p.locks, path)
				p.procs.mu.Unlock()
			}
			return func() {}, held, err // the lock goes with the process (end)
		},
		Dial: func(url, token, service, version string) (module.Endpoints, error) {
			o, err := p.procs.machine.inProcess(url)
			if err != nil {
				return nil, err
			}
			nc := make(chan *nats.Conn, 1)
			e, err := module.Dial(url, token, service, version, append(o, nats.ConnectHandler(func(c *nats.Conn) { nc <- c }))...)
			if err != nil {
				return nil, err
			}
			gone := p.procs.machine.gone(<-nc)
			p.procs.mu.Lock()
			p.conns = append(p.conns, e)
			p.left = append(p.left, gone)
			ended := p.ended
			p.procs.mu.Unlock()
			if ended {
				e.Close()
			}
			return e, nil
		}}
}

// Dead is closed when the process has ended.
func (p *FakeProc) Dead() <-chan struct{} { return p.dead }

// Code gives the exit code of an ended process.
func (p *FakeProc) Code() int {
	p.procs.mu.Lock()
	defer p.procs.mu.Unlock()
	return p.code
}

// Crash ends the process now with code and the error text text, as a crash does.
func (p *FakeProc) Crash(code int, text string) { p.end(code, text) }

// Kill ends the process as SIGKILL does.
func (p *FakeProc) Kill() { p.end(-1, "killed") }

// end ends the process once: its connections close, its locks go, the supervisor hears of its exit, and Dead
// closes.
func (p *FakeProc) end(code int, text string) {
	p.once.Do(func() {
		f := p.procs
		f.mu.Lock()
		p.ended, p.code = true, code
		conns, left, locks := p.conns, p.left, p.locks
		f.mu.Unlock()
		for _, l := range locks {
			f.machine.free(l)
		}
		for _, c := range conns {
			c.Close()
		}
		for _, wait := range left { // else the hub gives the next ask to the process that ended
			wait()
		}
		p.exited(code, text)
		close(p.dead) // after the supervisor heard of the exit, so a test that waits for it sees its effect
	})
}

// gone gives the function that waits until the server of the hub that runs has no connection nc any more.
func (m *Local) gone(nc *nats.Conn) func() {
	_, up := m.running()
	id, err := nc.GetClientID()
	if up == nil || err != nil {
		return func() {}
	}
	return func() {
		c := clock.Real{}
		for end := c.Now().Add(startWait); up.srv.GetClient(id) != nil && c.Now().Before(end); { // a hang guard only
			c.Sleep(time.Millisecond)
		}
	}
}
