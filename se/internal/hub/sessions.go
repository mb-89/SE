package hub

import (
	"sync"
	"time"
)

// sessionStale is how long a session counts as open after its last hook with no SessionEnd: a crashed session must
// not keep the hub up for ever (HUB1.11).
const sessionStale = 12 * time.Hour

// openSessions are the agent sessions the hook route saw start and not end, with the time of each one's last hook
// (HUB1.11). While one is open, the hub does not stop idle, so the sentinel checks every tool call of the session.
type openSessions struct {
	mu   sync.Mutex
	last map[string]time.Time
}

// mark records a hook of the session id at now: open for any hook, closed for its SessionEnd.
func (s *openSessions) mark(id string, open bool, now time.Time) {
	if id == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !open {
		delete(s.last, id)
		return
	}
	if s.last == nil {
		s.last = map[string]time.Time{}
	}
	s.last[id] = now
}

// any says whether a session is open at now; it drops the sessions whose last hook is older than sessionStale.
func (s *openSessions) any(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, at := range s.last {
		if now.Sub(at) > sessionStale {
			delete(s.last, id)
		}
	}
	return len(s.last) > 0
}

// hold keeps the idle watch at now while a session is open: the idle time counts from the last session's end.
func (w *idleWatch) hold(now time.Time, s *openSessions) {
	if s.any(now) {
		w.last = now
	}
}
