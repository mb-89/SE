package programs

import (
	"syscall"
	"unsafe"
)

// isTerminal says whether the file descriptor is a terminal: it has terminal settings (isatty).
func isTerminal(fd uintptr) bool {
	var t syscall.Termios
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCGETA, uintptr(unsafe.Pointer(&t)))
	return e == 0
}
