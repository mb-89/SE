package hub

import (
	"errors"
	"time"

	sio "se/internal/io"
)

// Guard keeps a hub on the machine while a session is open. The hub and its module host start each other again, but when
// both end at once, nothing is left that starts one: a hook is a post to the hub. So the program of a session that stays,
// its MCP server, watches the hub. It holds one connection and starts nothing while the hub stands.
type Guard struct {
	Machine Machine
	Clock   sio.Clock
	// Again gives the machine whose Spawn starts a hub that tells why it started. false: not now (AgainEnv).
	Again func(why string) (Machine, bool)

	conn Conn
	gone time.Time // since when no hub answers; zero: one did at the last look
}

// The times of the guard.
const (
	guardPause = 2 * time.Second // between two looks
	guardGrace = claimStale      // the module host, a handover or the hook of a session's start may bring the hub first
	guardAgain = time.Minute     // after a hub that did not come
)

// Run looks after the hub until done closes.
func (g *Guard) Run(done <-chan struct{}) {
	defer g.close()
	for {
		select {
		case <-done:
			return
		case <-g.Clock.After(guardPause):
			g.look()
		}
	}
}

func (g *Guard) close() {
	if g.conn != nil {
		g.conn.Close()
		g.conn = nil
	}
}

// look starts a hub when none answers since guardGrace. A hub that hangs holds its lock, so another one could not start.
func (g *Guard) look() {
	if g.conn != nil {
		if !errors.Is(g.conn.Flush(), ErrClosed) {
			return
		}
		g.close()
	}
	st, err := g.Machine.Standing()
	if conn, err := dialIf(g.Machine, st, err, st.Admin); err == nil {
		g.conn, g.gone = conn, time.Time{}
		return
	}
	now := g.Clock.Now()
	if g.gone.IsZero() {
		g.gone = now
	}
	if now.Sub(g.gone) < guardGrace {
		return
	}
	m, may := g.Again("none ran while a session was open")
	if !may {
		return
	}
	if _, g.conn, err = ensure(m, g.Clock); err != nil {
		g.conn, g.gone = nil, now.Add(guardAgain)
		return
	}
	g.gone = time.Time{}
}
