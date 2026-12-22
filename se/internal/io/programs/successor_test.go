package programs

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// takerEnv makes the test binary act as a new build that takes over: it writes what it got to the file of this name.
const takerEnv = "SE_TEST_TAKER"

// taker is the main of the new build.
func taker() {
	if to := os.Getenv(takerEnv); to != "" {
		left, door, ok := Process{}.Left()
		if ok && door != nil {
			if ln, err := net.FileListener(door); err == nil {
				left = append(left, " on "+ln.Addr().String()...)
			}
		}
		_ = os.WriteFile(to, left, 0o600)
		os.Exit(0)
	}
}

// A program that knows the handover gets the values and the socket. One that does not, an older build, is started
// anew with neither: it takes its port itself.
func TestASuccessorGetsWhatItKnows(t *testing.T) {
	if !passesHandles {
		t.Skip("a program of this system passes no handles")
	}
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
	knows := filepath.Join(dir, "knows")
	if err := (Process{}).Successor(os.Args[0], nil, append(os.Environ(), takerEnv+"="+knows), []byte("the values"), door); err != nil {
		t.Fatal(err)
	}
	wrote(knows, "the values on "+ln.Addr().String())
	old, seen := filepath.Join(dir, "old"), filepath.Join(dir, "seen")
	script := "#!/bin/sh\necho \"start $" + successorEnv + "\" >> " + seen + "\n[ -z \"$" + successorEnv + "\" ] || exec sleep 60\n"
	if err := os.WriteFile(old, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if door, err = ln.(*net.TCPListener).File(); err != nil {
		t.Fatal(err)
	}
	if err := (Process{}).Successor(old, nil, os.Environ(), []byte("the values"), door); err != nil {
		t.Fatal(err)
	}
	wrote(seen, "start door,word\nstart \n")
	if _, err := door.Stat(); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Errorf("the socket is still open for the old build: %v", err)
	}
}
