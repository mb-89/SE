//go:build !windows

package localdoor

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// queue is the queue of callers of a socket, seen by a program that takes none of them. It has a handle of its own.
type queue struct{ fd, end, ends int }

// queueOf gives the queue of the socket f.
func queueOf(f *os.File) (*queue, error) {
	c, err := f.SyscallConn()
	if err != nil {
		return nil, err
	}
	q := &queue{}
	var dup error
	if err := c.Control(func(fd uintptr) { q.fd, dup = unix.FcntlInt(fd, unix.F_DUPFD_CLOEXEC, 0) }); err != nil || dup != nil {
		return nil, errors.Join(err, dup)
	}
	p := make([]int, 2)
	if err := unix.Pipe(p); err != nil {
		_ = unix.Close(q.fd)
		return nil, err
	}
	unix.CloseOnExec(p[0])
	unix.CloseOnExec(p[1])
	q.end, q.ends = p[0], p[1]
	return q, nil
}

// waits says whether a caller waits in the queue: it blocks until one comes, at most d (below 0: with no end). over: stop was called.
func (q *queue) waits(d time.Duration) (some, over bool) {
	ps := []unix.PollFd{{Fd: int32(q.fd), Events: unix.POLLIN}, {Fd: int32(q.end), Events: unix.POLLIN}}
	ms := -1
	if d >= 0 {
		ms = int(d.Milliseconds())
	}
	for {
		_, err := unix.Poll(ps, ms)
		if err == unix.EINTR {
			continue
		}
		return ps[0].Revents&unix.POLLIN != 0, err != nil || ps[1].Revents != 0 || ps[0].Revents&(unix.POLLNVAL|unix.POLLERR) != 0
	}
}

// stop ends a wait, and every later one.
func (q *queue) stop() { _ = unix.Close(q.ends) }

// free gives the handles back; nobody waits any more.
func (q *queue) free() { _, _ = unix.Close(q.fd), unix.Close(q.end) }
