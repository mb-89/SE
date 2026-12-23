package real

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"se/internal/io/programs"
)

// Build builds the main package pkg as the program name in the folder dir and gives its path, with the ending that a
// program has on this system.
func Build(t testing.TB, dir, name, pkg string) string {
	t.Helper()
	p := filepath.Join(dir, programs.Real{}.File(name))
	if r, err := (programs.Real{}).Run("go", []string{"build", "-o", p, pkg}, ""); err != nil || r.Exit != 0 {
		t.Fatalf("go build %s: %v\n%s%s", pkg, err, r.Stdout, r.Stderr)
	}
	return p
}

// JSON gives s as a JSON string with its quotes: a path of Windows has a backslash, which JSON escapes.
func JSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// BuildSE builds the programs se, se-hub and se-modules in the folder dir and gives the path of se. A test of the real SE
// takes the three, as the installation has them.
func BuildSE(t testing.TB, dir string) string {
	t.Helper()
	Build(t, dir, "se-hub", "se/cmd/se-hub")
	Build(t, dir, "se-modules", "se/cmd/se-modules")
	return Build(t, dir, "se", "se/cmd/se")
}
