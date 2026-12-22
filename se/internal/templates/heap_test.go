package templates

import (
	"fmt"
	"runtime"
	"testing"
)

// Checks of items keep no item: a CUE context keeps all that was compiled in it, and the daemon lives long.
func TestCheckKeepsNoItem(t *testing.T) {
	ts, _ := Load(Default())
	r := ts.Get("Requirement")
	heap := func() uint64 {
		var m runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	run := func(from, n int) {
		for i := range n {
			Check(r, map[string]any{"title": fmt.Sprintf("Title %d", from+i), "status": "open", "strange": "x"})
		}
	}
	run(0, 1000)
	before := heap()
	run(1000, 3000)
	after := heap()
	runtime.KeepAlive(r) // it lives on, as in the daemon
	t.Logf("the heap: %d KB after 1,000 checks, %d KB after 4,000", before>>10, after>>10)
	if after > before+2<<20 {
		t.Errorf("the heap grew from %d MB to %d MB in 3,000 checks", before>>20, after>>20)
	}
}
