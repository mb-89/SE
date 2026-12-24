//go:build !windows

package osdoor_test

import (
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"se/internal/io/files"
	"se/internal/io/files/filerules"
	"se/internal/io/files/wholefile"
	"se/internal/resolve"
)

// A disk that is full in the middle of a write: every write says so, the old file stays whole, and no part of a new one
// stays. A limit on the size of a file stands for the full disk; it holds for a whole process, so a child runs it.
func TestRealFullDisk(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	const child = "SE_FULL_DISK"
	if os.Getenv(child) == "" {
		c := exec.Command(os.Args[0], "-test.run", "^TestRealFullDisk$", "-test.v")
		c.Env = append(os.Environ(), child+"=1")
		if out, err := c.CombinedOutput(); err != nil || !strings.Contains(string(out), "--- PASS") {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	root := t.TempDir()
	f := files.Real{Root: root, Rules: filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners)}}
	if err := f.Write("modules.yaml", []byte("old\n"), "sentinel"); err != nil {
		t.Fatal(err)
	}
	signal.Ignore(syscall.SIGXFSZ)
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 1000, Max: 1000}); err != nil {
		t.Skip(err)
	}
	big := strings.Repeat("x", 5000)
	for name, write := range map[string]func() error{
		"Write": func() error { return f.Write("modules.yaml", []byte(big), "sentinel") },
		"Update": func() error {
			return f.Update("modules.yaml", "sentinel", func([]byte) ([]byte, error) { return []byte(big), nil })
		},
		"Append": func() error { return f.Append(".se/op.log", big, "learn") },
		"Head":   func() error { _, err := f.Head(".se/sessions/new.yaml", big, "settings"); return err },
		"Create": func() error { return wholefile.Create(filepath.Join(root, "new"), big, 0o600) },
	} {
		if err := write(); err == nil {
			t.Errorf("%s gives no error", name)
		}
	}
	if b, err := f.Read("modules.yaml"); string(b) != "old\n" {
		t.Errorf("the old file is %.20q %v", b, err)
	}
	for _, dir := range []string{".", ".se/sessions"} {
		names, _ := f.List(dir)
		for _, n := range names {
			if n != "modules.yaml" && n != ".se" {
				t.Errorf("left in %s: %s", dir, n)
			}
		}
	}
}
