package real

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
)

// A test that starts the built se ends its hub itself, in its clean-up. A run that is cut off has no clean-up: the hub goes
// on, and its folder stays. So each test process notes the folders of its programs, and the next one that builds a program
// removes what a process left that is gone. A hub ends when its program is gone, so no process has to be found and ended.
// Windows keeps the file of a running program: there such a hub ends only by itself, when nobody asked it for a while.

const notesDir = "se-real-tests"

var noted sync.Mutex

// note writes down that this process puts programs in the folder dir, until the end of the test.
func note(t testing.TB, dir string) {
	noted.Lock()
	defer noted.Unlock()
	temp := os.TempDir()
	sweep(temp, runs)
	p := filepath.Join(temp, notesDir, strconv.Itoa(os.Getpid()))
	b, _ := os.ReadFile(p)
	if os.MkdirAll(filepath.Dir(p), 0o700) != nil || os.WriteFile(p, append(b, dir+"\n"...), 0o600) != nil {
		return // a run without a note is as before
	}
	t.Cleanup(func() {
		noted.Lock()
		defer noted.Unlock()
		b, _ := os.ReadFile(p)
		if rest := strings.Replace(string(b), dir+"\n", "", 1); rest != "" {
			_ = os.WriteFile(p, []byte(rest), 0o600)
		} else {
			_ = os.Remove(p)
		}
	})
}

// sweep removes the test folders below temp that the notes of ended processes name. It touches nothing that is no folder
// of a test ("Test..." directly below temp).
func sweep(temp string, runs func(pid int) bool) {
	notes, _ := os.ReadDir(filepath.Join(temp, notesDir))
	for _, n := range notes {
		pid, err := strconv.Atoi(n.Name())
		if err != nil || runs(pid) {
			continue
		}
		p := filepath.Join(temp, notesDir, n.Name())
		b, _ := os.ReadFile(p)
		left := false
		for dir := range strings.Lines(string(b)) {
			in, err := filepath.Rel(temp, strings.TrimSpace(dir))
			root, _, _ := strings.Cut(filepath.ToSlash(in), "/")
			if err == nil && strings.HasPrefix(root, "Test") {
				left = os.RemoveAll(filepath.Join(temp, root)) != nil || left
			}
		}
		if !left {
			_ = os.Remove(p)
		}
	}
}

// runs says whether the process pid is there.
func runs(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	defer func() { _ = p.Release() }()
	return runtime.GOOS == "windows" || p.Signal(syscall.Signal(0)) == nil
}
