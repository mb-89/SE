package programs

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"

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

// Outlives lets this program go on when the one that started it is gone. Its error stream is a pipe to that one, and on Unix Go ends a program at its
// first word into a pipe that nobody reads. The signal is taken and not ignored, for the programs that this one starts would ignore it too.
func (Process) Outlives() {
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
}

// realProc is a started process.
type realProc struct{ p *os.Process }

func (r realProc) Kill() { _ = r.p.Kill() }

// tailBuffer keeps the last 4 KB a process wrote to its error stream.
type tailBuffer struct {
	mu sync.Mutex
	b  []byte
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if len(t.b) > 4096 {
		t.b = t.b[len(t.b)-4096:]
	}
	return len(p), nil
}

// last gives what the program said at its end: the line of a panic or a fatal error, else the last line that is not
// empty.
func (t *tailBuffer) last() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	lines := bytes.Split(bytes.TrimSpace(t.b), []byte("\n"))
	for _, l := range lines {
		if bytes.HasPrefix(l, []byte("panic: ")) || bytes.HasPrefix(l, []byte("fatal error: ")) {
			return strings.TrimSpace(string(l))
		}
	}
	return strings.TrimSpace(string(lines[len(lines)-1]))
}
