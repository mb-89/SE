package learn

import (
	"strings"
	"sync"
	"testing"
)

// Finding 17 of the wave 3 review (C06, C41 use 1): first lines logged at the same time give one format line, and
// it comes first.
func TestLogFormatLineOnce(t *testing.T) {
	x, tree := project()
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	var wg sync.WaitGroup
	for range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = Log(x, "cli", "se mode", "ok")
		}()
	}
	wg.Wait()
	b, _ := tree.Read(opLogPath)
	ls := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(ls) != 41 || ls[0] != formatLine+opLogFormat || strings.Count(string(b), formatLine) != 1 {
		t.Fatalf("%d lines:\n%s", len(ls), b)
	}
}
