package programs

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"

	sio "se/internal/io/port"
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
		exited(code, tail.last())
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

// tailBuffer keeps the last 8 to 16 KB that a process wrote to its error stream.
type tailBuffer struct {
	mu sync.Mutex
	b  []byte
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.b = append(t.b, p...); len(t.b) > 1<<14 {
		t.b = slices.Clone(t.b[len(t.b)-1<<13:])
	}
	return len(p), nil
}

func (t *tailBuffer) lines() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.Split(strings.TrimSpace(string(t.b)), "\n")
}

// String gives the last five lines.
func (t *tailBuffer) String() string {
	ls := t.lines()
	return strings.TrimSpace(strings.Join(ls[max(len(ls)-5, 0):], "\n"))
}

// last gives what the program said at its end: the line of a panic or a fatal error, else the last line that is not
// empty.
func (t *tailBuffer) last() string {
	ls := t.lines()
	for _, l := range ls {
		if strings.HasPrefix(l, "panic: ") || strings.HasPrefix(l, "fatal error: ") {
			return strings.TrimSpace(l)
		}
	}
	return strings.TrimSpace(ls[len(ls)-1])
}
