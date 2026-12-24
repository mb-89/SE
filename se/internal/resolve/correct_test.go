package resolve_test

import (
	"slices"
	"testing"

	"se/internal/resolve"
	"se/internal/resolve/spelling"
)

// The tests of RG1.4: input is corrected only when one reading is certain (F33).

// T1 (card): a near miss has one reading; an exact word is its own. A correction has its report.
func TestNearMissIsCorrected(t *testing.T) {
	for _, c := range []struct{ word, want string }{
		{"scpoe", "scope"},     // two neighbour letters swapped
		{"scop", "scope"},      // one letter missing
		{"sccope", "scope"},    // one letter too many
		{"Scope", "scope"},     // letter case
		{"proj", "project"},    // a prefix of one choice
		{"sessoin", "session"}, // a swap
		{"scope", "scope"},     // the word itself
	} {
		if got := resolve.Readings(c.word, []string{"scope", "session", "project", "batch"}); !slices.Equal(got, []string{c.want}) {
			t.Errorf("Readings(%q): %v; want %q alone", c.word, got, c.want)
		}
	}
	if line := (resolve.Correction{Input: "--scope", From: "scpoe", To: "scope"}).Line(); line != "se: corrected: --scope scpoe -> scope" {
		t.Errorf("the report is %q", line)
	}
}

// T2 (card): a two-way miss has both readings, and a refusal names both; a word with no certain reading has none.
func TestTwoWayMissHasBothReadings(t *testing.T) {
	got := resolve.Readings("of", []string{"on", "off"})
	if !slices.Equal(got, []string{"on", "off"}) || resolve.Ambiguous(got) != "could mean on or off" {
		t.Errorf("of: %v, %q", got, resolve.Ambiguous(got))
	}
	for word, choices := range map[string][]string{"nothing": {"on", "off"}, "s": {"scope", "session"}} { // one letter is no certain prefix
		if got := resolve.Readings(word, choices); len(got) != 0 {
			t.Errorf("%s: %v; want no reading", word, got)
		}
	}
}

// T3: a reading in another letter case wins over the other readings.
func TestLetterCaseWins(t *testing.T) {
	if got := resolve.Readings("ERROR", []string{"errors", "error"}); !slices.Equal(got, []string{"error"}) {
		t.Errorf("ERROR: %v, want error", got)
	}
	if spelling.Distance("ab", "ba") != 1 || spelling.Distance("scope", "scop") != 1 || spelling.Distance("a", "abc") != 2 {
		t.Error("Distance is not the optimal string alignment distance")
	}
}
