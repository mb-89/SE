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
	mu    sync.Mutex
	tops  map[string]string // by session
	order []string          // the one that changed last stands last
}

// Take says that the session chat works in the repository at top now.
func (w *worked) Take(chat, top string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.tops[chat] == top {
		return
	}
	if w.tops == nil {
		w.tops = map[string]string{}
	}
	w.tops[chat] = top
	w.order = append(slices.DeleteFunc(w.order, func(c string) bool { return c == chat }), chat)
	if len(w.order) > workedMost {
		delete(w.tops, w.order[0])
		w.order = w.order[1:]
	}
}

// Last gives the repository in which the session chat worked last; "" when nobody knows.
func (w *worked) Last(chat string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.tops[chat]
}
