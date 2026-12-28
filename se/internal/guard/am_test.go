package guard_test

import "testing"

// The old guard's list also held git am: it commits onto the branch that is checked out, so on the default branch it lands there.
func TestGitAmLandsOnTheBranch(t *testing.T) {
	for on, want := range map[string]string{"main": "warn", "work": "allow"} {
		if got, a := guardPushDev(t, "git am x.patch", on); got != want {
			t.Errorf("on %s: %s, want %s (%+v)", on, got, want, a)
		}
	}
}
