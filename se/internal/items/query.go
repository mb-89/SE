package items

// This file answers items/query (IT3.2, IF4.e, Q21.b): the items of a template that a filter matches, from the
// warm index. The filter is the one language of IT3.1, in the short form or in Bases; filter.Run runs it over each
// item. An item gives its front matter, its file fields (tags and links from the index) and SE's own fields:
// se.text, se.downstreamOf and se.upstreamOf.

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"se/internal/errid"
	"se/internal/items/filter"
	"se/internal/items/itemkit"
	"se/internal/msg"
)

// QueryName is the request that answers the items a filter matches.
const QueryName = "items/query"

// Query gives the items of the template that the filter text matches, sorted by path. The template "x" matches
// the templates x and x/<version>; "" matches every item. An empty filter matches every item of the template. A
// filter that cannot be read, or that uses what SE does not run, gives a *filter.Error. An item on which the filter
// fails to run does not match (IT3.2 Q3).
func Query(x *Index, template, text string) ([]Entry, error) {
	n, err := filter.Box(text)
	if err != nil {
		return nil, err
	}
	if err := filter.Check(n); err != nil {
		return nil, err
	}
	x.mu.RLock()
	defer x.mu.RUnlock()
	var out []Entry
	r := &entryRecord{x: x}
	run := filter.NewRunner(n)
	for _, p := range x.now.paths() {
		e := x.entries[p]
		if !ofTemplate(e.Template, template) {
			continue
		}
		r.e = e
		if ok, _ := run.Match(r); ok {
			out = append(out, *e)
		}
	}
	return out, nil
}

// ofTemplate tells whether template t is want or a version of want (IT3.2 Q7).
func ofTemplate(t, want string) bool {
	return want == "" || t == want || strings.HasPrefix(t, want+"/") || itemkit.OfTemplate(t, want)
}

// entryRecord is an entry as a record of the filter. Its reads run under the index's read lock.
type entryRecord struct {
	x *Index
	e *Entry
}

// Property gives a field of the front matter. The field traces holds what the facets name, too: an item serves what one of
// its facets serves.
func (r *entryRecord) Property(name string) (any, bool) {
	v, ok := r.e.Fields[name]
	if name != "traces" {
		return v, ok
	}
	var more []any
	facets, _ := r.e.Fields["facets"].([]any)
	for _, f := range facets {
		m, _ := f.(map[string]any)
		l, _ := m[name].([]any)
		more = append(more, l...)
	}
	if len(more) == 0 {
		return v, ok
	}
	own, isList := v.([]any)
	if ok && !isList {
		own = []any{v}
	}
	return slices.Concat(own, more), true
}

func (r *entryRecord) File(name string) (any, bool) {
	switch name {
	case "path":
		return r.e.Path, true
	case "tags":
		return tags(r.e), true
	case "links":
		out := make([]any, 0, len(r.e.Links))
		for _, t := range r.e.Links {
			out = append(out, filter.Link{Path: cmp.Or(r.x.resolve(t), linkName(t))})
		}
		return out, true
	case "backlinks":
		back := r.x.now.links().back[r.e.Path]
		out := make([]any, 0, len(back))
		for _, p := range back {
			out = append(out, filter.Link{Path: p})
		}
		return out, true
	case "properties":
		if r.e.Fields == nil {
			return map[string]any{}, true
		}
		return r.e.Fields, true
	}
	return nil, false
}

func (r *entryRecord) SE(name string) (any, bool) {
	switch name {
	case "text":
		return r.x.lower(r.e), true
	case "downstreamOf", "upstreamOf":
		return r.x.reached(r.e.Path, name == "downstreamOf"), true
	}
	return nil, false
}

// HasLink tells whether the entry links to the path p. For no item, a link to p as written counts.
func (r *entryRecord) HasLink(p string) bool {
	if _, ok := r.x.entries[p]; ok {
		return slices.Contains(r.LinksOf(r.e.Path), p)
	}
	return slices.ContainsFunc(r.e.Links, func(t string) bool { return linkName(t) == p && r.x.resolve(t) == "" })
}

