// Package say has the small words of the answers of the checks: a count, a list that is cut, a place.
package say

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Counted gives a number with the word for one or for more: "1 look", "3 looks".
func Counted(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + more
}

// AtMost gives the first most of all, and a last one that counts the rest in the words rest: "%d more".
func AtMost(all []string, most int, rest string) []string {
	if n := len(all) - most; n > 0 {
		return append(slices.Clone(all[:most]), fmt.Sprintf(rest, n))
	}
	return all
}

// Quoted gives the ID as a person types it in a shell.
func Quoted(id string) string {
	if !strings.ContainsAny(id, " '\"$`") {
		return id
	}
	return "'" + strings.ReplaceAll(id, "'", `'\''`) + "'"
}

// Few names the first three of the ids and counts the rest.
func Few(ids []string) string {
	if len(ids) <= 3 {
		return strings.Join(ids, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(ids[:3], ", "), len(ids)-3)
}

func Place(p string, line int) string {
	if line > 0 {
		return p + ":" + strconv.Itoa(line)
	}
	return p
}

// Once gives each of ids once, in their order.
func Once[T comparable](ids []T) (out []T) {
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}
