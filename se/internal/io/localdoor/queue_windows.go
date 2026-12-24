package localdoor

import (
	"os"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// queue is the queue of callers of a socket, seen by a program that takes none of them. It looks at the socket itself, which its
// holder keeps open.
type queue struct {
	socket uintptr
	over   atomic.Bool
}

// queueOf gives the queue of the socket f.
func queueOf(f *os.File) (*queue, error) {
	c, err := f.SyscallConn()
	if err != nil {
		return nil, err
	}
	q := &queue{}
	err = c.Control(func(h uintptr) { q.socket = h })
	return q, err
}

// pollFD is WSAPOLLFD.
type pollFD struct {
	socket          uintptr
	events, revents int16
}

// The events of WSAPoll.
const (
	pollIn  = 0x0100 | 0x0200
	pollBad = 0x0001 | 0x0002 | 0x0004
)

// waits says whether a caller waits in the queue: it blocks until one comes, at most d (below 0: with no end). over: stop was called.
func (q *queue) waits(d time.Duration) (some, over bool) {
	wsaPoll := windows.NewLazySystemDLL("ws2_32.dll").NewProc("WSAPoll")
	step := d
	if d < 0 {
		step = time.Minute // nothing wakes the call for a stop
	}
	for {
		p := pollFD{socket: q.socket, events: pollIn}
		n, _, _ := wsaPoll.Call(uintptr(unsafe.Pointer(&p)), 1, uintptr(step.Milliseconds()))
		switch {
		case q.over.Load() || int32(n) < 0 || p.revents&pollBad != 0:
			return false, true
		case int32(n) > 0:
			return true, false
		case d >= 0:
			return false, false
		}
	}
}

// stop ends every later wait.
func (q *queue) stop() { q.over.Store(true) }

// free has nothing to give back.
func (q *queue) free() {}
