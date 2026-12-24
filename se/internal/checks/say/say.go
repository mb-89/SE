// Package say has the small words of the answers of the checks: a count, a list that is cut, and each thing once.
package say

import (
	"fmt"
	"slices"
	"strings"
)

// Count gives a number with its word: "1 look", "3 looks".
func Count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// Few names the first three of the ids and counts the rest.
func Few(ids []string) string {
	if len(ids) <= 3 {
		return strings.Join(ids, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(ids[:3], ", "), len(ids)-3)
}

// First gives the first most of the lines; one more, in the form more, counts the rest.
func First(lines []string, most int, more string) []string {
	if n := len(lines) - most; n > 0 {
		return append(lines[:most:most], fmt.Sprintf(more, n))
	}
	return lines
}

// Once gives each of the things once, in their order.
func Once[T comparable](of ...T) []T {
	var out []T
	for _, o := range of {
		if !slices.Contains(out, o) {
			out = append(out, o)
		}
	}
	return out
}
