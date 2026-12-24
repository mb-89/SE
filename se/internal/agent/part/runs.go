package part

import (
	"path/filepath"
	"sync"
)

// runs counts the starts of the parts in each workspace, by its top folder. What was read of a workspace holds for one run: the hub closes the
// workspace of a folder that is gone, and opens another one when the folder comes back.
type runs struct {
	mu sync.Mutex
	n  map[string]int // 0 or less: no part runs there now
}

// starts notes a run of top, and gives its end.
func (r *runs) starts(top string) (stop func()) {
	top = filepath.ToSlash(top)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.n == nil {
		r.n = map[string]int{}
	}
	now := max(r.n[top], -r.n[top]) + 1
	r.n[top] = now
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.n[top] == now {
			r.n[top] = -now
		}
	}
}

// of gives the run of top that goes on; 0 for none.
func (r *runs) of(top string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return max(r.n[filepath.ToSlash(top)], 0)
}
