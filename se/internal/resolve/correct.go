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
	if found := readings(choices, func(c string) bool { return strings.EqualFold(c, word) }); len(found) > 0 {
		return found
	}
	return nearReadings(word, choices)
}

// Ambiguous gives the words of a refusal for two or more readings: could mean a or b.
func Ambiguous(found []string) string { return "could mean " + strings.Join(found, " or ") }

// nearReadings gives the choices at edit distance 1 from word, and those that word starts with two or more letters of.
func nearReadings(word string, choices []string) []string {
	return readings(choices, func(c string) bool {
		return spelling.Distance(word, c) == 1 || (len([]rune(word)) >= 2 && strings.HasPrefix(c, word))
	})
}

// readings gives the choices that meet ok, once each, in their order.
func readings(choices []string, ok func(string) bool) []string {
	var out []string
	for _, c := range choices {
		if ok(c) && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}
