package programs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
)

// The test command of a project runs through sh on each system.
func TestTheShellRuns(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	r, err := Real{}.Run("sh", []string{"-c", "unset SE_WORKSPACE\necho \"one two\" && exit 3"}, "")
	if err != nil || r.Exit != 3 || strings.TrimSpace(r.Stdout) != "one two" {
		t.Errorf("%+v %v", r, err)
	}
}

// Git for Windows leaves its shell off the PATH: it is found beside the folders that are on it.
func TestTheShellBesideGit(t *testing.T) {
	top := t.TempDir()
	sh := filepath.Join(top, "Git", "bin", "sh.exe")
	if err := os.MkdirAll(filepath.Dir(sh), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sh, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(top, "other", "deep", "bin")
	for dir, want := range map[string]string{filepath.Join(top, "Git", "cmd"): sh, filepath.Join(top, "Git", "mingw64", "bin"): sh, other: ""} {
		if got := shellBeside(strings.Join([]string{other, dir}, string(os.PathListSeparator))); got != want {
			t.Errorf("%s: %q; want %q", dir, got, want)
		}
	}
}

// A program that takes longer than its limit is ended, and those that it started too.
func TestAProgramHasALimit(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	left := filepath.Join(t.TempDir(), "left")
	begin := time.Now()
	r, err := Real{Dir: filepath.Dir(left)}.Within(time.Second).Run("sh", []string{"-c", "echo begun; (sleep 3; echo x > left) & sleep 30; echo end"}, "")
	var late *sio.Late
	if took := time.Since(begin); !errors.As(err, &late) || strings.TrimSpace(r.Stdout) != "begun" || took > 2500*time.Millisecond {
		t.Errorf("%+v, %v after %s; want its end at the limit, with what it said", r, err, took)
	}
	time.Sleep(time.Until(begin.Add(4 * time.Second)))
	if _, err := os.Stat(left); err == nil {
		t.Error("a program that it started went on")
	}
	if r, err := (Real{}).Within(time.Minute).Run("sh", []string{"-c", "echo a"}, ""); err != nil || strings.TrimSpace(r.Stdout) != "a" {
		t.Errorf("one that ends in time: %+v, %v", r, err)
	}
}
