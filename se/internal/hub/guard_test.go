package hub

import (
	"errors"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
)

// A session keeps its hub: a long-lived program of the session (se mcp) starts the hub again when the hub and its module
// host are gone, for then no hook can. It leaves a moment to the module host, or to a hub that hands over, and does not
// start a hub again and again that does not stay.
func TestTheGuardStartsAHubThatIsGone(t *testing.T) {
	f, c := localMachine(t)
	var whys []string
	may := true
	g := Guard{Machine: f, Clock: c, Program: func() string { return "100 1" }, Again: func(why string) (Machine, bool) { whys = append(whys, why); return f, may }}
	defer g.close()
	look := func(what string, wait time.Duration, starts int) {
		t.Helper()
		for end := c.Now().Add(wait); c.Now().Before(end); c.Advance(guardPause) {
			g.look()
		}
		if f.Spawns() != starts {
			t.Errorf("%s: %d starts of a hub in all; want %d", what, f.Spawns(), starts)
		}
	}
	look("the hook of the session's start starts it", guardGrace, 0)
	look("nobody started it", 2*guardPause, 1)
	look("it stands", time.Hour, 1)
	f.Kill()
	look("the module host may start it", guardGrace, 1)
	if err := f.Spawn(); err != nil { // it did
		t.Fatal(err)
	}
	look("another program started it", time.Hour, 2)
	f.Kill()
	look("nobody did", guardGrace+2*guardPause, 3)
	f.Silent = true
	f.Kill()
	look("a hub that does not come", guardGrace+4*guardPause, 4)
	look("the next try comes later", guardAgain/2, 4)
	f.Silent = false
	look("and starts it", guardAgain, 5)
	f.Kill()
	may = false
	look("too many starts within a minute", time.Minute, 5)
	if len(whys) < 4 || whys[0] == "" {
		t.Errorf("the reasons %q; want one for each start", whys)
	}
}

// A hub that takes no answer holds its lock, so another one would not start.
func TestTheGuardLeavesAHubThatHangs(t *testing.T) {
	f, c := localMachine(t)
	if err := f.Spawn(); err != nil {
		t.Fatal(err)
	}
	g := Guard{Machine: f, Clock: c, Program: func() string { return "100 1" }, Again: func(string) (Machine, bool) { return f, true }}
	g.look()
	g.conn = hung{g.conn}
	for range 100 {
		g.look()
		c.Advance(guardPause)
	}
	if f.Spawns() != 1 {
		t.Errorf("%d starts; want the one hub", f.Spawns())
	}
}

// hung is a connection to a hub that hangs.
type hung struct{ Conn }

func (hung) Flush() error { return errors.New("nats: timeout") }

// steps is a clock whose waits pass at once; each one calls tick after it, and has no end when tick says false.
type steps struct {
	*clock.Fake
	tick func() bool
}

func (s steps) After(d time.Duration) <-chan time.Time {
	s.Advance(d)
	if !s.tick() {
		return nil
	}
	return s.Fake.After(0)
}

// starter is a machine whose program file starts only when it is whole.
type starter struct {
	*Local
	whole func() bool
	tries *int
}

func (s starter) Spawn() error {
	*s.tries++
	if !s.whole() {
		return errors.New("exec format error")
	}
	return s.Local.Spawn()
}

