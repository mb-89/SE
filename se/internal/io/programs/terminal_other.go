//go:build !linux && !darwin && !windows

package programs

// isTerminal is not known on this system: SE takes no terminal (C44: SE is tested on Linux).
func isTerminal(uintptr) bool { return false }
