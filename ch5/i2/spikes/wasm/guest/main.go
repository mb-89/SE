package main

import (
	"unsafe"
	"wasmbench/work"
)

var buf = make([]byte, 64*1024)
var out []byte

//go:wasmexport bufptr
func bufptr() uint32 { return uint32(uintptr(unsafe.Pointer(&buf[0]))) }

//go:wasmexport handle
func handle(n uint32) uint32 {
	out = work.Handle(buf[:n])
	copy(buf, out)
	return uint32(len(out))
}

//go:wasmexport compute
func compute(n uint32) uint32 { return uint32(work.Compute(int(n))) }

//go:wasmexport noop
func noop() uint32 { return 1 }

func main() {}
