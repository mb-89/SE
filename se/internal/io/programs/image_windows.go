package programs

import "golang.org/x/sys/windows"

// image gives the first n bytes of this program from its memory: after a new install, the file with its name is another one.
func image(n int) []byte {
	var at windows.Handle // a module's handle is where it starts
	if windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &at) != nil {
		return nil
	}
	b, read := make([]byte, n), uintptr(0)
	_ = windows.ReadProcessMemory(windows.CurrentProcess(), uintptr(at), &b[0], uintptr(n), &read) // what it read counts
	return b[:read]
}
