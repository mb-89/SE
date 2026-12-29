package tests

import (
	"os/exec"
	"strconv"
)

// ownGroup does nothing on Windows; killGroup stops the program with the programs that it started: a stand-in of
// tests/fake runs the real one as its child.
func ownGroup(*exec.Cmd) {}

func killGroup(cmd *exec.Cmd) error {
	if exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run() == nil {
		return nil
	}
	return cmd.Process.Kill()
}
