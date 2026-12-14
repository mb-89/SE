// The guest is the index as a wasm module. The host hands every file in (add), then asks finish; queries go
// through handle with the JSON of ix.Request. The module has no file door: the host reads and hands bytes in.
package main

import (
	"unsafe"

	"indexproc/ix"
)

var (
	buf   = make([]byte, 1<<20)
	out   []byte
	files []ix.File
	x     = ix.New()
)

//go:wasmexport reserve
func reserve(n uint32) uint32 {
	if int(n) > len(buf) {
		buf = make([]byte, n)
	}
	return uint32(uintptr(unsafe.Pointer(&buf[0])))
}

// add takes one file: the path (plen bytes), then the data (dlen bytes), in buf.
//
//go:wasmexport add
func add(plen, dlen uint32) {
	p := string(buf[:plen])
	d := make([]byte, dlen)
	copy(d, buf[plen:plen+dlen])
	files = append(files, ix.File{Path: p, Data: d})
}

//go:wasmexport finish
func finish() uint32 {
	x = ix.Build(files, 1)
	files = nil
	return uint32(x.Len())
}

//go:wasmexport handle
func handle(n uint32) uint32 {
	out = ix.Handle(x, buf[:n], nil)
	return uint32(len(out))
}

//go:wasmexport outptr
func outptr() uint32 { return uint32(uintptr(unsafe.Pointer(&out[0]))) }

func main() {}
