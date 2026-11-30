// se:template se/go-package 1.0.0

// Package ghread is SE's one reading of GitHub's plain values, with the standard library only: a
// time as GitHub writes it, a label among an issue's labels, and issue numbers in order. The
// review trigger (review-due), the snapshot reader (snap) and the fleet ask it, so none keeps a
// copy, and the review trigger still builds from the standard library alone.
package ghread

import (
	"slices"
	"sort"
	"time"
)

// When reads a time as GitHub writes it; ok is false for none.
func When(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// HasLabel says whether labels hold the label, as written.
func HasLabel(labels []string, label string) bool { return slices.Contains(labels, label) }

// Numbers are a map's numbers in order.
func Numbers[V any](m map[int]V) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}
