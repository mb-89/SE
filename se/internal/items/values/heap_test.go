package values

import (
	"fmt"
	"runtime"
	"testing"
)

func heap() uint64 {
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

// A checker that lives as long as the daemon keeps no value: a CUE context keeps all that was compiled in it.
func TestCheckerKeepsNoValue(t *testing.T) {
	c := New()
	run := func(from, n int) {
		for i := range n {
			vs, faults := c.Parse(map[string]any{Key: map[string]any{"max": fmt.Sprintf("%d bar", from+i), "note": "a text"}})
			if len(faults) != 0 || vs["max"].Value != float64(from+i) {
				t.Fatalf("parse %d: %v %v", from+i, vs, faults)
			}
			if got, err := c.compute(fmt.Sprintf("a: %d\nout: a*2 + 1\n", from+i)); err != nil || got != float64(2*(from+i)+1) {
				t.Fatalf("calculation %d: %v %v", from+i, got, err)
			}
		}
	}
	run(0, 2000)
	before := heap()
	run(2000, 6000)
	after := heap()
	runtime.KeepAlive(c) // it lives on, as in the daemon
	t.Logf("the heap: %d KB after 2,000 values, %d KB after 8,000", before>>10, after>>10)
	if after > before+2<<20 {
		t.Errorf("the heap grew from %d MB to %d MB in 6,000 values", before>>20, after>>20)
	}
}
