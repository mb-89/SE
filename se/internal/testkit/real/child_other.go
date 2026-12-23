//go:build !windows

package real

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

// Children gives the processes of the program name that the process parent started; none on a system with no /proc.
func Children(parent int, name string) (out []int) {
	stats, _ := filepath.Glob("/proc/[0-9]*/stat")
	for _, p := range stats {
		b, _ := os.ReadFile(p) // <pid> (<name>) <state> <parent> ...
		pid, rest, _ := strings.Cut(string(b), " ("+name+") ")
		var state string
		var of int
		if n, _ := fmt.Sscan(rest, &state, &of); n == 2 && of == parent && state != "Z" {
			id, _ := strconv.Atoi(pid)
			out = append(out, id)
		}
	}
	return out
}

// ChildWith is Child for a process with the word arg in its command line.
func ChildWith(parent int, name, arg string) int {
	for _, id := range Children(parent, name) {
		line, _ := os.ReadFile(filepath.Join("/proc", strconv.Itoa(id), "cmdline"))
		if slices.Contains(strings.Split(string(line), "\x00"), arg) {
			return id
		}
	}
	return 0
}

// Freeze stops the process pid as a disk that does not answer does, and Thaw lets it go on. false: this system cannot.
func Freeze(pid int) bool { return pid > 0 && syscall.Kill(pid, syscall.SIGSTOP) == nil }

// Thaw lets a process go on that Freeze stopped.
func Thaw(pid int) {
	if pid > 0 { // 0 is this process and all beside it
		_ = syscall.Kill(pid, syscall.SIGCONT)
	}
}
