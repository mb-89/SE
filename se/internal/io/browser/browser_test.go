package browser

import (
	"testing"
)

// The addresses escape the token, so a token with a reserved character still opens its page.
func TestLinksEscapeTheToken(t *testing.T) {
	if got, want := LiveLink(9000, "status", "a b"), "http://127.0.0.1:9000/status.html?obs-live=a+b&obs-answers=a+b"; got != want {
		t.Errorf("LiveLink: %q; want %q", got, want)
	}
}
