// Command guest is a wasip1 reactor that checks items and messages with CUE.
// Build: GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o ../host/guest.wasm .
package main

import (
	"runtime"
	"unsafe"

	"cuewasm/check"
)

var models = map[string]*check.Model{}
var in []byte
var out []byte

//go:wasmexport se_alloc
func seAlloc(n uint32) uint32 {
	in = make([]byte, n)
	return uint32(uintptr(unsafe.Pointer(&in[0])))
}

// se_init compiles the models: 1 = templates, 2 = contracts, 3 = both.
//
//go:wasmexport se_init
func seInit(which uint32) uint32 {
	if which&1 != 0 {
		models["templates"] = check.Templates()
	}
	if which&2 != 0 {
		models["contracts"] = check.Contracts()
	}
	return 0
}

// se_handle checks the request in the buffer of se_alloc. The result is pointer<<32 | length.
//
//go:wasmexport se_handle
func seHandle(n uint32) uint64 {
	out = check.Handle(models, in[:n])
	return uint64(uintptr(unsafe.Pointer(&out[0])))<<32 | uint64(len(out))
}

func main() {}

// se_heap gives the guest's Go heap in use, in KB, after a GC.
//
//go:wasmexport se_heap
func seHeap() uint32 {
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	return uint32(m.HeapAlloc >> 10)
}

// se_gc runs a full GC inside the guest.
//
//go:wasmexport se_gc
func seGC() { runtime.GC() }
