package programs

import (
	"os/exec"
	"syscall"
)

// prepare gives the command the line of WindowsCommandLine, so the line that runs is the tested one, and refuses a
// batch file (PR1 P4, P5).
func prepare(name string, c *exec.Cmd) error {
	if viaShell(c.Path) {
		return batchRefused(name, c.Path)
	}
	line, err := WindowsCommandLine(c.Path, c.Args[1:])
	if err != nil {
		return err
	}
	if c.SysProcAttr == nil {
		c.SysProcAttr = &syscall.SysProcAttr{}
	}
	c.SysProcAttr.CmdLine = line
	return nil
}
