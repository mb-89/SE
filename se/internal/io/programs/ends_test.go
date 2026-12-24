package programs

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// crashEnv makes this program crash in the way that it names, with the folder of its Ends in crashDirEnv.
const (
	crashEnv    = "SE_TEST_CRASH"
	crashDirEnv = "SE_TEST_CRASH_DIR"
)

// crashNow is the program of the test below.
func crashNow(how string) {
	fmt.Print(Ends{Dir: os.Getenv(crashDirEnv)}.Crashed())
	switch how {
	case "panic":
		done := make(chan bool)
		go func() { defer close(done); var m map[string]int; m["a"] = 1 }()
		<-done
		time.Sleep(time.Minute)
	case "error":
		Ends{Dir: os.Getenv(crashDirEnv)}.Say("se: refused: no port")
		os.Exit(1)
	}
	os.Exit(0)
}

// The next program finds the last words of the one before it, once: a panic in any goroutine, or the error that ended it. One that ended in order,
// or that something killed, left none.
func TestRealTheLastWordsOfAProgramStay(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real programs: set SE_REAL=1")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "hub")
	run := func(how string) string {
		c := exec.Command(exe)
		c.Env = append(os.Environ(), crashEnv+"="+how, crashDirEnv+"="+dir)
		out, _ := c.Output()
		return string(out)
	}
	run("panic")
	if got := run("error"); !strings.HasPrefix(got, "panic: assignment to entry in nil map at se/internal/io/programs/ends_test.go:") {
		t.Errorf("after a panic: %q", got)
	}
	if got := run("in order"); got != "se: refused: no port" {
		t.Errorf("after an error: %q", got)
	}
	if got := run("in order"); got != "" {
		t.Errorf("after an end in order: %q", got)
	}
}

// The list of the ends is small, and the newest stand in it.
func TestTheListOfEndsIsSmall(t *testing.T) {
	e := Ends{Dir: filepath.Join(t.TempDir(), "hub")}
	at := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	for i := range 3 * mostEnds {
		e.Note(at.Add(time.Duration(i)*time.Minute), "se", fmt.Sprint("panic: ", i, "\n", strings.Repeat("x", 5000)))
	}
	b, err := os.ReadFile(e.List())
	if err != nil {
		t.Fatal(err)
	}
	ls := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(ls) != mostEnds || !strings.HasPrefix(ls[len(ls)-1], "2026-12-24T09:59:00Z se: panic: 59 xxx") || len(b) > mostEnds*(longestEnd+50) {
		t.Errorf("%d lines, %d bytes; the last: %.80s", len(ls), len(b), ls[len(ls)-1])
	}
}
