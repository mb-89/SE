package items

import (
	"maps"
	"slices"
	"sort"
	"strings"

	sio "se/internal/io"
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

// Backlinks gives the links that reach the item at path: a copy, sorted by the item they come from, then by
// target. A link stands once per place in the text, so two links from one item give two.
func (x *Index) Backlinks(p string) []Link {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return slices.Clone(x.backlinks()[p])
}

// generation gives the number of derives so far.
func (x *Index) generation() uint64 {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return x.gen
}

// checks gives the number of items the template check has checked so far.
func (r *Reporter) checks() int {
	r.tmu.Lock()
	defer r.tmu.Unlock()
	return r.checked
}

// Serve answers items/get, items/put, items/query and items/ids on the port of the instance items until stop.
func (s *Server) Serve(p sio.HubPort) (stop func(), err error) {
	s.on(p)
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
