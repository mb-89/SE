//go:build !windows

package real

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Child gives the process of the program name that the process parent started; 0: none, or a system with no /proc.
func Child(parent int, name string) int { return ChildWith(parent, name, "") }

// ChildWith is Child for a process with the word arg in its command line; "": any.
func ChildWith(parent int, name, arg string) int {
	stats, _ := filepath.Glob("/proc/[0-9]*/stat")
	for _, p := range stats {
		b, _ := os.ReadFile(p) // <pid> (<name>) <state> <parent> ...
		pid, rest, _ := strings.Cut(string(b), " ("+name+") ")
		var state string
		var of int
		if n, _ := fmt.Sscan(rest, &state, &of); n == 2 && of == parent && state != "Z" {
			line, _ := os.ReadFile(filepath.Join(filepath.Dir(p), "cmdline"))
			if arg != "" && !slices.Contains(strings.Split(string(line), "\x00"), arg) {
				continue
			}
			id, _ := strconv.Atoi(pid)
			return id
		}
	}
	return 0
}