func (r *entryRecord) Resolve(target string) string { return r.x.resolve(target) }

func (r *entryRecord) LinksOf(p string) []string { return r.x.now.links().to[p] }

// lower gives the lower-case text of e, kept with it: its id, its fields and its body. The caller holds the read lock.
func (x *Index) lower(e *Entry) string {
	if t, ok := x.texts.Load(e); ok {
		return t.(string)
	}
	f, _ := json.Marshal(e.Fields)
	t := strings.ToLower(e.ID + "\n" + string(f) + "\n" + e.Body)
	x.texts.Store(e, t)
	return t
}

// tagPattern is a tag in a body: # and a letter, digit, _, - or /, after a space or at a line's start.
var tagPattern = regexp.MustCompile(`(?m)(?:^|\s)#([\p{L}\p{N}_/-]*[\p{L}_/-][\p{L}\p{N}_/-]*)`)

// tags gives the tags of an entry: the front matter tags, then the body's #tags, without # and each once.
func tags(e *Entry) []any {
	var out []any
	add := func(t string) {
		t = strings.TrimPrefix(strings.TrimSpace(t), "#")
		if t != "" && !slices.Contains(out, any(t)) {
			out = append(out, t)
		}
	}
	switch v := e.Fields["tags"].(type) {
	case string:
		for _, t := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' }) {
			add(t)
		}
	case []any:
		for _, t := range v {
			if s, ok := t.(string); ok {
				add(s)
			}
		}
	}
	for _, m := range tagPattern.FindAllStringSubmatch(e.Body, -1) {
		add(m[1])
	}
	return out
}

// reached gives se.downstreamOf (down) or se.upstreamOf of the item at p (IT3.2 Q5, Q6): the paths and ids of every item
// that it reaches by its links, step by step, or that reaches it, sorted by path. A later item links to its source, so an
// item is downstream of every item it reaches. The caller holds the read lock.
func (x *Index) reached(p string, down bool) []any {
	d, l := x.now, x.now.links()
	d.mu.Lock()
	defer d.mu.Unlock()
	if out, ok := d.reached[down][p]; ok {
		return out
	}
	edges := l.back
	if down {
		edges = l.to
	}
	seen := map[string]bool{}
	for next := slices.Clone(edges[p]); len(next) > 0; {
		q := next[len(next)-1]
		next = next[:len(next)-1]
		if !seen[q] {
			seen[q] = true
			next = append(next, edges[q]...)
		}
	}
	out := []any{}
	for _, q := range slices.Sorted(maps.Keys(seen)) {
		out = append(out, q)
		if id := x.entries[q].ID; id != "" && id != q {
			out = append(out, id)
		}
	}
	d.reached[down][p] = out
	return out
}

// query answers items/query: the args, the filter, then one item per match, as items/get gives it. A file with no
// front matter or no template is an item too: it has no properties, but file.* and se.* (IT3.2).
func (s *Server) query(r *msg.Request) ([]msg.Message, error) {
	if err := args(r, nil, []string{"template", "filter"}); err != nil {
		return nil, err
	}
	template, _ := r.Args["template"].(string)
	text, _ := r.Args["filter"].(string)
	es, err := s.matches(template, text)
	if err != nil {
		return nil, err
	}
	out := make([]msg.Message, 0, len(es))
	for _, e := range es {
		out = append(out, answer(e))
	}
	return out, nil
}

// matches is Query on the index of the server; a filter that cannot be read is refused.
func (s *Server) matches(template, text string) ([]Entry, error) {
	es, err := Query(s.x, template, text)
	var fe *filter.Error
	if errors.As(err, &fe) {
		return nil, refuse(errid.ItemsFilter, fmt.Sprintf(`the filter "%s" cannot be read: column %d: %s`, text, fe.Column, fe.Cause),
			"a filter in the short form or in Bases (IF4.e): "+fe.Expectation, fe.Remedy)
	}
	return es, err
}
