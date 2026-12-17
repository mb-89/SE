package values

// This file is the change side of the named values (IT2.2, F63.c, F63.d). A changed value needs no code here: every
// use reads the value fresh (IT2.1). What this file adds is the guess mark, which every use shows, and the view of
// the uses that tells whether what an item shows has changed.

import "strings"

// GuessMark is the mark before a guess at each use: ~300 bar.
const GuessMark = "~"

// Marked gives the text the reader sees at a use: Shown, with GuessMark before it for a guess. Shown itself has no
// mark, so a compare of two values keeps the guess apart.
func (v Value) Marked() string {
	if v.Guess {
		return GuessMark + v.Shown()
	}
	return v.Shown()
}

// View gives what the uses show, one line per use: the link and the marked value. Two views differ exactly when a
// reader sees another value or mark.
func View(uses []Use) string {
	var b strings.Builder
	for _, u := range uses {
		b.WriteString(u.Link + "\t" + u.Value.Marked() + "\n")
	}
	return b.String()
}
