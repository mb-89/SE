package guard

import "testing"

// A line that the guard cannot follow (eval) runs its script all the same: both rules find it, so a project that lowers the one keeps the other.
func TestAScriptBesideALineThatCannotBeRead(t *testing.T) {
	x := newTable(t, "work")
	if got := x.rules("bash", "printf 'go test ./...' > t.sh; eval \"$X\"; bash t.sh"); got != "shell.unparsed tests.direct" {
		t.Errorf("%q; want both rules", got)
	}
}
