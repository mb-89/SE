package programs

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"

	sio "se/internal/io"
)

// Modules starts the hub's module programs (the hub's Procs port, HUB1.4 S17); it moved here from the hub, which
// is no door (DEC-U63). A module ends when its connection to the hub closes (S15). No job object of Windows ends it with
// the hub: the module host outlives a hub that crashed, and starts the next one.
type Modules struct {
	Door *os.File // the program gets a handle on it (Process.Door); nil: none
}

// WithDoor gives the starter whose programs get a handle on door; nil: none.
func WithDoor(door *os.File) sio.Procs { return Modules{Door: door} }

// doorEnv gives a module program the number of its handle on Modules.Door.
const doorEnv = "SE_MODULE_DOOR"

// Start runs program with this process's environment and the variables env. exited is called once, when the
// process ends, with its exit code and the last line it wrote to its error stream.
func (m Modules) Start(program string, args []string, env map[string]string, exited func(code int, text string)) (sio.Proc, error) {
	cmd := exec.Command(program, args...)
	cmd.Env = os.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	if m.Door != nil {
		cmd.Env = append(cmd.Env, fmt.Sprint(doorEnv, "=", pass(cmd, m.Door)))
	}
	tail := &tailBuffer{}
	cmd.Stderr = tail
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		code, err := exitOf(cmd.Wait())
		if err != nil {
			code = -1
		}
		text := tail.last()
		if s := cmd.ProcessState; text == "" && s != nil && code == -1 {
			text = s.String() // signal: killed
		}
		exited(code, text)
	}()
	return realProc{cmd.Process}, nil
}

// Door gives the handle that the hub gave this module program (Modules.Door), closed to its children; nil: none.
func (Process) Door() *os.File {
	n, err := strconv.Atoi(os.Getenv(doorEnv))
	_ = os.Unsetenv(doorEnv)
	if err != nil {
		return nil
	}
	return inherited(n)
}

// realProc is a started process.
type realProc struct{ p *os.Process }

func (r realProc) Kill() { _ = r.p.Kill() }

// tailBuffer keeps the last 4 KB that a process wrote to its error stream, and the first 4 KB from the headline of a crash on: the trace
// after it can be much longer.
type tailBuffer struct {
	mu    sync.Mutex
	b     []byte
	crash []byte
}

// kept is how much of each it keeps.
const kept = 4096

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if t.crash != nil {
		t.crash = append(t.crash, p[:min(len(p), max(0, kept-len(t.crash)))]...)
	} else if at := crashIn(t.b); at >= 0 {
		t.crash = bytes.Clone(t.b[at:min(len(t.b), at+kept)])
	}
	if len(t.b) > kept {
		t.b = t.b[len(t.b)-kept:]
	}
	return len(p), nil
}

// crashIn gives where the headline of a crash begins in b, -1 for nowhere.
func crashIn(b []byte) int {
	at := 0
	for l := range bytes.Lines(b) {
		if headline(l) {
			return at
		}
		at += len(l)
	}
	return -1
}

// last gives what the program said at its end.
func (t *tailBuffer) last() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.crash != nil {
		return lastWords(t.crash)
	}
	return lastWords(t.b)
}
