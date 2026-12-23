package localdoor

import (
	"cmp"
	"os"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
)

// Held is the socket of the door in the program of the hub, while the door runs in a program that the hub starts
// (MOD1.12). It outlives that program, and the hub gives it to the next hub: a hook that comes while no door runs waits
// in the queue of the socket. The hub itself takes no hook from it.
type Held struct {
	Env   map[string]string
	Write func(path string, b []byte) error // writes a file only the user can read
	// Modules gives the starter of the programs of the hub (programs.WithDoor); each gets a handle on door, nil: none.
	Modules func(door *os.File) sio.Procs
	// Runs says of the variables of a program that the hub starts whether it runs the door.
	Runs func(env map[string]string) bool

	mu     sync.Mutex
	socket Socket
	again  bool // the door had a socket before: it keeps its port and token
	starts int
	watch  func()           // ends the look at the queue of the socket; nil: nobody looks
	serves *served          // the program that runs the door
	now    func() time.Time // the time; nil: that of the system
	after  time.Duration    // in place of hungAfter; 0: that
}

// time gives the time now.
func (h *Held) time() time.Time {
	if h.now != nil {
		return h.now()
	}
	return clock.Real{}.Now()
}

// served is a program that runs the door.
type served struct {
	proc sio.Proc
	from time.Time // its start
	took bool      // it took a caller, so its start is over
	hung bool      // it did not take a caller, and was ended
}

// Hold gives h with the socket of the last hub, nil: none.
func Hold(h *Held, file *os.File) *Held {
	h.socket.File, h.again = file, file != nil
	return h
}

// awayFor is how long the socket stays open with no program that runs the door. Who posts to it then waits in vain, and
// a closed port tells the harness at once that nobody checks the call (DEC-3b).
const awayFor = time.Second

// Start starts a program of the hub (hub.Procs). The one that runs the door gets the socket.
func (h *Held) Start(program string, args []string, env map[string]string, exited func(code int, text string)) (sio.Proc, error) {
	if !h.Runs(env) {
		return h.Modules(nil).Start(program, args, env, exited)
	}
	f, n := h.open()
	free := func() {
		<-clock.Real{}.After(awayFor)
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.starts == n {
			h.unlook()
			h.socket.Free()
		}
	}
	s := &served{from: h.time()}
	p, err := h.Modules(f).Start(program, args, env, func(code int, text string) {
		go free()
		h.mu.Lock()
		if s.hung {
			text = "it took no call for a second, so SE ended it"
		}
		h.mu.Unlock()
		exited(code, text)
	})
	if err != nil { // no process ends, so nothing else would free it
		go free()
		return p, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if s.proc = p; h.starts == n {
		h.serves = s
	}
	return p, nil
}

// stuck ends the program that runs the door, which takes no caller: the hub starts it again, and the callers wait in the socket.
func (h *Held) stuck() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.serves; s != nil && s.proc != nil && !s.hung && (s.took || h.time().Sub(s.from) >= settled) {
		s.hung = true
		s.proc.Kill()
	}
}

// took notes that the program that runs the door takes callers.
func (h *Held) took() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.serves; s != nil && s.proc != nil {
		s.took = true
	}
}

// look watches the queue of the socket, from the first program that serves it on (h.mu held).
func (h *Held) look() {
	if h.watch == nil && h.socket.File != nil {
		h.watch, _ = watchQueue(h.socket.File, cmp.Or(h.after, hungAfter), h.stuck, h.took) // where the system does not say it, a hang shows by the calls that pass
	}
}

// unlook ends it (h.mu held).
func (h *Held) unlook() {
	if h.watch != nil {
		h.watch()
		h.watch = nil
	}
}

// open gives the socket, which it opens when none is open, and the number of the start. nil: it does not open, and the
// door finds out why.
func (h *Held) open() (*os.File, int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.starts++
	if h.starts == 1 || h.socket.File == nil { // at the first start hook.json may name another port than the last hub had
		x := onMachine(h.Env, &h.socket, h.Write)
		x.Again = h.again
		if ln, _, err := x.socket(); err == nil {
			_ = ln.Close() // its handle stays, as socket.File
			h.again = true
		}
	}
	h.look()
	return h.socket.File, h.starts
}

// Take gives the socket away, to the next hub; nil: none is open.
func (h *Held) Take() *os.File {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.unlook()
	f := h.socket.File
	h.socket.File = nil
	h.starts++ // no program that ended frees it any more
	return f
}
