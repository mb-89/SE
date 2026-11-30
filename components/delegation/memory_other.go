//go:build !windows

package delegation

// windows is whether the device runs Windows, where capacity reads the memory too.
const windows = false

// physicalMemoryMiB is read on Windows only, as work_tickets.py read it.
func physicalMemoryMiB() (int, bool) { return 0, false }
