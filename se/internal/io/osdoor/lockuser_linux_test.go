package osdoor

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
)

// The users of one machine share the locks of its temp folder, and a lock file stays after its use. So a user takes a
// free lock whose file belongs to another user. As root the test acts as another user; else the file is read only.
func TestALockFileOfAnotherUserLocks(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir, err := os.MkdirTemp("/tmp", "se-lock-test-*") // each parent folder is open to every user
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "a.lock")
	unlock, held, err := Real{}.TryLock(p)
	if held || err != nil {
		t.Fatalf("the first user: held %v, %v", held, err)
	}
	unlock()
	if os.Getuid() != 0 {
		if err := os.Chmod(p, 0o444); err != nil {
			t.Fatal(err)
		}
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if os.Getuid() == 0 {
			runtime.LockOSThread() // the thread ends with this function: no other code runs as the other user
			if err = syscall.Setfsuid(65534); err != nil {
				return
			}
		}
		unlock, held, err = Real{}.TryLock(p)
	}()
	<-done
	if held || err != nil {
		t.Fatalf("the second user: held %v, %v", held, err)
	}
	if _, held, err := (Real{}).TryLock(p); !held || err != nil {
		t.Errorf("a third call while the second user holds it: held %v, %v; want held", held, err)
	}
	unlock()
}
