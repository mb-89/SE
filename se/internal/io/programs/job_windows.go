//go:build windows

package programs

import (
	"os"
	"sync"
	"syscall"
	"unsafe"
)

// The hub's job object (S15): each module process joins it, and the OS ends them all when the hub's handle to
// the job closes, also when the hub is killed. It covers a module that hangs before it connects. Not run here
// (Linux); built for Windows.

const (
	jobObjectExtendedLimitInformation = 9      // JobObjectExtendedLimitInformation
	jobObjectLimitKillOnJobClose      = 0x2000 // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	processSetQuota                   = 0x0100 // PROCESS_SET_QUOTA
	processTerminate                  = 0x0001 // PROCESS_TERMINATE
)

// jobLimits is JOBOBJECT_EXTENDED_LIMIT_INFORMATION.
type jobLimits struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
	IoInfo                  [6]uint64 // IO_COUNTERS
	ProcessMemoryLimit      uintptr
	JobMemoryLimit          uintptr
	PeakProcessMemoryUsed   uintptr
	PeakJobMemoryUsed       uintptr
}

// jobObject is the hub's job object, made at the first module start.
type jobObject struct {
	once   sync.Once
	handle syscall.Handle
}

// get gives the job object's handle; 0 when it cannot be made.
func (j *jobObject) get() syscall.Handle {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	j.once.Do(func() {
		h, _, _ := kernel32.NewProc("CreateJobObjectW").Call(0, 0)
		if h == 0 {
			return
		}
		var l jobLimits
		l.LimitFlags = jobObjectLimitKillOnJobClose
		r, _, _ := kernel32.NewProc("SetInformationJobObject").Call(h, jobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l))
		if r == 0 {
			_ = syscall.CloseHandle(syscall.Handle(h))
			return
		}
		j.handle = syscall.Handle(h) // kept open for the hub's life: the OS closes it at the hub's end
	})
	return j.handle
}

// contain puts the process p into the hub's job object.
func (j *jobObject) contain(p *os.Process) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	h0 := j.get()
	if h0 == 0 {
		return
	}
	h, err := syscall.OpenProcess(processSetQuota|processTerminate, false, uint32(p.Pid))
	if err != nil {
		return
	}
	defer syscall.CloseHandle(h)
	_, _, _ = kernel32.NewProc("AssignProcessToJobObject").Call(uintptr(h0), uintptr(h))
}
