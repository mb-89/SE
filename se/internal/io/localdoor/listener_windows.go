package localdoor

import (
	"net"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Listener listens on the socket f, which another program or another part of this one held before. Windows ties a socket to the queue
// of the one who listened on it last, also after the end of that one, and lets nobody else listen then. So the tie goes first.
func Listener(f *os.File) (net.Listener, error) {
	c, err := f.SyscallConn()
	if err != nil {
		return nil, err
	}
	if err := c.Control(func(h uintptr) {
		var none [2]uintptr // FILE_COMPLETION_INFORMATION with no port and no key
		_ = windows.NtSetInformationFile(windows.Handle(h), &windows.IO_STATUS_BLOCK{}, (*byte)(unsafe.Pointer(&none)),
			uint32(unsafe.Sizeof(none)), windows.FileReplaceCompletionInformation)
	}); err != nil {
		return nil, err
	}
	return net.FileListener(f)
}
