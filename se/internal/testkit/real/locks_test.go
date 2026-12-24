package real

import "testing"

// A lock that a new Git takes and drops is no write: the budgets of the costs must hold with each version of Git.
func TestALockThatWritesNothingIsNoWrite(t *testing.T) {
	for file, want := range map[string]bool{
		"/p/.git/AUTO_MERGE.lock": true, "/p/.git/packed-refs.lock": true, "/p/.git/index.lock": false, "/p/.git/HEAD.lock": false,
	} {
		if got := guards(file); got != want {
			t.Errorf("%s: %v; want %v", file, got, want)
		}
	}
}
