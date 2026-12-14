// The guest is a wasip1 reactor: one instance per module, called by one host goroutine at a time.
package main

import (
	"runtime"
	"time"
	"unsafe"

	"nonblock/work"
)

var buf = make([]byte, 64*1024)

// seen counts the messages this instance handled: the module's own state.
var seen uint64

//go:wasmexport bufptr
func bufptr() uint32 { return uint32(uintptr(unsafe.Pointer(&buf[0]))) }

// handle is the short message: decode 1 KB JSON, change it, encode it.
//
//go:wasmexport handle
func handle(n uint32) uint32 {
	seen++
	out := work.Handle(buf[:n])
	copy(buf, out)
	return uint32(len(out))
}

//go:wasmexport seen
func seenCount() uint64 { return seen }

// The long job. Design 1 runs it in one call (job_all). Design 2 runs it in slices (job_start, job_step).
var job struct{ state, left uint64 }

//go:wasmexport job_all
func jobAll(n uint64) uint64 { return work.Spin(1, n) }

//go:wasmexport job_start
func jobStart(n uint64) { job.state, job.left = 1, n }

// job_step does at most k rounds. It gives 0 while rounds are left ("call me again"), else 1.
//
//go:wasmexport job_step
func jobStep(k uint64) uint32 {
	if k > job.left {
		k = job.left
	}
	job.state = work.Spin(job.state, k)
	job.left -= k
	if job.left == 0 {
		return 1
	}
	return 0
}

//go:wasmexport job_result
func jobResult() uint64 { return job.state }

//go:wasmexport noop
func noop() uint32 { return 1 }

// ---- Probe 4: goroutines inside the reactor ----

var bg uint64 // counted by background goroutines

// spawn starts one goroutine that counts forever and yields after each round.
//
//go:wasmexport spawn
func spawn() {
	go func() {
		for {
			bg++
			runtime.Gosched()
		}
	}()
}

// spawn_sleeper starts one goroutine that counts once per millisecond of sleep.
//
//go:wasmexport spawn_sleeper
func spawnSleeper() {
	go func() {
		for {
			time.Sleep(time.Millisecond)
			bg++
		}
	}()
}

//go:wasmexport bg
func bgCount() uint64 { return bg }

// yield gives the Go scheduler k chances to run other goroutines inside this call.
//
//go:wasmexport yield
func yield(k uint32) {
	for i := uint32(0); i < k; i++ {
		runtime.Gosched()
	}
}

// chanwait starts a goroutine and waits on a channel for its result inside the export.
//
//go:wasmexport chanwait
func chanwait() uint64 {
	c := make(chan uint64)
	go func() { c <- work.Spin(1, 1000) }()
	return <-c
}

// sleep waits inside the export.
//
//go:wasmexport sleep
func sleep(ms uint32) { time.Sleep(time.Duration(ms) * time.Millisecond) }

// parallel splits Spin over k goroutines and waits for all inside the export.
//
//go:wasmexport parallel
func parallel(k uint32, n uint64) uint64 {
	c := make(chan uint64)
	for i := uint32(0); i < k; i++ {
		go func() { c <- work.Spin(uint64(i)+1, n/uint64(k)) }()
	}
	var s uint64
	for i := uint32(0); i < k; i++ {
		s ^= <-c
	}
	return s
}

// deadlock waits on a channel that nothing fills.
//
//go:wasmexport deadlock
func deadlock() { <-make(chan int) }

func main() {}
