package programs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// HUB1.10: the stamp of the running program's file is its size and change time; the daemon compares it each tick.
func TestStampOfTheRunningProgram(t *testing.T) {
	s := Process{}.Stamp()
	if s == "" || s != (Process{}).Stamp() {
		t.Errorf("stamp %q, then %q; want the same text, not empty", s, Process{}.Stamp())
	}
}

// A daemon outlives the folder of the shell that started it: it runs in the temp folder.
func TestDetachedLeavesTheCallersFolder(t *testing.T) {
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("needs /bin/sh; the folder is set by the same line on each system")
	}
	t.Chdir(t.TempDir())
	out := filepath.Join(t.TempDir(), "at")
	if err := (Process{}).Detached("/bin/sh", []string{"-c", "pwd -P > " + out}, os.Environ()); err != nil {
		t.Fatal(err)
	}
	var got []byte
	for end := time.Now().Add(5 * time.Second); len(got) == 0 && time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		got, _ = os.ReadFile(out)
	}
	want, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(got)) != want {
		t.Errorf("the program runs in %q; want %q", got, want)
	}
}
