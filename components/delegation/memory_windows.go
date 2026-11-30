//go:build windows

package delegation

import (
	"syscall"
	"unsafe"
)

const windows = true

// physicalMemoryMiB is the device's installed memory in MiB, as kernel32's
// GetPhysicallyInstalledSystemMemory answers it in KiB.
func physicalMemoryMiB() (int, bool) {
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetPhysicallyInstalledSystemMemory")
	var kib uint64
	if ok, _, _ := proc.Call(uintptr(unsafe.Pointer(&kib))); ok == 0 {
		return 0, false
	}
	return int(kib / 1024), true
}
