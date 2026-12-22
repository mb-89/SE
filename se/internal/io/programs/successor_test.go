package programs

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// takerEnv makes the test binary act as a new build that takes over: it writes what it got to the file of this name.
const takerEnv = "SE_TEST_TAKER"

// takerAs makes the taker another program: one that ends before its first act, or an older build, which does not know the
// handover and lives on.
const (
	takerAs = "SE_TEST_TAKER_AS"
	asEnds  = "ends"
	asOld   = "old"
)

// newerEnv names a newer build, which takes the file of the taker as the taker starts; the taker then writes its stamp.
const newerEnv = "SE_TEST_NEWER"

// taker is the main of the new build.
func taker() {
	if to := os.Getenv(takerEnv); to != "" {
		switch os.Getenv(takerAs) {
		case asEnds:
			os.Exit(2)
		case asOld:
			marked := os.Getenv(successorEnv) != ""
			f, _ := os.OpenFile(to, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			_, _ = fmt.Fprintln(f, "start", marked)
			_ = f.Close()
			if marked {
				time.Sleep(time.Minute) // nothing comes before its word
			}
			os.Exit(0)
		}
		if newer := os.Getenv(newerEnv); newer != "" {
			_ = os.Rename(newer, os.Args[0])
			_ = os.WriteFile(to, []byte(Process{}.Stamp()), 0o600)
			os.Exit(0)
		}
		left, door, ok := Process{}.Left()
		if ok && door != nil {
			ln, err := net.FileListener(door)
			if err == nil {
				_ = ln.(*net.TCPListener).SetDeadline(time.Now().Add(5 * time.Second)) // a hang guard only
				_, err = ln.Accept()
			}
			left = fmt.Append(left, " and a caller, error ", err)
		}
		_ = os.WriteFile(to, left, 0o600)
		os.Exit(0)
	}
}

// A program that knows the handover gets the values and the socket, with the caller that waits in it. One that does not,
// an older build, is started anew with neither: it takes its port itself.
func TestASuccessorGetsWhatItKnows(t *testing.T) {
	dir := t.TempDir()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	door, err := ln.(*net.TCPListener).File()
	if err != nil {
		t.Fatal(err)
	}
	wrote := func(file string, want string) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			got, _ := os.ReadFile(file)
			if string(got) == want {
				return
			}
			if time.Now().After(end) {
				t.Fatalf("the successor wrote %q; want %q", got, want)
			}
		}
	}
	part := filepath.Join(dir, Real{}.File("part")) // a file that is still written: the socket stays open for the next try
	if err := os.WriteFile(part, []byte("a part of a program"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := (Process{}).Successor(part, nil, os.Environ(), []byte("the values"), door); err == nil {
		t.Error("a part of a program started")
	}
	as := func(to, what string) []string { return append(os.Environ(), takerEnv+"="+to, takerAs+"="+what) }
	// One that starts and ends before its first act: a part that the system can run, or a broken build.
	if err := (Process{}).Successor(os.Args[0], nil, as(part, asEnds), []byte("the values"), door); err == nil {
		t.Error("a program that ended at once took the place")
	}
	caller, err := net.DialTimeout("tcp", ln.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer caller.Close()
	knows := filepath.Join(dir, "knows")
	if err := (Process{}).Successor(os.Args[0], nil, as(knows, ""), []byte("the values"), door); err != nil {
		t.Fatal(err)
	}
	wrote(knows, "the values and a caller, error <nil>")
	seen := filepath.Join(dir, "seen")
	if door, err = ln.(*net.TCPListener).File(); err != nil {
		t.Fatal(err)
	}
	if err := (Process{}).Successor(os.Args[0], nil, as(seen, asOld), []byte("the values"), door); err != nil {
		t.Fatal(err)
	}
	wrote(seen, "start true\nstart false\n")
	if _, err := door.Stat(); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Errorf("the socket is still open for the old build: %v", err)
	}
}
