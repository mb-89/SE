//go:build !linux

package programs

import (
	"os"
	"os/exec"
	"strconv"

	sio "se/internal/io"
)

// endTree ends the program p, and on Windows each one below it. On macOS those go on.
func endTree(p *os.Process) {
	_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid)).Run() // no such program on macOS
	_ = p.Kill()
}

// Above: see sio.Programs. Not built for this system yet: only the variables of the call itself tell who acts there.
func (Real) Above() []sio.Running { return nil }
