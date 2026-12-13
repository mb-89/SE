package registry_test

import (
	"strings"
	"testing"

	"se/internal/msg/kit"
	"se/internal/registry"
)

// The tests of RG1.4: input is corrected only when one reading is certain (F33).

// T1 (card): a near miss is corrected and reported; an exact word is no correction.
func TestNearMissIsCorrected(t *testing.T) {
	for _, c := range []struct{ word, want string }{
		{"scpoe", "scope"},     // two neighbour letters swapped
		{"scop", "scope"},      // one letter missing
		{"sccope", "scope"},    // one letter too many
		{"Scope", "scope"},     // letter case
		{"proj", "project"},    // a prefix of one choice
		{"sessoin", "session"}, // a swap
	} {
		got, fix, err := registry.Correct("--scope", c.word, []string{"scope", "session", "project", "batch"})
		if err != nil || got != c.want || fix == nil {
			t.Errorf("Correct(%q): %q %v %v; want %q and a correction", c.word, got, fix, err, c.want)
			continue
		}
		if line := fix.Line(); line != "se: corrected: --scope "+c.word+" -> "+c.want {
			t.Errorf("Correct(%q): the report is %q", c.word, line)
		}
	}
	got, fix, err := registry.Correct("--scope", "scope", []string{"scope", "session"})
	if err != nil || got != "scope" || fix != nil {
		t.Errorf("an exact word: %q %v %v; want it as it is", got, fix, err)
	}
}

// T2 (card): a two-way miss is refused, and the refusal names both readings; a word with no reading lists the
// choices.
func TestTwoWayMissIsRefused(t *testing.T) {
	_, fix, err := registry.Correct("--level", "of", []string{"on", "off"})
	if fix != nil {
		t.Errorf("of: corrected to %v", fix)
	}
	if r := kit.Refused(t, err); r != nil && (!strings.Contains(r.Cause, "on") || !strings.Contains(r.Cause, "off") ||
		!strings.Contains(r.Cause, "--level")) {
		t.Errorf("of: the cause %q does not name --level, on and off", r.Cause)
	}
	_, _, err = registry.Correct("--level", "nothing", []string{"on", "off"})
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Expectation, "on, off") {
		t.Errorf("nothing: the expectation %q does not list the choices", r.Expectation)
	}
	_, _, err = registry.Correct("--scope", "s", []string{"scope", "session"})
	kit.Refused(t, err) // one letter is no certain prefix
}

// T3: a reading in another letter case wins over the other readings.
func TestLetterCaseWins(t *testing.T) {
	got, fix, err := registry.Correct("--level", "ERROR", []string{"errors", "error"})
	if err != nil || got != "error" || fix == nil {
		t.Errorf("ERROR: %q %v %v, want error", got, fix, err)
	}
	if registry.Distance("ab", "ba") != 1 || registry.Distance("scope", "scop") != 1 || registry.Distance("a", "abc") != 2 {
		t.Error("Distance is not the optimal string alignment distance")
	}
}
