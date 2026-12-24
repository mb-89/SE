package programs

import (
	"fmt"
	"sync"
	"testing"

	sio "se/internal/io/port"
)

// SE runs programs in the background too: the fake takes calls at the same time, and keeps each of them. A taught program
// may run another one. The race detector sees each call that does not (go test -race).
func TestFakeTakesCallsAtTheSameTime(t *testing.T) {
	f := NewFake()
	f.TeachProgram("go", func([]string, string) sio.Result {
		r, _ := f.Run("sh", nil, "")
		f.InSealed()
		return r
	})
	f.Teach("sh", sio.Result{})
	calls := []func(i int){
		func(int) { _, _ = f.Run("go", []string{"version"}, "") },
		func(int) { _, _ = f.Sealed("go", nil, "") },
		func(int) { _, _ = f.Interactive("go", nil, nil, nil, nil) },
		func(int) { _ = f.Detach([]string{"test"}) },
		func(i int) {
			f.Teach(fmt.Sprint("node ", i), sio.Result{})
			f.TeachProgram("npm", nil)
			f.Missing("uv")
			f.OnPath("uv", nil)
		},
	}
	var wg sync.WaitGroup
	for _, call := range calls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 50 {
				call(i)
			}
		}()
	}
	wg.Wait()
	if len(f.SealedLines) != 50 || len(f.Interactives) != 50 || len(f.Detached) != 50 || f.InSealed() {
		t.Errorf("sealed %d, interactive %d, detached %d; want 50 of each", len(f.SealedLines), len(f.Interactives), len(f.Detached))
	}
}
