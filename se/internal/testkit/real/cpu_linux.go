package real

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// CPU gives the processor time that the process pid took since its start. A busy machine does not change it.
func CPU(t *testing.T, pid int) time.Duration {
	t.Helper()
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(b), ") ")
	var user, kernel int64
	if f := strings.Fields(rest); len(f) > 12 { // utime and stime, the fields 14 and 15 of the line
		_, _ = fmt.Sscan(f[11], &user)
		_, _ = fmt.Sscan(f[12], &kernel)
	}
	return time.Duration(user+kernel) * 10 * time.Millisecond // the kernel counts in hundredths of a second
}
