package retro

import (
	"strings"
	"testing"
)

// F22.g: the overhaul says in words what each rule that never fired expects, beside its number, and lists them in one table; what we
// change has one line for all of them.
//
// serves: F22.g
func TestARuleThatNeverFiredIsNamedInWords(t *testing.T) {
	r := Report{Number: 1, Overhaul: &Overhaul{Why: "it was asked for", NeverFired: []string{"chk-002", "cfg-008", "chk-029"}}}
	files := Vault(r)
	first, table := files["what-we-change.md"], files["rules-that-never-fired.md"]
	if strings.Contains(first, "chk-002") || !strings.Contains(first, "3 rules") || !strings.Contains(first, "[[rules-that-never-fired") {
		t.Errorf("what we change:\n%s", first)
	}
	for _, want := range []string{"`chk-002`", "settings key unknown", "`rule.<ID>.level`"} {
		if !strings.Contains(table, want) {
			t.Errorf("the table lacks %q:\n%s", want, table)
		}
	}
}
