package programs

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// HUB1.10: the stamp of the running program is the size and change time of its file.
func TestStampOfTheRunningProgram(t *testing.T) {
	s := Process{}.Stamp()
	if s == "" || s != (Process{}).Stamp() {
		t.Errorf("stamp %q, then %q; want the same text, not empty", s, Process{}.Stamp())
	}
}

// A build that takes the file of a program while it starts is no part of that program: the stamp stays the one of the
// build that runs. Only Linux says which file runs; elsewhere a program reads its stamp as its first act.
func TestStampIsOfTheBuildThatRuns(t *testing.T) {
	if _, err := os.Stat(runningFile); err != nil {
		t.Skip("this system does not say which file runs")
	}
	dir := t.TempDir()
	b, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	exe, newer, out := filepath.Join(dir, "exe"), filepath.Join(dir, "newer"), filepath.Join(dir, "out")
	if err := errors.Join(os.WriteFile(exe, b, 0o700), os.WriteFile(newer, []byte("a newer build"), 0o700)); err != nil {
		t.Fatal(err)
	}
	want := StampOf(exe)
	c := exec.Command(exe)
	c.Env = append(os.Environ(), takerEnv+"="+out, newerEnv+"="+newer)
	if b, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	if got, _ := os.ReadFile(out); string(got) != want || StampOf(exe) == want {
		t.Errorf("the stamp is %q, and the file has %q; want the build that runs, %q", got, StampOf(exe), want)
	}
}

// HUB1.10: a program and its copy have one build ID, the one that go tool buildid says. A file that is another one than the
// stamp says has none, and so has a file that is no program.
func TestBuildID(t *testing.T) {
	said, err := exec.Command("go", "tool", "buildid", os.Args[0]).Output()
	if err != nil {
		t.Skipf("go tool buildid: %v", err)
	}
	want := strings.TrimSpace(string(said))
	b, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	copied, text := filepath.Join(dir, "copy"), filepath.Join(dir, "text")
	if err := errors.Join(os.WriteFile(copied, b, 0o700), os.WriteFile(text, []byte("no program"), 0o600)); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct{ what, got, want string }{
		{"this program", Process{}.BuildID(Process{}.Stamp()), want},
		{"a copy", BuildID(copied, StampOf(copied)), want},
		{"a file that changed", BuildID(copied, "1 1"), ""},
		{"no program", BuildID(text, StampOf(text)), ""},
		{"no file", BuildID(filepath.Join(dir, "none"), ""), ""},
	} {
		if x.got != x.want || want == "" {
			t.Errorf("%s: %q; want %q", x.what, x.got, x.want)
		}
	}
}

// A daemon outlives the folder of the shell that started it: it runs in the temp folder.
func TestDetachedLeavesTheCallersFolder(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	out := filepath.Join(t.TempDir(), "at")
	if err := (Process{}).Detached(exe, nil, append(os.Environ(), takerEnv+"="+out, asEnv+"=at")); err != nil {
		t.Fatal(err)
	}
	var got []byte
	for end := time.Now().Add(5 * time.Second); len(got) == 0 && time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		got, _ = os.ReadFile(out)
	}
	at, err := os.Stat(string(got))
	if err != nil {
		t.Fatalf("the program runs in %q: %v", got, err)
	}
	want, err := os.Stat(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(at, want) { // Windows can write the folder in two ways
		t.Errorf("the program runs in %q; want %q", got, os.TempDir())
	}
}
