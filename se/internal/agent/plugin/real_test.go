package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// R2 (AB5 T13, door suite, SE_REAL=1): the real Claude Code validates the generated plugin, and runs the band's
// mod tests (statusbar/mod/band.test.tsx) on the mod as the plugin carries it. No session runs, so no model call.
func TestRealPluginCarriesTheBand(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real harness: set SE_REAL=1")
	}
	claude, err := exec.LookPath("claude")
	if err != nil {
		t.Fatal("no claude on the PATH")
	}
	dir := filepath.Join(t.TempDir(), "se")
	for p, b := range generate(t, input(t)) {
		f := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	test, err := os.ReadFile("../statusbar/mod/band.test.tsx")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "band.test.tsx"), test, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"plugin", "validate", dir}, {"plugin", "test", dir}} {
		cmd := exec.Command(claude, args...)
		cmd.Env = append(os.Environ(), "CLAUDE_CONFIG_DIR="+t.TempDir())
		out, err := cmd.CombinedOutput()
		if err != nil || strings.Contains(string(out), "(fail)") {
			t.Errorf("claude %s: %v\n%s", strings.Join(args[:2], " "), err, out)
		} else {
			t.Logf("claude %s:\n%s", strings.Join(args[:2], " "), tail(string(out), 12))
		}
	}
}

func tail(s string, n int) string {
	l := strings.Split(strings.TrimSpace(s), "\n")
	return strings.Join(l[max(0, len(l)-n):], "\n")
}
