package real

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// Opens counts the opens of the files of a project by any program: SE's, git's and those of the commands. The kernel
// tells them (inotify).
type Opens struct {
	t   *testing.T
	fd  int
	dir map[int32]string // by the number of the watch
	top string
}

// NewOpens counts from now on, in each folder that is under top now, but not in .git and .se.
func NewOpens(t *testing.T, top string) *Opens {
	t.Helper()
	fd, err := syscall.InotifyInit1(syscall.IN_NONBLOCK | syscall.IN_CLOEXEC)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Close(fd) })
	o := &Opens{t: t, fd: fd, dir: map[int32]string{}, top: top}
	err = filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if n := d.Name(); n == ".git" || n == ".se" {
			return filepath.SkipDir
		}
		w, err := syscall.InotifyAddWatch(fd, p, syscall.IN_OPEN)
		rel, _ := filepath.Rel(top, p)
		o.dir[int32(w)] = filepath.ToSlash(rel)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// Take gives the opens since the last Take, by path.
func (o *Opens) Take() map[string]int {
	o.t.Helper()
	got, buf := map[string]int{}, make([]byte, 1<<20)
	for {
		n, err := syscall.Read(o.fd, buf)
		if err != nil || n <= 0 {
			return got
		}
		for b := buf[:n]; len(b) >= syscall.SizeofInotifyEvent; {
			e := (*syscall.InotifyEvent)(unsafe.Pointer(&b[0]))
			if e.Mask&syscall.IN_Q_OVERFLOW != 0 {
				o.t.Fatal("the kernel lost events")
			}
			name := strings.TrimRight(string(b[syscall.SizeofInotifyEvent:syscall.SizeofInotifyEvent+e.Len]), "\x00")
			if e.Mask&syscall.IN_ISDIR == 0 && name != "" {
				got[strings.TrimPrefix(o.dir[e.Wd]+"/"+name, "./")]++
			}
			b = b[syscall.SizeofInotifyEvent+e.Len:]
		}
	}
}

// Hold puts a pipe in the place of file: an open of it waits, as when a virus scanner holds the file, until free gives
// it these bytes.
func Hold(t *testing.T, file string) (free func(b []byte)) {
	t.Helper()
	_ = os.Remove(file)
	if err := syscall.Mkfifo(file, 0o600); err != nil {
		t.Fatal(err)
	}
	return func(b []byte) {
		t.Helper()
		if err := os.WriteFile(file, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
