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
	"se/internal/log"
	"se/internal/msg"
)

// bus joins the hub that runs, as a client that starts none, and gives its contracts too; nil when no hub answers.
func (r *faultRig) bus() (*hub.Bus, hub.Contracts) {
	c, err := hub.Embedded()
	if err != nil {
		r.t.Fatal(err)
	}
	m := r.hub
	m.Doors.Process, m.Doors.Lock, m.Exe = programs.Process{}, osdoor.Real{}.TryLock, "/no/such/program"
	b, err := hub.Open(m, clock.Real{}, hub.Workspace(r.proj), c, hub.Options{Wait: time.Second})
	if err != nil {
		return nil, c
	}
	return b, c
}

// values gives how each value of the wiring stands in the hub that runs: true when its writer wrote it. It asks as
// no client that names a folder, so the hub opens no workspace for it.
func (r *faultRig) values() map[string]bool {
	b, c := r.bus()
	if b == nil {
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
// is derived from files, Git, GitHub or the harness, and its writer derives it again.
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

// LOG1.4 (SE_REAL=1): the daemon of the built se answers log/append and log/read. Each session reads its own lines, in
// order, and they are still there after the daemon was killed and another one started.
func TestRealTheLogOutlastsTheHub(t *testing.T) {
	r := newFaultRig(t)
	ask := func(module, name string, m msg.Message) []msg.Message {
		t.Helper()
		b, _ := r.bus()
		if b == nil {
			t.Fatal("no hub answers")
		}
		defer b.Close()
		p, err := b.Port(module)
		if err != nil {
			t.Fatal(err)
		}
		ms, err := p.Call(name, m)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return ms
	}
	add := func(session, text string) {
		t.Helper()
		ask("process", log.Name, &msg.Log{Type: "log", V: msg.Version("log"), Kind: "operation", Session: session, Text: text})
	}
	add("s-1", "one")
	add("s-2", "other")
	add("s-1", "two")
	old := r.pid()
	kill(t, old)
	r.run("status")
	r.until("another daemon runs", 10*time.Second, func() bool { p := r.pid(); return p != 0 && p != old })
	add("s-1", "three")
	for session, want := range map[string]string{"s-1": "one, two, three", "s-2": "other"} {
		var got []string
		for _, m := range ask("learn", log.ReadName, &msg.Request{Type: "request", V: msg.Version("request"), Kind: log.ReadName,
			Args: map[string]any{"session": session}, Actor: "agent", Session: session}) {
			got = append(got, m.(*msg.Log).Text)
		}
		if strings.Join(got, ", ") != want {
			t.Errorf("the log of %s: %q; want %q", session, got, want)
		}
	}
}
