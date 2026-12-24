package index

// This file holds what a query makes of the whole index on its first use and keeps: a change of an item that no query
// follows costs nothing here (Q21.e). Each part has its own lock, as the queries run under the read lock of the index.

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"sync"

	"se/internal/items"
)

// made is a value of the whole index, kept for one generation of it.
type made[T any] struct {
	mu  sync.Mutex
	gen uint64 // of val; 0: there is none yet
	val T
}

// of gives the value of the generation gen: the kept one, else what compute gives. The caller holds the read lock of the index.
func (m *made[T]) of(gen uint64, compute func() T) T {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.gen != gen {
		m.val, m.gen = compute(), gen
	}
	return m.val
}

// sorted gives the paths of the index in order. The caller holds the read lock.
func (x *Index) sorted() []string {
	return x.paths.of(x.gen, func() []string { return slices.Sorted(maps.Keys(x.entries)) })
}

// backlinks gives the reverse map of the links (IT1.4, Q21.b): for each item, the links that reach it, sorted by the item they
// come from, then by target. A link to no item is in no list. The links from an item stand in its entry. The caller holds
// the read lock.
func (x *Index) backlinks() map[string][]Link {
	return x.back.of(x.gen, func() map[string][]Link {
		back := make(map[string][]Link, len(x.entries))
		for _, p := range x.sorted() {
			for _, t := range slices.Sorted(slices.Values(x.entries[p].Links)) {
				if to := x.resolve(t); to != "" {
					back[to] = append(back[to], Link{From: p, Target: t, To: to})
				}
			}
		}
		return back
	})
}

// lower gives the lower-case text of e: its id, its fields and its body. It is kept until e leaves the index (drop).
// The caller holds the read lock.
func (x *Index) lower(e *items.Entry) string {
	x.textsMu.Lock()
	defer x.textsMu.Unlock()
	t, ok := x.texts[e]
	if !ok {
		f, _ := json.Marshal(e.Fields)
		t = strings.ToLower(e.ID + "\n" + string(f) + "\n" + e.Body)
		x.texts[e] = t
	}
	return t
}
