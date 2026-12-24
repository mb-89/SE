package items

// This file is the link index (IT1.4, Q21.b): the links to and from an item, from memory. The links from an item
// stand in its entry (IT1.1). The links to it are a reverse map, built from the path each link reaches at the first
// query after a change of the index (lazy.go).

import (
	"slices"
	"strings"
)

// reversed builds the reverse map of the links of the items at ps, which are sorted: for each item, the links that
// reach it, sorted by the item they come from, then by target. A link to no item is in no list.
func (x *Index) reversed(ps []string) map[string][]Link {
	back := make(map[string][]Link, len(ps))
	for _, p := range ps {
		for _, t := range x.entries[p].Links {
			if to := x.resolve(t); to != "" {
				back[to] = append(back[to], Link{From: p, Target: t, To: to})
			}
		}
	}
	for _, ls := range back {
		slices.SortStableFunc(ls, func(a, b Link) int {
			if c := strings.Compare(a.From, b.From); c != 0 {
				return c
			}
			return strings.Compare(a.Target, b.Target)
		})
	}
	return back
}
