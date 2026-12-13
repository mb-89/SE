//go:build !windows

package programs

import "os/exec"

// prepare: on Linux and macOS the argument list reaches the program as it is; there is no command line to build.
func prepare(string, *exec.Cmd) error { return nil }
