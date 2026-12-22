package main

import (
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/testkit/shipped"
)

// values gives how each value of the wiring stands in the hub that runs: true when its writer wrote it. It asks as
// no client that names a folder, so the hub opens no workspace for it.
func (r *faultRig) values() map[string]bool {
	c, err := hub.NewContracts(shipped.FS(), "/m")
	if err != nil {
		r.t.Fatal(err)
	}
	m := r.hub
	m.Doors.Process, m.Doors.Lock, m.Exe = programs.Process{}, osdoor.Real{}.TryLock, "/no/such/program"
	b, err := hub.Open(m, clock.Real{}, hub.Workspace(r.proj), c, hub.Options{Wait: time.Second})
	if err != nil {
		return nil // no hub now
	}
	defer b.Close()
	names, _ := c.Checker.Names()
	out := map[string]bool{}
	var all []string
	for n, x := range names {
		switch {
		case x.Kind != msg.KindValue:
		case msg.IsFamily(n):
			all = append(all, c.Plan().Members(n)...)
		default:
			all = append(all, n)
		}
	}
	for _, n := range all {
		l, ok := c.Plan().Lead(n)
		if !ok {
			continue
		}
		p, err := b.Port(l.Instance)
		if err != nil {
			continue
		}
		if v, err := p.Read(n); err == nil {
			out[n] = v.Provided
		}
	}
	return out
}

// Every value that a running hub holds comes back after the hub was killed, with no command and no new chat: a value
// is derived from files, Git, GitHub or the harness, and its writer derives it again. On Windows a command starts the hub.
func TestRealTheValuesComeBackByThemselves(t *testing.T) {
	r := newFaultRig(t)
	r.commit()
	r.run("check", "--all")
	had := r.values()
	if !had["work/state"] || !had["findings/checks"] {
		t.Fatalf("the hub holds no work/state or no findings/checks before the kill, so nothing can come back: %v", had)
	}
	old := r.pid()
	kill(t, old)
	r.wake()
	back := map[string]int{} // the round of 100 ms in which it was back
	for round := 0; round < 700 && len(back) < count(had); round++ {
		for n, ok := range r.values() {
			if _, seen := back[n]; ok && !seen && had[n] {
				back[n] = round
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	var lines []string
	for _, n := range slices.Sorted(maps.Keys(had)) {
		switch at, ok := back[n]; {
		case ok:
			lines = append(lines, n+" "+strconv.Itoa(at))
		case had[n]:
			t.Errorf("%s does not come back", n)
		default:
			lines = append(lines, n+" -")
		}
	}
	t.Logf("back in this round of 100 ms after the kill (-: nobody wrote it before): %s", strings.Join(lines, ", "))
	if p := os.Getenv("SE_KEEP_LOG"); p != "" {
		_ = os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
	}
}

func count(m map[string]bool) (n int) {
	for _, ok := range m {
		if ok {
			n++
		}
	}
	return n
}
