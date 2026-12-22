// core is the wasm core of the bridgehead placement. The index lives natively in the Go bridgehead. The core
// takes a request, checks it, asks the bridgehead through the host function se.index, and shapes the answer.
// It holds no index state, so a swap of the core keeps the index.
//go:build wasip1

package main

import (
	"encoding/json"
	"unsafe"

	"indexproc/ix"
)

//go:wasmimport se index
func hostIndex(ptr, n uint32) uint64

//go:wasmimport se take
func hostTake(handle, ptr uint32)

var (
	buf = make([]byte, 1<<16)
	in  []byte
	out []byte
)

//go:wasmexport reserve
func reserve(n uint32) uint32 {
	if int(n) > len(buf) {
		buf = make([]byte, n)
	}
	return uint32(uintptr(unsafe.Pointer(&buf[0])))
}

//go:wasmexport handle
func handle(n uint32) uint32 {
	var q ix.Request
	var r ix.Response
	if err := json.Unmarshal(buf[:n], &q); err != nil || q.Op == "" {
		r.Err = "bad request"
	} else {
		req, _ := json.Marshal(q)
		res := hostIndex(uint32(uintptr(unsafe.Pointer(&req[0]))), uint32(len(req)))
		h, l := uint32(res>>32), uint32(res)
		in = make([]byte, l+1)
		hostTake(h, uint32(uintptr(unsafe.Pointer(&in[0]))))
		json.Unmarshal(in[:l], &r)
	}
	out, _ = json.Marshal(r)
	return uint32(len(out))
}

// pass checks the request in wasm and gives the bridgehead's answer back as bytes, with no decode.
//
//go:wasmexport pass
func pass(n uint32) uint32 {
	var q ix.Request
	if err := json.Unmarshal(buf[:n], &q); err != nil || q.Op == "" {
		out = []byte(`{"err":"bad request"}`)
		return uint32(len(out))
	}
	res := hostIndex(uint32(uintptr(unsafe.Pointer(&buf[0]))), n)
	h, l := uint32(res>>32), uint32(res)
	out = make([]byte, l+1)
	hostTake(h, uint32(uintptr(unsafe.Pointer(&out[0]))))
	out = out[:l]
	return l
}

//go:wasmexport outptr
func outptr() uint32 { return uint32(uintptr(unsafe.Pointer(&out[0]))) }

func main() {}
