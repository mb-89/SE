package vcs

import "testing"

// A git that ends in the middle of its answer, or that gives anything else, ends no program of SE.
func TestAnAnswerOfGitThatIsCutOffIsRead(t *testing.T) {
	for _, out := range []string{"\x1f\x1f\x1f", "\x1e\x1f\x1f2026-01-01T09:00:00Z\x1fSE-Step: need\n", "\x1ea", "-\x1f\x1f\x1f"} {
		if cs, _, err := trailed(out, "HEAD", "SE-Step"); err != nil || len(cs) != 0 {
			t.Errorf("%q gives %v %v; want no commit", out, cs, err)
		}
	}
}
