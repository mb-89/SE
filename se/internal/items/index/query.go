package index

// This file answers items/query (IT3.2, IF4.e, Q21.b): the items of a template that a filter matches, from the
// warm index. The filter is the one language of IT3.1, in the short form or in Bases; filter.Run runs it over each
// item. An item gives its front matter, its file fields (tags and links from the index) and SE's own fields:
// se.text, se.downstreamOf and se.upstreamOf.

import (
	"errors"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"se/internal/errid"
	"se/internal/items"
	"se/internal/items/filter"
	"se/internal/msg"
	"se/internal/sedoc"
)

// QueryName is the request that answers the items a filter matches.
const QueryName = "items/query"

// traceKey is the key of the trace in the kept states of the index (Q21.e).
const traceKey = "items/query/trace"

// Query gives the items of the template that the filter text matches, sorted by path. The template "x" matches
// the templates x and x/<version>; "" matches every item. An empty filter matches every item of the template. A
// filter that cannot be read, or that uses what SE does not run, gives a *filter.Error. An item on which the filter
// fails to run does not match (IT3.2 Q3).
func Query(x *Index, template, text string) ([]items.Entry, error) {
	n, err := filter.Box(text)
	if err != nil {
		return nil, err
	}
	if err := filter.Check(n); err != nil {
		return nil, err
	}
	var tr *trace
	if filter.Names(n, "downstreamOf") || filter.Names(n, "upstreamOf") {
		tr = x.State(traceKey, func() any { return newTrace(x) }).(*trace)
	}
	x.mu.RLock()
	defer x.mu.RUnlock()
	var out []items.Entry
	r := &entryRecord{x: x, tr: tr}
	run := filter.NewRunner(n)
	for _, p := range x.sorted() {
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

// ofTemplate tells whether template t is want or a version of want (IT3.2 Q7), also by its full name, as se doc create writes it:
// se-std/item/requirement@1.0.0 is a requirement.
func ofTemplate(t, want string) bool {
	if want == "" || t == want || strings.HasPrefix(t, want+"/") {
		return true
	}
	name, ok := sedoc.ItemName(t)
	return ok && name == want
}

// entryRecord is an entry as a record of the filter. Its reads run under the index's read lock.
type entryRecord struct {
	x      *Index
	tr     *trace
	e      *items.Entry
	linked map[string]map[string]bool // a path to the items that link to it, filled by HasLink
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
			to := r.x.resolve(t)
			if to == "" {
				to = linkName(t)
			}
			out = append(out, filter.Link{Path: to})
		}
		return out, true
	case "backlinks":
		back := r.x.backlinks()[r.e.Path]
		out := make([]any, 0, len(back))
		for _, l := range back {
			out = append(out, filter.Link{Path: l.From})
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
		if r.tr == nil {
			return nil, false
		}
		return r.tr.of(r.e.Path, name == "downstreamOf"), true
	}
	return nil, false
}

// HasLink tells whether the entry links to the path p. For an item, the reverse map of the links (IT1.4) gives the
// items that link to it, as a set built once per query. For no item, a link to p as written counts.
func (r *entryRecord) HasLink(p string) bool {
	if _, ok := r.x.entries[p]; ok {
		from, ok := r.linked[p]
		if !ok {
			from = map[string]bool{}
			for _, l := range r.x.backlinks()[p] {
				from[l.From] = true
			}
			if r.linked == nil {
				r.linked = map[string]map[string]bool{}
			}
			r.linked[p] = from
		}
		return from[r.e.Path]
	}
	for _, t := range r.e.Links {
		if r.x.resolve(t) == "" && linkName(t) == p {
			return true
		}
	}
	return false
}

func (r *entryRecord) Resolve(target string) string { return r.x.resolve(target) }

func (r *entryRecord) LinksOf(p string) []string {
	e, ok := r.x.entries[p]
	if !ok {
		return nil
	}
	out := make([]string, 0, len(e.Links))
	for _, t := range e.Links {
		if to := r.x.resolve(t); to != "" {
			out = append(out, to)
		}
	}
	return out
}

// tagPattern is a tag in a body: # and a letter, digit, _, - or /, after a space or at a line's start.
var tagPattern = regexp.MustCompile(`(?m)(?:^|\s)#([\p{L}\p{N}_/-]*[\p{L}_/-][\p{L}\p{N}_/-]*)`)

// tags gives the tags of an entry: the front matter tags, then the body's #tags, without # and each once.
func tags(e *items.Entry) []any {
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

// trace gives se.downstreamOf and se.upstreamOf of one generation of the index (IT3.2 Q5, Q6). An item is
// downstream of every item it reaches by its links, step by step: a later item links to its source. Each list
// is worked out on first use and kept.
type trace struct {
	fwd, rev map[string][]string // the paths each path links to, and the paths that link to it
	ids      map[string]string   // path to id

	mu   sync.Mutex
	down map[string][]any // path to se.downstreamOf
	up   map[string][]any // path to se.upstreamOf
}

func newTrace(x *Index) *trace {
	x.mu.RLock()
	defer x.mu.RUnlock()
	t := &trace{fwd: map[string][]string{}, rev: map[string][]string{}, ids: map[string]string{},
		down: map[string][]any{}, up: map[string][]any{}}
	for p, e := range x.entries {
		t.ids[p] = e.ID
		for _, l := range e.Links {
			if to := x.resolve(l); to != "" && !slices.Contains(t.fwd[p], to) {
				t.fwd[p] = append(t.fwd[p], to)
				t.rev[to] = append(t.rev[to], p)
			}
		}
	}
	return t
}

// of gives the list of the item at p: the paths and ids of every item it reaches (down) or that reaches it (up),
// sorted by path.
func (t *trace) of(p string, down bool) []any {
	t.mu.Lock()
	defer t.mu.Unlock()
	kept, edges := t.up, t.rev
	if down {
		kept, edges = t.down, t.fwd
	}
	if l, ok := kept[p]; ok {
		return l
	}
	seen := map[string]bool{}
	next := slices.Clone(edges[p])
	for len(next) > 0 {
		q := next[len(next)-1]
		next = next[:len(next)-1]
		if seen[q] {
			continue
		}
		seen[q] = true
		next = append(next, edges[q]...)
	}
	reached := make([]string, 0, len(seen))
	for q := range seen {
		reached = append(reached, q)
	}
	sort.Strings(reached)
	l := make([]any, 0, 2*len(reached))
	for _, q := range reached {
		l = append(l, q)
		if id := t.ids[q]; id != "" && id != q {
			l = append(l, id)
		}
	}
	kept[p] = l
	return l
}

// query answers items/query: the args, the filter, then one item per match, as items/get gives it. A file with no
// front matter or no template is an item too: it has no properties, but file.* and se.* (IT3.2).
func (s *Server) query(r *msg.Request) ([]msg.Message, error) {
	if err := args(r, nil, []string{"template", "filter"}); err != nil {
		return nil, err
	}
	var texts [2]string
	for i, k := range []string{"template", "filter"} {
		v, ok := r.Args[k]
		if !ok {
			continue
		}
		s, ok := v.(string)
		if !ok {
			return nil, msg.Refuse(errid.ItemsAsk, QueryName+" has no text "+k, "the contract of "+QueryName+" takes "+k+" as a text",
				"give "+k+" as a text")
		}
		texts[i] = s
	}
	es, err := s.matches(texts[0], texts[1])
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
func (s *Server) matches(template, text string) ([]items.Entry, error) {
	es, err := Query(s.x, template, text)
	var fe *filter.Error
	if errors.As(err, &fe) {
		return nil, msg.Refuse(errid.ItemsFilter, "the filter "+quoted(text)+" cannot be read: "+placeOf(fe)+fe.Cause,
			"a filter in the short form or in Bases (IF4.e): "+fe.Expectation, fe.Remedy)
	}
	return es, err
}

func quoted(s string) string { return `"` + s + `"` }

// placeOf gives the place of a filter error as "column 4: " or "line 2, column 4: ".
func placeOf(e *filter.Error) string {
	p := strings.SplitN(e.Error(), ":", 2)[0]
	return p + ": "
}
