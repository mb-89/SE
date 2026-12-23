package hub

import (
	"errors"
	"testing"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
)

// One program of SE hands data to another over the hub and gets its answer. A program that starts again takes it when it is
// there. The end of the program that has it ends the wait at once. No installed module takes any.
func TestAProgramHandsToAnother(t *testing.T) {
	h := newHostRig(t)
	var s forwards
	join := func(name, installed string) (module.Host, *forward) {
		t.Helper()
		var ends [2]Conn // of the hub and of the program
		for i := range ends {
			c, err := h.sup.c.Dial("SE_MOD_" + name)
			if err != nil {
				t.Fatal(err)
			}
			ends[i] = c
		}
		f, err := newForward(ends[0], Host{Workspace: func(string) (sio.Hub, bool) { return nil, false }, Touch: func() {},
			Finding: func(msg.Finding) {}, Clear: func(string) {}, Session: func(string, bool) {}}, nil, installed)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(f.close)
		s.add(name, f)
		return module.Remote(ends[1], nil), f
	}
	door, df := join("door", "")
	host, hf := join("host", "")
	join("sample", "sample")
	if err := s.hands(df, clock.Real{}); err != nil {
		t.Fatal(err)
	}
	if err := df.conn.Flush(); err != nil {
		t.Fatal(err)
	}
	type result struct {
		b   []byte
		err error
	}
	hand := func(to string, limit time.Duration) chan result {
		out := make(chan result, 1)
		go func() { b, err := door.Hand(to, []byte("a hook"), limit); out <- result{b, err} }()
		return out
	}
	early := hand("host", 5*time.Second) // nobody takes it yet
	time.Sleep(50 * time.Millisecond)
	hangs := make(chan bool)
	got := make(chan bool, 1)
	if err := host.Take(func(b []byte) []byte {
		if string(b) != "a hook" {
			t.Errorf("the program got %q", b)
		}
		select {
		case <-hangs:
			got <- true
			select {}
		default:
			return []byte("done")
		}
	}); err != nil {
		t.Fatal(err)
	}
	if r := <-early; r.err != nil || string(r.b) != "done" {
		t.Errorf("a hand to a program that starts: %q %v", r.b, r.err)
	}
	for _, to := range []string{"sample", "nobody"} {
		r := <-hand(to, time.Second)
		if x := (*msg.Refusal)(nil); !errors.As(r.err, &x) || x.ID != errid.HubModuleOther {
			t.Errorf("a hand to %s: %v; want a refusal", to, r.err)
		}
	}
	close(hangs)
	last := hand("host", time.Minute)
	<-got
	hf.reset() // its process ended
	select {
	case r := <-last:
		if r.err == nil {
			t.Errorf("a hand to a program that ended: %q", r.b)
		}
	case <-time.After(10 * time.Second): // it waits a minute for an answer
		t.Error("the end of the program does not end the wait")
	}
}
