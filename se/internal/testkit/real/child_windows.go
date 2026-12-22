package real

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Child gives the process of the program name that the process parent started; 0: none. name has no ending.
func Child(parent int, name string) int {
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(h)
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(h, &e); err == nil; err = windows.Process32Next(h, &e) {
		if int(e.ParentProcessID) == parent && strings.EqualFold(windows.UTF16ToString(e.ExeFile[:]), name+".exe") {
			return int(e.ProcessID)
		}
	}
	return 0
}
