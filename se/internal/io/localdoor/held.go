package localdoor

import (
	"os"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
)

// Starter starts a program of the hub (hub.Procs).
type Starter interface {
	Start(program string, args []string, env map[string]string, exited func(code int, text string)) (sio.Proc, error)
}

// Held is the socket of the door in the program of the hub, while the door runs in a program that the hub starts
// (MOD1.12). It outlives that program, and the hub gives it to the next hub: a hook that comes while no door runs waits
// in the queue of the socket. The hub itself takes no hook from it.
type Held struct {
	Env   map[string]string
	Write func(path string, b []byte) error // writes a file only the user can read
	// Modules gives the starter of the programs of the hub (programs.Modules); each gets a handle on door, nil: none.
	Modules func(door *os.File) Starter
	// Runs says of the variables of a program that the hub starts whether it runs the door.
	Runs func(env map[string]string) bool

	mu     sync.Mutex
	socket Socket
	again  bool // the door had a socket before: it keeps its port and token
	starts int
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
	return h.Modules(f).Start(program, args, env, func(code int, text string) {
		go func() {
			<-clock.Real{}.After(awayFor)
			h.mu.Lock()
			defer h.mu.Unlock()
			if h.starts == n {
				h.socket.Free()
			}
		}()
		exited(code, text)
	})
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
	return h.socket.File, h.starts
}

// Take gives the socket away, to the next hub; nil: none is open.
func (h *Held) Take() *os.File {
	h.mu.Lock()
	defer h.mu.Unlock()
	f := h.socket.File
	h.socket.File = nil
	h.starts++ // no program that ended frees it any more
	return f
}
