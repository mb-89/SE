package part

import (
	"slices"
	"sync"
)

// workedMost is how many sessions the daemon remembers: those that changed their repository last.
const workedMost = 100

// worked remembers the repository in which each session worked last. It is in the daemon only: after a restart a call that
// needs it asks.
type worked struct {
	mu   sync.Mutex
	tops []chatTop // the one that changed last stands last
}

type chatTop struct{ chat, top string }

// Take says that the session chat works in the repository at top now.
func (w *worked) Take(chat, top string) {
	if w.Last(chat) == top {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.tops = append(slices.DeleteFunc(w.tops, func(t chatTop) bool { return t.chat == chat }), chatTop{chat, top})
	w.tops = w.tops[max(0, len(w.tops)-workedMost):]
}

// Last gives the repository in which the session chat worked last; "" when nobody knows.
func (w *worked) Last(chat string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, t := range w.tops {
		if t.chat == chat {
			return t.top
		}
	}
	return ""
}