// A hub that left for a program file that did not start goes on until the next one stands, however long the install takes:
// soon after the file is whole, and with few starts of a file that stays broken. It ends when SE is removed or a person
// ends it.
func TestALeavingHubBringsTheNextOne(t *testing.T) {
	const minute = time.Minute
	wholeAt := func(at time.Duration, before string) func(time.Duration) string {
		return func(now time.Duration) string {
			if now >= at {
				return "whole"
			}
			return before
		}
	}
	for _, x := range []struct {
		what   string
		file   func(now time.Duration) string // away while an install puts it there, "" when SE is removed
		stops  time.Duration                  // when a person ends it; 0: never
		stands time.Duration                  // when another program starts a hub; 0: never
		brings bool
		within time.Duration // of the last event
		tries  int           // the most starts
	}{
		{"whole before the first look", wholeAt(0, ""), 0, 0, true, 2 * guardPause, 1},
		{"whole after ten minutes", wholeAt(10*minute, "part"), 0, 0, true, 10*minute + 2*guardPause, 51},
		{"away for ten minutes", wholeAt(10*minute, away), 0, 0, true, 10*minute + 2*guardPause, 1},
		{"the same file, which a scanner holds", func(now time.Duration) string { return "part" }, 0, 0, true, minute + guardGrace + guardPause, 6},
		{"removed", func(now time.Duration) string { return map[bool]string{true: "part"}[now < 9*time.Second] }, 0, 0, false, 9*time.Second + 3*guardPause, 0},
		{"a person ends it", wholeAt(10*minute, "part"), 5 * time.Second, 0, false, 5*time.Second + guardPause, 0},
		{"another program starts a hub", wholeAt(10*minute, "part"), 0, 7 * time.Second, true, 7*time.Second + guardPause, 0},
	} {
		f, c := localMachine(t)
		begin, tries, done := c.Now(), 0, make(chan struct{})
		now := func() time.Duration { return c.Now().Sub(begin) }
		stood := false
		tick := func() bool {
			if x.stops > 0 && now() >= x.stops {
				close(done)
				return false
			}
			if x.stands > 0 && now() >= x.stands && !stood {
				stood = true
				if err := f.Spawn(); err != nil {
					t.Fatal(err)
				}
			}
			if now() > time.Hour {
				t.Fatalf("%s: it goes on for ever", x.what)
			}
			return true
		}
		m := starter{Local: f, tries: &tries, whole: func() bool {
			return x.file(now()) == "whole" || x.what == "the same file, which a scanner holds" && now() > minute
		}}
		g := Guard{Machine: m, Clock: steps{c, tick}, Again: func(string) (Machine, bool) { return m, true },
			Program: func() string { return strings.TrimPrefix(x.file(now()), away) },
			Gone:    func() bool { return x.file(now()) != away }}
		if brings := g.Bring("part", done); brings != x.brings || now() > x.within+100*time.Millisecond || tries > x.tries {
			t.Errorf("%s: %v after %v with %d starts; want %v within %v with %d at most", x.what, brings, now(), tries, x.brings, x.within, x.tries)
		}
	}
}

// While a hub stands, the guard waits for the end of its connection: it asks no clock, and nothing of the hub.
func TestTheGuardWaitsForTheEndOfTheConnection(t *testing.T) {
	f, c := localMachine(t)
	if err := f.Spawn(); err != nil {
		t.Fatal(err)
	}
	asked := asking{c, make(chan struct{}, 9)}
	g := Guard{Machine: f, Clock: asked, Program: func() string { return "100 1" }, Again: func(string) (Machine, bool) { return f, true }}
	g.look()
	waits, over := make(chan struct{}, 9), make(chan struct{})
	g.conn = telling{g.conn, waits, over}
	done, end := make(chan struct{}), make(chan struct{})
	go func() { defer close(end); g.Run(done) }()
	select {
	case <-waits:
	case <-asked.after:
		t.Error("the guard waits for the clock while the hub stands")
	}
	close(over)
	f.Kill() // its next connection ends too, and then the guard waits by the clock
	<-asked.after
	close(done)
	<-end
}

// asking is a clock that tells each After.
type asking struct {
	*clock.Fake
	after chan struct{}
}

func (a asking) After(d time.Duration) <-chan time.Time {
	a.after <- struct{}{}
	return a.Fake.After(d)
}

// telling is a connection that tells its end, and refuses each use after it.
type telling struct {
	Conn
	waits, over chan struct{}
}

func (c telling) Ended() <-chan struct{} { c.waits <- struct{}{}; return c.over }

func (telling) Flush() error { return ErrClosed }
