// The breaks of pure.Keep that a review tried. A test that fails names a wrong answer that Keep still gives.
package logic

import (
	"testing"
	"time"

	"brk/pure"
)

func TestPointerKeyIsStale(t *testing.T) {
	p := &lines{[]string{"a"}}
	one, _ := Kept(p)
	p.s = append(p.s, "b")
	two, _ := Kept(p)
	t.Logf("pointer key: %d then %d, want 1 then 2", one, two)
	if two != 2 {
		t.Error("STALE")
	}
}

func TestPanicIsKeptAsZeroAndNil(t *testing.T) {
	func() { defer func() { t.Log("first call panics:", recover() != nil) }(); _, _ = KeptPanics("x") }()
	defer func() { t.Log("second call panics:", recover() != nil) }()
	n, err := KeptPanics("x")
	t.Errorf("WRONG ANSWER on the second call: %d, %v", n, err)
}

func TestSpareCapacity(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Log("refused:", r)
		}
	}()
	a, _ := KeptSpare("k")
	b, _ := KeptSpare("k")
	x := append(a.l, "from A")
	y := append(b.l, "from B")
	_, _ = KeptSpare("k")
	_, _ = KeptSpare("k")
	t.Logf("A sees %q, B sees %q", x[1], y[1])
	if x[1] != "from A" {
		t.Error("SHARED: A's list holds B's word, and the comparison is silent")
	}
}

func TestWriteBetweenLooks(t *testing.T) {
	f := pure.Keep(func(string) ([]int, error) { return []int{1}, nil })
	for range 8 {
		_, _ = f("k")
	}
	v, _ := f("k") // hit 9
	v[0] = 7
	for range 6 { // hits 10 to 15
		if w, _ := f("k"); w[0] != 1 {
			t.Errorf("a changed answer is handed out, no look until hit 16")
			return
		}
	}
}

func TestFuncFieldChange(t *testing.T) {
	type o struct{ f *func() int }
	g := func() int { return 1 }
	f := pure.Keep(func(string) (o, error) { return o{&g}, nil })
	a, _ := f("k")
	*a.f = func() int { return 2 }
	b, _ := f("k")
	if (*b.f)() != 1 {
		t.Error("a changed function value is not seen")
	}
}

func TestRecursionSameKey(t *testing.T) {
	var f func(int) (int, error)
	f = pure.Keep(func(n int) (int, error) { return f(n) })
	done := make(chan bool)
	go func() { defer func() { _ = recover(); done <- true }(); _, _ = f(1) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Error("a function that asks itself for the same key waits for ever")
	}
}
