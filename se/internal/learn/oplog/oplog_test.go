package oplog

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
	b, _ := tree.Read(Path)
	ls := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(ls) != 41 || ls[0] != formatLine+logFormat || strings.Count(string(b), formatLine) != 1 {
		t.Fatalf("%d lines:\n%s", len(ls), b)
	}
}

// F54.d: an address in the log has no sign-in, whoever writes the line: git gives SE the whole address of a push.
func TestTheLogKeepsNoSignIn(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	x := sio.IO{Files: tree, Clock: clock.NewFake(time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC))}
	if _, err := Log(x, "shell", "se pre-push https://ann:s3cr3tword@example.invalid/far.git --refs -", "done", "ssh://git:s3cr3tword@example.invalid/x"); err != nil {
		t.Fatal(err)
	}
	b, _ := tree.Read(Path)
	if s := string(b); strings.Contains(s, "s3cr3tword") || !strings.Contains(s, "se pre-push https://example.invalid/far.git --refs -") {
		t.Errorf("the log: %s", s)
	}
}
