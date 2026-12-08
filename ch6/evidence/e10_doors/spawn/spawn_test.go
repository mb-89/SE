// Sketch: the same "not implemented" answer, by a spawned stand-in binary and by an in-memory call of main.
package spawn

import (
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func run(args []string, stderr io.Writer) int { // the shape of se's main: args and doors in, exit code out
	io.WriteString(stderr, "se: not implemented: "+strings.Join(args, " ")+"\n")
	return 3
}

func buildSE(bin string) ([]byte, error) {
	c := exec.Command("go", "build", "-o", bin, "./cmd/se")
	c.Dir = "../../../../se"
	return c.CombinedOutput()
}

func TestCost(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "se")
	if out, err := buildSE(bin); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	const n = 100
	t0 := time.Now()
	for i := 0; i < n; i++ {
		_ = exec.Command(bin, "version").Run()
	}
	spawn := time.Since(t0)
	t0 = time.Now()
	var sb strings.Builder
	for i := 0; i < n; i++ {
		run([]string{"version"}, &sb)
	}
	mem := time.Since(t0)
	t.Logf("%d runs: spawned %v (%v each), in memory %v (%v each)", n, spawn, spawn/n, mem, mem/n)
}
