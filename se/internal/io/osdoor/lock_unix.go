//go:build unix

package osdoor

import (
	"os"
	"syscall"
)

// Lock takes an exclusive flock on the path and waits for it.
func (Real) Lock(path string) (func(), error) {
	unlock, _, err := flock(path, 0o644, syscall.LOCK_EX)
	return unlock, err
}

// TryLock takes an exclusive flock on the path at once (LOCK_NB); held is true when another holder has it. The
// OS frees the lock when its holder ends, so a lock is never stale (HUB1.4 S2).
func (Real) TryLock(path string) (unlock func(), held bool, err error) {
	return flock(path, 0o644, syscall.LOCK_EX|syscall.LOCK_NB)
}

// flock opens the path (made with mode) and takes the flock how; held: the lock would block. A lock file that this user
// may not write is opened to read: another user of the machine made it, and a flock needs no more.
func flock(path string, mode os.FileMode, how int) (unlock func(), held bool, err error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, mode)
	if err != nil {
		var rerr error
		if f, rerr = os.Open(path); rerr != nil {
			return nil, false, err
		}
	}
	if err := syscall.Flock(int(f.Fd()), how); err != nil {
		f.Close()
		if err == syscall.EWOULDBLOCK {
			return nil, true, nil
		}
		return nil, false, err
	}
	return func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, false, nil
}
