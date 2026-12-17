package osdoor

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// holderEnv makes the test binary hold a lock in a process of its own (TestTryLock).
const holderEnv = "SE_OSDOOR_TEST_HOLD"

// TryLock takes a free lock at once, says held for a lock that another holder has, and the lock is free again
// once its holder unlocks or ends (HUB1.4 S2). The real door is checked across two processes.
func TestTryLock(t *testing.T) {
	if p := os.Getenv(holderEnv); p != "" { // the holder: take the lock, say so, wait for the end of stdin
		if _, held, err := (Real{}).TryLock(p); held || err != nil {
			os.Exit(2)
		}
		os.Stdout.WriteString("held\n")
		b := make([]byte, 1)
		_, _ = os.Stdin.Read(b)
		os.Exit(0)
	}
	f := NewFake("linux")
	unlock, held, err := f.TryLock("/run/a.lock")
	if held || err != nil {
		t.Fatalf("fake first: %v %v", held, err)
	}
	if _, held, _ := f.TryLock("/run/a.lock"); !held {
		t.Error("fake second: not held")
	}
	unlock()
	if _, held, _ := f.TryLock("/run/a.lock"); held {
		t.Error("fake after unlock: held")
	}
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	p := filepath.Join(t.TempDir(), "a.lock")
	holder := exec.Command(os.Args[0], "-test.run=^TestTryLock$")
	holder.Env = append(os.Environ(), holderEnv+"="+p)
	in, _ := holder.StdinPipe()
	out, _ := holder.StdoutPipe()
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 5)
	if _, err := out.Read(b); err != nil || string(b) != "held\n" {
		t.Fatalf("the holder: %q %v", b, err)
	}
	if _, held, err := (Real{}).TryLock(p); !held || err != nil {
		t.Errorf("real while another process holds it: held %v, %v; want held", held, err)
	}
	in.Close()
	_ = holder.Wait()
	unlock, held, err = Real{}.TryLock(p)
	if held || err != nil {
		t.Fatalf("real after the holder ended: held %v, %v", held, err)
	}
	unlock()
}
