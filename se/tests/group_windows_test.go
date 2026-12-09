package tests

import "os/exec"

// ownGroup does nothing on Windows; killGroup stops the program only.
func ownGroup(*exec.Cmd) {}

func killGroup(cmd *exec.Cmd) error { return cmd.Process.Kill() }
