package real

import (
	"slices"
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

// ChildWith is Child for a process with arg as a word of its command line.
func ChildWith(parent int, name, arg string) int {
	for _, id := range Children(parent, name) {
		if slices.Contains(strings.Fields(commandLine(id)), arg) {
			return id
		}
	}
	return 0
}

// commandLine gives the command line of the process pid; "": the system does not say it.
func commandLine(pid int) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	b := make([]uintptr, 1<<13) // a UNICODE_STRING, and its text behind it: 32 KB of text at most
	var n uint32
	if windows.NtQueryInformationProcess(h, windows.ProcessCommandLineInformation, unsafe.Pointer(&b[0]), uint32(len(b))*uint32(unsafe.Sizeof(b[0])), &n) != nil {
		return ""
	}
	return (*windows.NTUnicodeString)(unsafe.Pointer(&b[0])).String()
}

// Freeze says that this system cannot stop a process for a while.
func Freeze(int) bool { return false }

// Thaw does nothing: Freeze stops none.
func Thaw(int) {}
