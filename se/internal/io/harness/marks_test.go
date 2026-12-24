package harness

import "testing"

// The marks of a session come with 2.1.132 of Claude Code; a version that nobody can read counts as a new one.
func TestUnmarked(t *testing.T) {
	for v, want := range map[string]bool{"2.1.131": true, "2.0.200": true, "1.9.9": true, "2.1.132": false, "2.1.358": false, "2.2.0": false, "": false, "unknown": false} {
		if Unmarked(v) != want {
			t.Errorf("%q: %v", v, !want)
		}
	}
}
