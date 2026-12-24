package index

// This file holds what a query makes of the whole index on its first use and keeps: a change of an item that no query
// follows costs nothing here. Each part has its own lock, as the queries run under the read lock of the index.

import (
	"encoding/json"
	"maps"
	"se/internal/items"
	"slices"
	"strings"
	"sync"
)

// lazy is what the queries made of the index.
type lazy struct {
	mu      sync.Mutex
	paths   []string // the paths in order, of generation pathsOf
	pathsOf uint64
	back    map[string][]Link // path to the links that reach it (links.go), of generation backOf
	backOf  uint64
	texts   map[*items.Entry]string // the lower-case text of an entry, which a search reads
	textsOf uint64                  // the generation at which texts lost the entries that are gone
}

// sorted gives the paths of the index in order. The caller holds the read lock.
func (x *Index) sorted() []string {
	x.lazy.mu.Lock()
	defer x.lazy.mu.Unlock()
	if x.lazy.paths == nil || x.lazy.pathsOf != x.gen {
		x.lazy.paths, x.lazy.pathsOf = slices.Sorted(maps.Keys(x.entries)), x.gen
	}
	return x.lazy.paths
}

// backlinks gives the reverse map of the links. The caller holds the read lock.
func (x *Index) backlinks() map[string][]Link {
	ps := x.sorted()
	x.lazy.mu.Lock()
	defer x.lazy.mu.Unlock()
	if x.lazy.back == nil || x.lazy.backOf != x.gen {
		x.lazy.back, x.lazy.backOf = x.reversed(ps), x.gen
	}
	return x.lazy.back
}

// lower gives the lower-case text of e: its id, its fields and its body. The caller holds the read lock.
func (x *Index) lower(e *items.Entry) string {
	x.lazy.mu.Lock()
	defer x.lazy.mu.Unlock()
	if x.lazy.textsOf != x.gen {
		maps.DeleteFunc(x.lazy.texts, func(e *items.Entry, _ string) bool { return x.entries[e.Path] != e })
		x.lazy.textsOf = x.gen
	}
	t, ok := x.lazy.texts[e]
	if !ok {
		f, _ := json.Marshal(e.Fields)
		t = strings.ToLower(e.ID + "\n" + string(f) + "\n" + e.Body)
		if x.lazy.texts == nil {
			x.lazy.texts = map[*items.Entry]string{}
		}
		x.lazy.texts[e] = t
	}
	return t
}
