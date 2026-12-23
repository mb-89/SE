package module

import (
	"fmt"
	"runtime/debug"
	"strings"
	"time"

	"se/internal/io/clock"
)

// Caught runs fn and gives a panic of it as an error, with the place that panicked. It ends the panic for the one ask
// or value that caused it: the part goes on.
func Caught(fn func()) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v%s", p, place(string(debug.Stack())))
		}
	}()
	fn()
	return nil
}

// AtMost runs fn, waits for it at most d and says whether it came back; else it goes on by itself.
func AtMost(d time.Duration, fn func()) bool {
	done := make(chan struct{})
	go func() { defer close(done); fn() }()
	select {
	case <-done:
		return true
	case <-clock.Real{}.After(d):
		return false
	}
}

// place gives the file and line of the panic in the stack: the first frame after the one of panic itself.
func place(stack string) string {
	_, after, ok := strings.Cut(stack, "\npanic(")
	if !ok {
		return ""
	}
	lines := strings.Split(after, "\n") // the file of panic, then the function that panicked and its file
	if len(lines) < 4 {
		return ""
	}
	at, _, _ := strings.Cut(strings.TrimSpace(lines[3]), " +0x")
	if i := strings.LastIndex(at, "/se/"); i >= 0 {
		at = at[i+1:]
	}
	return " at " + at
}

// waits waits for more as long as for an answer of the hub, and says whether it came.
func waits(more <-chan struct{}) bool {
	select {
	case <-more:
		return true
	case <-clock.Real{}.After(HostWait):
		return false
	}
}
