package index

// This file holds what a query makes of the whole index on its first use and keeps: a change of an item that no query
// follows costs nothing here.

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

// kept is a derived value and the generation of the index it was computed at.
type kept struct {
	gen uint64
	val any
}

// derived gives the value that compute makes of the index, once for each generation (Q21.e). The caller holds the read lock, so
// compute takes none, and it asks for no other derived value: that waits for this one.
func derived[T any](x *Index, key string, compute func() T) T {
	x.making.Lock()
	defer x.making.Unlock()
	k, ok := x.states[key]
	if !ok || k.gen != x.gen {
		k = kept{x.gen, compute()}
		x.states[key] = k
	}
	return k.val.(T)
}

// sorted gives the paths of the index in order. The caller holds the read lock.
func (x *Index) sorted() []string {
	return derived(x, "paths", func() []string { return slices.Sorted(maps.Keys(x.entries)) })
}

// backlinks gives the links to each item (IT1.4, Q21.b), by the path that a link reaches, sorted by the item they come from, then
// by target. A link to no item is in no list. The caller holds the read lock.
func (x *Index) backlinks() map[string][]Link {
	ps := x.sorted()
	return derived(x, "backlinks", func() map[string][]Link {
		back := make(map[string][]Link, len(ps))
		for _, p := range ps {
			for _, t := range x.entries[p].Links {
				if to := x.resolve(t); to != "" {
					back[to] = append(back[to], Link{From: p, Target: t, To: to})
				}
			}
		}
		for _, ls := range back {
			slices.SortStableFunc(ls, func(a, b Link) int { return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.Target, b.Target)) })
		}
		return back
	})
}

// lower gives the lower-case text of e: its id, its fields and its body. It is kept until e leaves the index (drop). The caller
// holds the read lock.
func (x *Index) lower(e *Entry) string {
	if t, ok := x.texts.Load(e); ok {
		return t.(string)
	}
	f, _ := json.Marshal(e.Fields)
	t := strings.ToLower(e.ID + "\n" + string(f) + "\n" + e.Body)
	x.texts.Store(e, t)
	return t
}
