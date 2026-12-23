package atonce

import (
	"slices"
	"testing"
)

func TestEachNumberOnce(t *testing.T) {
	for _, n := range []int{0, 1, 1000} {
		got := make([]int, n)
		Each(n, func(i int) { got[i]++ })
		if slices.ContainsFunc(got, func(c int) bool { return c != 1 }) {
			t.Errorf("%d: %v", n, got)
		}
	}
}
