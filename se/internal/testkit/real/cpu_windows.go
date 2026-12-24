package real

import (
	"syscall"
	"testing"
	"time"
)

// CPU gives the processor time that the process pid took since its start. A busy machine does not change it.
func CPU(t *testing.T, pid int) time.Duration {
	t.Helper()
	const queryLimited = 0x1000 // PROCESS_QUERY_LIMITED_INFORMATION
	h, err := syscall.OpenProcess(queryLimited, false, uint32(pid))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = syscall.CloseHandle(h) }()
	var born, ended, kernel, user syscall.Filetime
	if err := syscall.GetProcessTimes(h, &born, &ended, &kernel, &user); err != nil {
		t.Fatal(err)
	}
	ticks := func(f syscall.Filetime) int64 { return int64(f.HighDateTime)<<32 | int64(f.LowDateTime) }
	return time.Duration(ticks(kernel)+ticks(user)) * 100 * time.Nanosecond
}

// CPUWithStarted is CPU: only on Linux it tells the processes that pid started, too.
func CPUWithStarted(t *testing.T, pid int) time.Duration {
	t.Helper()
	return CPU(t, pid)
}
