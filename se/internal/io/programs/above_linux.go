package programs

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// maxAbove bounds the way up: a table of programs that changes meanwhile could lead in a circle.
const maxAbove = 64

// Above: see sio.Programs. The files of /proc tell it. A program of another user keeps its variables to itself, and is left out.
func (Real) Above() []map[string]string {
	var out []map[string]string
	for pid, n := os.Getppid(), 0; pid > 1 && n < maxAbove; n++ {
		if b, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid)); err == nil {
			env := map[string]string{}
			for _, kv := range strings.Split(string(b), "\x00") {
				if k, v, ok := strings.Cut(kv, "="); ok {
					env[k] = v
				}
			}
			out = append(out, env)
		}
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
		if err != nil {
			break
		}
		fs := strings.Fields(string(b)[strings.LastIndex(string(b), ")")+1:]) // the name in brackets can hold anything
		if len(fs) < 2 {
			break
		}
		if pid, err = strconv.Atoi(fs[1]); err != nil {
			break
		}
	}
	return out
}
