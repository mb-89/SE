package registry

import (
	"fmt"
	"slices"
	"strings"

	"se/internal/msg"
)

// Correction is one input read as another (F33): the input it is (a flag, or "" for a name), the word given and the
// choice it was read as.
type Correction struct{ Input, From, To string }

// Line is the report of the correction, as the shell writes it on stderr and the agent tool's text starts with it:
// se: corrected: <input> <word> -> <choice> (C43 use 9).
func (c Correction) Line() string {
	return "se: corrected: " + strings.TrimSpace(c.Input+" "+c.From) + " -> " + c.To
}

// Correct gives the one choice that word means without doubt, and the correction when it is not word itself (RG1.4,
// F33). A choice is a reading of word when it differs only in letter case, when it is at edit distance 1 (Distance),
// or when word is a prefix of it with at least two letters. A reading in another letter case wins over the others.
// Two or more readings are refused, naming each; no reading is refused, listing the choices (Q5).
func Correct(input, word string, choices []string) (string, *Correction, error) {
	if slices.Contains(choices, word) {
		return word, nil, nil
	}
	found := Readings(word, choices)
	what := strings.TrimSpace(input + " " + fmt.Sprintf("%q", word))
	expect := "one of " + strings.Join(choices, ", ")
	switch len(found) {
	case 1:
		return found[0], &Correction{Input: input, From: word, To: found[0]}, nil
	case 0:
		return "", nil, &msg.Refusal{Cause: what + " is none of the choices", Expectation: expect,
			Remedy: "write one of the choices"}
	}
	return "", nil, &msg.Refusal{Cause: what + " " + Ambiguous(found), Expectation: expect + ", or a word with one certain reading",
		Remedy: "write the one you mean in full: " + strings.Join(found, " or ")}
}

// Readings gives the choices that word may mean, by the rules of Correct: the choices in another letter case when
// there are any, else the near ones. A choice equal to word is its only reading.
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
		return Distance(word, c) == 1 || (len([]rune(word)) >= 2 && strings.HasPrefix(c, word))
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

// Distance is the optimal string alignment distance of a and b: the edits that turn a into b, where one edit adds,
// removes or changes a letter, or swaps two neighbour letters.
func Distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	d := make([][]int, len(x)+1)
	for i := range d {
		d[i] = make([]int, len(y)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(x); i++ {
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(x)][len(y)]
}
