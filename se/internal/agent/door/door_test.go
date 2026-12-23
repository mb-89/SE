package door

import (
	"strings"
	"testing"
)

// C13: a folder that becomes a repository while the daemon runs (se new) is an SE project from then on; a yes is kept.
func TestUntilYes(t *testing.T) {
	asked, repo := 0, false
	in := UntilYes(func() bool { asked++; return repo })
	first := in()
	repo = true
	if first || !in() || !in() || asked != 2 {
		t.Errorf("first %t, then %t after %d asks; want no, then yes, with 2 asks", first, in(), asked)
	}
}

// DEC-U84: the calls with no verdict are a machine finding, so se status shows their number.
func TestUnansweredFinding(t *testing.T) {
	f := Unanswered(3, "")
	if f.Rule != "prc-008" || f.ID == "" || f.Severity != "warning" || !strings.HasSuffix(f.Cause, ": 3") || !strings.Contains(f.Remedy, "(3 calls ") || f.Link == "" {
		t.Errorf("%+v", f)
	}
}
