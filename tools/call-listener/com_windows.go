//go:build windows && (amd64 || arm64)

// serves: F60

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

// This file is the way to the COM objects of Windows, with Go's own packages alone. Each object is a pointer to a pointer
// to a list of functions; a method is a place in that list, as the header files of Windows give it.

var (
	ole32            = syscall.NewLazyDLL("ole32.dll")
	coInitializeEx   = ole32.NewProc("CoInitializeEx")
	coUninitialize   = ole32.NewProc("CoUninitialize")
	coCreateInstance = ole32.NewProc("CoCreateInstance")
	coTaskMemFree    = ole32.NewProc("CoTaskMemFree")
	propVariantClear = ole32.NewProc("PropVariantClear")
)

// object is a COM object.
type object struct{ methods *[64]uintptr }

// The places of the methods that each object has.
const release = 2

// result is a result of Windows that is an error.
type result uint32

func (r result) Error() string {
	if s := syscall.Errno(uint32(r) & 0xffff); uint32(r)>>16 == 0x8007 { // an error of Windows itself
		return s.Error()
	}
	return fmt.Sprintf("Windows says 0x%08X", uint32(r))
}

// call calls the method at the place m. The directive keeps what the arguments point to where it is until Windows is done.
//
//go:uintptrescapes
func (o *object) call(m int, args ...uintptr) error {
	r, _, _ := syscall.SyscallN(o.methods[m], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	if int32(r) < 0 {
		return result(r)
	}
	return nil
}

func (o *object) release() {
	if o != nil {
		_ = o.call(release)
	}
}

// guid names a class or an interface.
type guid struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

func (g *guid) ptr() uintptr { return uintptr(unsafe.Pointer(g)) }

// text gives the string of Windows at p, and frees it.
func text(p *uint16) string {
	if p == nil {
		return ""
	}
	defer coTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	return utf16(p)
}

// utf16 gives the string of Windows at p, which ends with a zero.
func utf16(p *uint16) string {
	n := 0
	for q := p; *q != 0; q = (*uint16)(unsafe.Add(unsafe.Pointer(q), 2)) {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}
