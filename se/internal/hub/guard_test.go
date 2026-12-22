package hub

import (
	"errors"
	"testing"
	"time"
)

// A session keeps its hub: a long-lived program of the session (se mcp) starts the hub again when the hub and its module
// host are gone, for then no hook can. It leaves a moment to the module host, or to a hub that hands over, and does not
// start a hub again and again that does not stay.
func TestTheGuardStartsAHubThatIsGone(t *testing.T) {
	f, c := fakeMachine()
	var whys []string
	may := true
	g := Guard{Machine: f, Clock: c, Again: func(why string) (Machine, bool) { whys = append(whys, why); return f, may }}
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
	f, c := fakeMachine()
	if err := f.Spawn(); err != nil {
		t.Fatal(err)
	}
	g := Guard{Machine: f, Clock: c, Again: func(string) (Machine, bool) { return f, true }}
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
