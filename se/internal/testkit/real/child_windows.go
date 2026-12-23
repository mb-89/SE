package real

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Children gives the processes of the program name that the process parent started. name has no ending.
func Children(parent int, name string) (out []int) {
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(h)
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(h, &e); err == nil; err = windows.Process32Next(h, &e) {
		if int(e.ParentProcessID) == parent && strings.EqualFold(windows.UTF16ToString(e.ExeFile[:]), name+".exe") {
			out = append(out, int(e.ProcessID))
		}
	}
	return out
}

// ChildWith is Child for a process with a word in its command line. This system does not tell the line: it gives the first.
func ChildWith(parent int, name, _ string) int { return Child(parent, name) }

// Freeze says that this system cannot stop a process for a while.
func Freeze(int) bool { return false }

// Thaw does nothing: Freeze stops none.
func Thaw(int) {}
