package resolve

import (
	"slices"
	"strings"

	"se/internal/resolve/spelling"
)

// Correction is one input read as another (F33): the input it is (a flag, or "" for a name), the word given and the
// choice it was read as.
type Correction struct{ Input, From, To string }

// Line is the report of the correction, as the shell writes it on stderr and the agent tool's text starts with it:
// se: corrected: <input> <word> -> <choice> (C43 use 9).
func (c Correction) Line() string {
	return "se: corrected: " + strings.TrimSpace(c.Input+" "+c.From) + " -> " + c.To
}

// Readings gives the choices that word may mean (RG1.4, F33): the choices in another letter case when there are any,
// else the near ones: those at edit distance 1 (Distance), and those that word is a prefix of with at least two
// letters. A choice equal to word is its only reading. One reading is a correction; two or more are refused.
func Readings(word string, choices []string) []string {
	if slices.Contains(choices, word) {
		return []string{word}
	}
	var folded, near []string
	for _, c := range choices {
		switch {
		case slices.Contains(folded, c) || slices.Contains(near, c):
		case strings.EqualFold(c, word):
			folded = append(folded, c)
		case spelling.Distance(word, c) == 1 || len([]rune(word)) >= 2 && strings.HasPrefix(c, word):
			near = append(near, c)
		}
	}
	if len(folded) > 0 {
		return folded
	}
	return near
}

// Ambiguous gives the words of a refusal for two or more readings: could mean a or b.
func Ambiguous(found []string) string { return "could mean " + strings.Join(found, " or ") }
