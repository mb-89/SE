package localdoor

import (
	"cmp"
	"maps"
	"os"
	"strconv"
	"sync"
	"time"

	"se/internal/io/clock"
	sio "se/internal/io/port"
)

// Held is the socket of the door in the program of the hub, while the door runs in a program that the hub starts
// (MOD1.12). It outlives that program, and the hub gives it to the next hub: a hook that comes while no door runs waits
// in the queue of the socket. The hub itself judges no hook: one that nobody takes in its time only hears so.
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
	was    int  // the port that another program held, so that the door moved; 0: none
	starts int
	watch  func()           // ends the look at the queue of the socket; nil: nobody looks
	serves *served          // the program that runs the door
	now    func() time.Time // the time; nil: that of the system
	after  time.Duration    // in place of round; 0: that
}

// wasEnv tells the program that runs the door which port the door had before it moved.
const wasEnv = "SE_DOOR_WAS"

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

// Start starts a program of the hub (hub.Procs). The one that runs the door gets the socket.
func (h *Held) Start(program string, args []string, env map[string]string, exited func(code int, text string)) (sio.Proc, error) {
	if !h.Runs(env) {
		return h.Modules(nil).Start(program, args, env, exited)
	}
	f, n := h.open()
	if h.was != 0 { // the door tells the person
		env = maps.Clone(env)
		env[wasEnv] = strconv.Itoa(h.was)
	}
	s := &served{from: h.time()}
	p, err := h.Modules(f).Start(program, args, env, func(code int, text string) {
		h.mu.Lock()
		if s.hung {
			text = "it took no call for a second, so SE ended it"
		}
		if h.serves == s {
			h.serves = nil
		}
		h.mu.Unlock()
		exited(code, text)
	})
	if err != nil {
		return p, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if s.proc = p; h.starts == n {
		h.serves = s
	}
	return p, nil
}

// wait does what a caller needs that waited for rounds in a row. A program that served and takes nobody has hung: it ends, and the hub
// starts it again. A caller that nobody takes in its time gets a word: the port stays open as long as the hub lives.
func (h *Held) wait(rounds int) (answered bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.serves
	if rounds >= hungAt && s != nil && s.proc != nil && !s.hung && (s.took || h.time().Sub(s.from) >= settled) {
		s.hung = true
		s.proc.Kill()
	}
	return rounds >= wordAt && h.socket.File != nil && sayNobody(h.socket.File, false) == nil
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
		h.watch, _ = watchQueue(h.socket.File, cmp.Or(h.after, round), h.wait, h.took) // where the system does not say it, a hang shows by the calls that pass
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
		if ln, cfg, err := x.socket(); err == nil {
			_ = ln.Close() // its handle stays, as socket.File
			h.again, h.was = true, cmp.Or(cfg.Was, h.was)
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
	h.starts++ // the program that runs serves the socket of the next hub
	return f
}
