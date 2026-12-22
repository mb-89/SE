//go:build !windows

package real

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Child gives the process of the program name that the process parent started; 0: none, or a system with no /proc.
func Child(parent int, name string) int {
	stats, _ := filepath.Glob("/proc/[0-9]*/stat")
	for _, p := range stats {
		b, _ := os.ReadFile(p) // <pid> (<name>) <state> <parent> ...
		pid, rest, _ := strings.Cut(string(b), " ("+name+") ")
		var state string
		var of int
		if n, _ := fmt.Sscan(rest, &state, &of); n == 2 && of == parent && state != "Z" {
			id, _ := strconv.Atoi(pid)
			return id
		}
	}
	return 0
}
