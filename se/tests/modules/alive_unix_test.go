//go:build !windows

package modules

import (
	"os"
	"syscall"
)

// alive says whether the process runs.
func alive(p *os.Process) bool { return p.Signal(syscall.Signal(0)) == nil }
