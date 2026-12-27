package guard

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/process/guards/shell"
)

// Each text that sends an agent to the scratch folder names the one folder.
func TestTextsNameTheScratchFolder(t *testing.T) {
	n := 0
	for _, m := range manifests(t) {
		for _, r := range m.Sentinel {
			for _, s := range []string{r.Expectation, r.Remedy} {
				if i := strings.Index(s, "scratch folder"); i >= 0 {
					n++
					if !strings.HasPrefix(s[i:], "scratch folder "+sio.ScratchDir+" ") {
						t.Errorf("%s: %s", r.Name, s)
					}
				}
			}
		}
	}
	if n != 8 || !strings.Contains(shell.FileRoute, "scratch folder "+sio.ScratchDir+" ") {
		t.Errorf("%d texts, and the remedy of the shell rules: %s", n, shell.FileRoute)
	}
}
