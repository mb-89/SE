package programs

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	sio "se/internal/io"
)

// endTree ends the program p and each one below it. Each stops first, so that none starts another meanwhile.
func endTree(p *os.Process) {
	tree := map[int]bool{p.Pid: true}
	_ = syscall.Kill(p.Pid, syscall.SIGSTOP)
	for more := true; more; {
		more = false
		all, _ := filepath.Glob("/proc/[0-9]*")
		for _, dir := range all {
			pid, _ := strconv.Atoi(filepath.Base(dir))
			if _, above, ok := stat(pid); ok && tree[above] && !tree[pid] {
				tree[pid], more = true, true
				_ = syscall.Kill(pid, syscall.SIGSTOP)
			}
		}
	}
	for pid := range tree {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}

// stat gives the name of the program pid, and the one above it.
func stat(pid int) (name string, above int, ok bool) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)) // 12 (name) S 11 ...: the name can hold anything
	text := string(b)
	open, end := strings.Index(text, "("), strings.LastIndex(text, ")")
	if err != nil || open < 0 || end < open {
		return "", 0, false
	}
	if fs := strings.Fields(text[end+1:]); len(fs) > 1 {
		above, _ = strconv.Atoi(fs[1])
	}
	return text[open+1 : end], above, true
}

// maxAbove bounds the way up: a table of programs that changes meanwhile could lead in a circle.
const maxAbove = 64

// Above: see sio.Programs. The files of /proc tell it. A program of another user keeps its variables to itself.
func (Real) Above() []sio.Running {
	var out []sio.Running
	for pid := os.Getppid(); pid > 1 && len(out) < maxAbove; {
		name, above, ok := stat(pid)
		if !ok {
			break
		}
		p := sio.Running{PID: pid, Name: name}
		if b, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid)); err == nil {
			p.Env = map[string]string{}
			for _, kv := range strings.Split(string(b), "\x00") {
				if k, v, ok := strings.Cut(kv, "="); ok {
					p.Env[k] = v
				}
			}
		}
		out = append(out, p)
		pid = above
	}
	return out
}
