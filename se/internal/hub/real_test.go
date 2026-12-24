package hub

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
)

// starterEnv makes the test binary act as a short se call that starts the hub and ends (TestRealHubOutlivesItsStarter).
const starterEnv = "SE_HUB_TEST_STARTER"

func TestRealHubOutlivesItsStarter(t *testing.T) {
	if os.Getenv(starterEnv) == "1" { // the starter: start the hub, print the token, end
		r := Real{Dir: os.Getenv(DirEnv), Exe: os.Args[0], Env: append(os.Environ(), starterEnv+"=0", daemonEnv+"=1"),
			Doors: realDoors()}
		conn, token, err := Start(r, clock.Real{}, "ws-one")
		if err != nil {
			t.Fatal(err)
		}
		conn.Close()
		os.Stdout.WriteString("token " + token + "\n")
		return
	}
	x := realMachine(t)
	r := x.m.(Real)
	starter := exec.Command(os.Args[0], "-test.run=^TestRealHubOutlivesItsStarter$")
	starter.Env = append(os.Environ(), starterEnv+"=1", DirEnv+"="+r.Dir)
	out, err := starter.Output()
	if err != nil {
		t.Fatalf("the starter: %v\n%s", err, out)
	}
	var token string
	for sc := bufio.NewScanner(strings.NewReader(string(out))); sc.Scan(); {
		if f := strings.Fields(sc.Text()); len(f) == 2 && f[0] == "token" {
			token = f[1]
		}
	}
	if token == "" {
		t.Fatalf("the starter gave no token:\n%s", out)
	}
	conn, err := Join(r, x.c, map[string]string{TokenEnv: token}, time.Time{})
	if err != nil {
		t.Fatalf("Join after the starter ended: %v", err)
	}
	defer conn.Close()
	if err := conn.Flush(); err != nil {
		t.Fatal(err)
	}
}

func TestRealIdleStop(t *testing.T) {
	x := realMachine(t, idleEnv+"=300ms")
	conn, _, err := Start(x.m, x.c, "ws-one")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	time.Sleep(600 * time.Millisecond)
	if _, err := x.m.Standing(); err != nil {
		t.Fatalf("the hub stopped while a client was connected: %v", err)
	}
	conn.Close()
	end := time.Now().Add(3 * time.Second)
	for {
		if _, err := x.m.Standing(); err != nil {
			return // stopped, and the standing file is gone
		}
		if time.Now().After(end) {
			t.Fatal("the idle hub still stands 3 s after its last client left")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestRealClaimIsExclusive(t *testing.T) {
	x := realMachine(t)
	r := x.m.(Real)
	c := clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	r.Clock = c
	ok, err := r.Claim()
	if !ok || err != nil {
		t.Fatalf("first claim: %v, %v", ok, err)
	}
	if ok, err := r.Claim(); ok || err != nil {
		t.Errorf("second claim: %v, %v; want held", ok, err)
	}
	c.Advance(claimStale + time.Second)
	if ok, err := r.Claim(); !ok || err != nil {
		t.Errorf("a stale claim: %v, %v; want taken", ok, err)
	}
	r.Clock = clock.NewFake(c.Now().Add(-time.Hour)) // the clock of the machine was wrong, and is right now
	if ok, err := r.Claim(); !ok || err != nil {
		t.Errorf("a claim of an hour from now: %v, %v; want taken", ok, err)
	}
	r.Release()
	if _, err := os.Stat(filepath.Join(r.Dir, "hub.starting")); !os.IsNotExist(err) {
		t.Errorf("the claim stays after its release: %v", err)
	}
}
