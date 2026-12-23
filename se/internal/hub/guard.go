package hub

import (
	"errors"
	"sync"
	"time"

	sio "se/internal/io"
)

// Guard keeps a hub on the machine while a session is open. The hub and its module host start each other again, but when
// both end at once, nothing is left that starts one: a hook is a post to the hub. So the program of a session that stays,
// its MCP server, watches the hub. It holds one connection and starts nothing while the hub stands. A hub that left its
// place and could not start the next one is a guard too (Bring): a session may have no MCP server.
type Guard struct {
	Machine Machine
	Clock   sio.Clock
	// Again gives the machine whose Spawn starts a hub that tells why it started. false: not now (AgainEnv).
	Again func(why string) (Machine, bool)
	// Program and Gone are the ones of Doors. An install may take minutes to make the program file whole.
	Program func() string
	Gone    func() bool

	mu     sync.Mutex // guards what follows
	conn   Conn
	hub    Build     // of the hub that stood last; none when it was to make place
	gone   time.Time // since when no hub answers; zero: one did at the last look
	last   string    // the stamp of the program file at the last look
	failed string    // the stamp of the program file that did not start; "": none
}

// The times of the guard.
const (
	guardPause = 2 * time.Second // between two looks while no hub stands
	guardGrace = claimStale      // the module host, a handover or the hook of a session's start may bring the hub first
	guardAgain = time.Minute     // after a hub that did not come
	guardNow   = 3 * time.Second // how long Now waits for the hub after one that left
)

// Now gives the build of the hub that stands: none when no hub does. While the guard is connected it asks nobody. After a
// hub that left it waits a moment for the next one.
func (g *Guard) Now() Build {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.stands() {
		return g.hub
	}
	had := g.hub.Stamp != ""
	for end := g.Clock.Now().Add(guardNow); ; g.Clock.Sleep(10 * poll) {
		if g.look(); g.conn != nil {
			return g.hub
		}
		if !had || !g.Clock.Now().Before(end) {
			g.hub = Build{}
			return g.hub
		}
	}
}

// stands says whether the connection still holds, as far as it tells.
func (g *Guard) stands() bool {
	ended := g.told()
	if ended == nil { // the connection does not tell
		return g.conn != nil && !errors.Is(g.conn.Flush(), ErrClosed)
	}
	select {
	case <-ended:
		return false
	default:
		return true
	}
}

// Run looks after the hub until done closes.
func (g *Guard) Run(done <-chan struct{}) {
	defer g.close()
	for {
		var pause <-chan time.Time
		ended := g.ended()
		if ended == nil {
			pause = g.Clock.After(guardPause)
		}
		select {
		case <-done:
			return
		case <-ended:
		case <-pause:
		}
		g.mu.Lock()
		g.look()
		g.mu.Unlock()
	}
}

// ended closes when the connection to the hub ends; nil when there is none, or when it does not tell. While a hub stands,
// the guard then wakes neither itself nor the hub.
func (g *Guard) ended() <-chan struct{} {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.told()
}

// told is ended for a caller that holds the lock.
func (g *Guard) told() <-chan struct{} {
	if c, ok := g.conn.(interface{ Ended() <-chan struct{} }); ok {
		return c.Ended()
	}
	return nil
}

// Bring goes on until a hub stands: true. false: a person ended this program (done) or removed SE. failed is the stamp of
// the program file that did not start.
func (g *Guard) Bring(failed string, done <-chan struct{}) bool {
	defer g.close()
	if failed == "" { // there was no file: the next one is another one
		failed = putting
	}
	g.failed, g.gone = failed, g.Clock.Now()
	for removed := 0; removed < 2; {
		select {
		case <-done:
			return false
		case <-g.Clock.After(guardPause):
		}
		g.mu.Lock()
		g.look()
		stands := g.conn != nil
		g.mu.Unlock()
		if stands {
			return true
		}
		if removed++; g.Program() != "" || !g.Gone() {
			removed = 0
		}
	}
	return false
}

func (g *Guard) close() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.drop()
}

func (g *Guard) drop() {
	if g.conn != nil {
		g.conn.Close()
		g.conn = nil
	}
}

// look starts a hub when none answers since guardGrace, or at once when the program file did not start and is another one
// now, the same at two looks. With no program file it starts nothing. A hub that hangs holds its lock, so another one
// could not start.
func (g *Guard) look() {
	if g.conn != nil {
		if !errors.Is(g.conn.Flush(), ErrClosed) {
			return
		}
		g.drop()
	}
	st, err := g.Machine.Standing()
	if conn, err := dialIf(g.Machine, st, err, st.Admin); err == nil {
		if g.failed == "" && g.Machine.Meets(st.Build) == Older { // else it only waits for a hub (Bring)
			_ = askPlace(conn, g.Machine.Mine())
			st.Build = Build{} // the next hub counts
		}
		g.conn, g.hub, g.gone, g.failed = conn, st.Build, time.Time{}, ""
		return
	}
	now, file := g.Clock.Now(), g.Program()
	another := g.failed != "" && file != g.failed && file == g.last
	g.last = file
	if g.gone.IsZero() {
		g.gone = now
	}
	if file == "" || !another && now.Sub(g.gone) < guardGrace {
		return
	}
	m, may := g.Again("none ran while a session was open")
	if !may {
		return
	}
	if st, g.conn, err = ensure(m, g.Clock, time.Time{}); err != nil {
		g.conn, g.gone, g.failed = nil, now, file
		if g.Clock.Now().Sub(now) >= startWait { // else the system did not start the file, which costs nothing
			g.gone = now.Add(guardAgain)
		}
		return
	}
	g.hub, g.gone, g.failed = st.Build, time.Time{}, ""
}
