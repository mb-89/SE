package hub

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// RealProcs is the Procs port on the machine (S17): os/exec. On Windows each child joins the hub's job object,
// which ends it when the hub ends (S15, job_windows.go). One hub has one RealProcs.
type RealProcs struct {
	job jobObject
}

func (r *RealProcs) Start(program string, env map[string]string, exited func(code int, text string)) (Proc, error) {
	cmd := exec.Command(program)
	cmd.Env = os.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	tail := &tailBuffer{}
	cmd.Stderr = tail
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	r.job.contain(cmd.Process)
	go func() {
		err := cmd.Wait()
		code := 0
		var x *exec.ExitError
		if errors.As(err, &x) {
			code = x.ExitCode()
		} else if err != nil {
			code = -1
		}
		exited(code, tail.last())
	}()
	return realProc{cmd.Process}, nil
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

// last gives the last line that is not empty.
func (t *tailBuffer) last() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	lines := bytes.Split(bytes.TrimSpace(t.b), []byte("\n"))
	return strings.TrimSpace(string(lines[len(lines)-1]))
}
