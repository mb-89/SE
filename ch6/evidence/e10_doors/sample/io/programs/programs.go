package programs

import "os/exec"

func Run(name string, args ...string) ([]byte, error) { return exec.Command(name, args...).Output() }
