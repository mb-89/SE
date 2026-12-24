package part

import "testing"

// What was read of a workspace holds for one run of its parts, and for none while its folder is gone.
func TestTheRunsOfAWorkspace(t *testing.T) {
	r := &runs{}
	if r.of("/w/a") != 0 {
		t.Error("a workspace that never opened runs")
	}
	first := r.starts("/w/a")
	one := r.of("/w/a")
	if one == 0 || r.of("/w/b") != 0 {
		t.Errorf("the first run is %d, that of another workspace %d", one, r.of("/w/b"))
	}
	first()
	if r.of("/w/a") != 0 {
		t.Error("the folder is gone, and its parts run")
	}
	r.starts("/w/a")
	if two := r.of("/w/a"); two == 0 || two == one {
		t.Errorf("the run after it is %d, as the first one", two)
	}
	first() // late: the next run is not its own
	if r.of("/w/a") == 0 {
		t.Error("the end of the first run ended the second one")
	}
}
