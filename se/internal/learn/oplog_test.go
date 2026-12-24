package learn

import (
	"strings"
	"sync"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/resolve"
)

// Finding 17 of the wave 3 review (C06, C41 use 1): first lines logged at the same time give one format line, and
// it comes first.
func TestLogFormatLineOnce(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	x := sio.IO{Files: tree, Clock: clock.NewFake(time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC))}
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	var wg sync.WaitGroup
	for range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = Log(x, "cli", "se mode", "ok")
		}()
	}
	wg.Wait()
	b, _ := tree.Read(OpLog)
	ls := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(ls) != 41 || ls[0] != formatLine+opLogFormat || strings.Count(string(b), formatLine) != 1 {
		t.Fatalf("%d lines:\n%s", len(ls), b)
	}
}
