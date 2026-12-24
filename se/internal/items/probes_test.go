package items

import (
	"cmp"
	"slices"
	"sort"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// What the tests ask of the index, the reporter and the server, and no program does.

// Broken gives every link that reaches no item, sorted by item.
func (x *Index) Broken() []Link {
	var out []Link
	for _, e := range x.All() {
		for _, l := range x.Links(e.Path) {
			if l.To == "" {
				out = append(out, l)
			}
		}
	}
	return out
}

// Search gives the paths of the items whose id, fields or body hold text, case ignored, sorted.
func (x *Index) Search(text string) []string {
	want := strings.ToLower(text)
	x.mu.RLock()
	defer x.mu.RUnlock()
	var out []string
	for p, e := range x.entries {
		if strings.Contains(x.lower(e), want) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// Link is one wiki link of an item: its target as written, and the path it reaches ("" for none).
type Link struct {
	From, Target, To string
}

// Backlinks gives the links that reach the item at path: a copy, sorted by the item they come from, then by
// target. A link stands once per place in the text, so two links from one item give two.
func (x *Index) Backlinks(p string) []Link {
	x.mu.RLock()
	defer x.mu.RUnlock()
	var out []Link
	for _, from := range slices.Compact(slices.Clone(x.now.links().back[p])) {
		for _, t := range x.entries[from].Links {
			if x.resolve(t) == p {
				out = append(out, Link{From: from, Target: t, To: p})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b Link) int {
		return cmp.Or(strings.Compare(a.From, b.From), strings.Compare(a.Target, b.Target))
	})
	return out
}

// Known gives those of ids that the project holds, and the items that share one of them.
func (x *Index) Known(ids []string) (known []string, twice map[string][]string) {
	got := x.IDs("", ids)
	return got.Known, got.Twice
}

// Hash gives the hash of the bytes of the item at path.
func (x *Index) Hash(p string) (string, bool) {
	e, ok := x.Get(p)
	return e.Hash, ok
}

// Len gives the number of items.
func (x *Index) Len() int {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return len(x.entries)
}

// generation gives the number of derives so far.
func (x *Index) generation() uint64 {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return x.gen
}

// checks gives the number of items the template check has checked so far.
func (r *Reporter) checks() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.checked
}

// Serve answers items/get, items/put, items/query and items/ids on the port of the instance items until stop.
func (s *Server) Serve(p sio.HubPort) (stop func(), err error) {
	if s.rep == nil {
		s.rep = NewReporter(p, s.tree)
	}
	return answerAll(p, s.Ask)
}

// Raw reads an ask strictly from JSON, as the hub does, and answers it.
func (s *Server) Raw(data []byte) ([]msg.Message, error) {
	var r msg.Request
	if err := msg.DecodeInto(data, &r); err != nil {
		return nil, err
	}
	return s.Ask(&r)
}

// Links gives the wiki links of the item at path, each with the path it reaches.
func (x *Index) Links(p string) []Link {
	x.mu.RLock()
	defer x.mu.RUnlock()
	e, ok := x.entries[p]
	if !ok {
		return nil
	}
	out := make([]Link, 0, len(e.Links))
	for _, t := range e.Links {
		out = append(out, Link{From: p, Target: t, To: x.resolve(t)})
	}
	return out
}
