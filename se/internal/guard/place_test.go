package guard_test

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/process/guards/shell"
	"se/internal/resolve"
)

// Each text that sends an agent to the scratch folder names the one folder.
func TestTextsNameTheScratchFolder(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, m := range ms {
		for _, r := range m.Sentinel {
			for _, s := range []string{r.Expectation, r.Remedy} {
				if i := strings.Index(s, "scratch folder"); i >= 0 {
					n++
					if !strings.HasPrefix(s[i:], "scratch folder "+sio.ScratchDir) {
						t.Errorf("%s: %s", r.Name, s)
					}
				}
			}
		}
	}
	if n < 8 || !strings.Contains(shell.FileRoute, sio.ScratchDir) {
		t.Errorf("%d texts", n)
	}
}
