// Package atonce does work of one kind at the same time.
package atonce

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// Each calls do for each number under n, as many at the same time as the machine has processors, and returns when all are done.
// do writes to a place of its own number only.
func Each(n int, do func(i int)) {
	var next atomic.Int64
	var all sync.WaitGroup
	for range min(n, runtime.GOMAXPROCS(0)) {
		all.Go(func() {
			for i := int(next.Add(1)) - 1; i < n; i = int(next.Add(1)) - 1 {
				do(i)
			}
		})
	}
	all.Wait()
}
