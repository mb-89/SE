package items

// This file is the link index (IT1.4, Q21.b): the links to and from an item, from memory. The links from an item
// stand in its entry (IT1.1). The links to it are a reverse map, built in derive from the path each link reaches,
// so every change of the index (a start, a reconcile, a put, an update) keeps it right.

import (
	"maps"
	"slices"
	"strings"
)

// deriveLinks builds the reverse map of the links: for each item, the links that reach it, sorted by the item
// they come from, then by target. A link to no item is in no list (Broken gives it). It runs in derive, under the
// write lock, after the lookups that resolve reads.
func (x *Index) deriveLinks() {
	x.back = make(map[string][]Link, len(x.entries))
	for _, p := range slices.Sorted(maps.Keys(x.entries)) {
		for _, t := range x.entries[p].Links {
			if to := x.resolve(t); to != "" {
				x.back[to] = append(x.back[to], Link{From: p, Target: t, To: to})
			}
		}
	}
	for _, ls := range x.back {
		slices.SortStableFunc(ls, func(a, b Link) int {
			if c := strings.Compare(a.From, b.From); c != 0 {
				return c
			}
			return strings.Compare(a.Target, b.Target)
		})
	}
}

// Backlinks gives the links that reach the item at path: a copy, sorted by the item they come from, then by
// target. A link stands once per place in the text, so two links from one item give two.
func (x *Index) Backlinks(p string) []Link {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return slices.Clone(x.back[p])
}

// Linked gives the links from the item at path (Links) and the links to it (Backlinks).
func (x *Index) Linked(p string) (from, to []Link) {
	return x.Links(p), x.Backlinks(p)
}
