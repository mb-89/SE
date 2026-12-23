//go:build !linux && !windows

package real

import (
	"testing"
	"time"
)

// CPU skips the test: on this system SE has no way to.
func CPU(t *testing.T, _ int) time.Duration {
	t.Helper()
	t.Skip("this system does not tell the processor time of another process to a test")
	return 0
}

// CPUWithStarted is CPU: only on Linux it tells the processes that pid started, too.
func CPUWithStarted(t *testing.T, pid int) time.Duration {
	t.Helper()
	return CPU(t, pid)
}
