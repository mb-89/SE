package real

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// CPU gives the processor time that the process pid took since its start. A busy machine does not change it.
func CPU(t *testing.T, pid int) time.Duration {
	t.Helper()
	_, took, err := stat(pid)
	if err != nil {
		t.Fatal(err)
	}
	return took
}

// CPUWithStarted is CPU, and that of the processes that pid started and that run now, such as the one that runs the parts of a hub.
func CPUWithStarted(t *testing.T, pid int) time.Duration {
	t.Helper()
	all := CPU(t, pid)
	fs, err := filepath.Glob("/proc/[0-9]*")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fs {
		id, _ := strconv.Atoi(filepath.Base(f))
		if parent, took, err := stat(id); err == nil && parent == pid { // an error: it ended meanwhile
			all += took
		}
	}
	return all
}

// stat gives the process that started pid, and the processor time that pid took.
func stat(pid int) (parent int, took time.Duration, err error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, 0, err
	}
	_, rest, _ := strings.Cut(string(b), ") ")
	var user, kernel int64
	if f := strings.Fields(rest); len(f) > 12 { // ppid, utime and stime, the fields 4, 14 and 15 of the line
		_, _ = fmt.Sscan(f[1], &parent)
		_, _ = fmt.Sscan(f[11], &user)
		_, _ = fmt.Sscan(f[12], &kernel)
	}
	return parent, time.Duration(user+kernel) * 10 * time.Millisecond, nil // the kernel counts in hundredths of a second
}
