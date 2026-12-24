package index

import (
	"maps"
	"slices"
	"sort"
	"strings"

	sio "se/internal/io"
	"se/internal/items/filter"
	"se/internal/items/values"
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

// Backlinks gives file.backlinks of the item at path, as a filter reads it: a link for each place in a text that reaches it,
// sorted by the item it comes from. So two links from one item give two.
func (x *Index) Backlinks(p string) []any {
	x.mu.RLock()
	defer x.mu.RUnlock()
	e, ok := x.entries[p]
	if !ok {
		return nil
	}
	v, _ := (&entryRecord{x: x, e: e}).File("backlinks")
	return v.([]any)
}

// linksOf gives a link to each of the paths, as file.backlinks has them.
func linksOf(paths ...string) []any {
	out := []any{}
	for _, p := range paths {
		out = append(out, filter.Link{Path: p})
	}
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

// cached gives the kept result of the value name of the item at p.
func (x *Index) cached(p, name string) (values.Cached, bool) {
	x.kept.mu.Lock()
	defer x.kept.mu.Unlock()
	c, ok := x.kept.results[p+"#"+name]
	return c.Cached, ok
}

// stale names the inputs of the kept result of p#name whose values changed since it was computed. It computes
// nothing and keeps nothing.
func (x *Index) stale(p, name string) []string {
	c, ok := x.cached(p, name)
	if !ok {
		return nil
	}
	l := x.locked()
	e, ok := l.get(p)
	if !ok {
		return []string{p}
	}
	vs, _ := x.values().Parse(e.Fields)
	v, ok := vs[name]
	if !ok || v.Kind != values.Derived {
		return []string{p + "#" + name}
	}
	_, in, err := x.inputsOf(l, p, v, []string{p + "#" + name})
	if err != nil {
		return slices.Sorted(maps.Keys(c.Inputs))
	}
	return c.Stale(in)
}
