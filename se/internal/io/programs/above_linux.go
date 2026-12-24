package programs

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	sio "se/internal/io/port"
)

// maxAbove bounds the way up: a table of programs that changes meanwhile could lead in a circle.
const maxAbove = 64

// Above: see sio.Programs. The files of /proc tell it. A program of another user keeps its variables to itself.
func (Real) Above() []sio.Running {
	var out []sio.Running
	for pid := os.Getppid(); pid > 1 && len(out) < maxAbove; {
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)) // 12 (name) S 11 ...: the name can hold anything
		text := string(b)
		open, end := strings.Index(text, "("), strings.LastIndex(text, ")")
		if err != nil || open < 0 || end < open {
			break
		}
		p := sio.Running{PID: pid, Name: text[open+1 : end]}
		if b, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid)); err == nil {
			p.Env = map[string]string{}
			for _, kv := range strings.Split(string(b), "\x00") {
				if k, v, ok := strings.Cut(kv, "="); ok {
					p.Env[k] = v
				}
			}
		}
		out = append(out, p)
		fs := strings.Fields(text[end+1:])
		if len(fs) < 2 {
			break
		}
		if pid, err = strconv.Atoi(fs[1]); err != nil {
			break
		}
	}
	return out
}
