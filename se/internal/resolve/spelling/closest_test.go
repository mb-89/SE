package spelling

import (
	"strings"
	"testing"
)

// Finding 58 of the prose review: a close name is named, a far one is not.
func TestNear(t *testing.T) {
	names := []string{".gitignore", "goals.md", "se.yaml"}
	for name, want := range map[string]string{"goal.md": "goals.md", "se.yam": "se.yaml", "nofile.md": "", "x": ""} {
		if got := strings.Join(Near(name, names), " "); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}
