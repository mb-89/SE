package items

// This file gives the Items element's own findings (IT1.5, F31.e): a wiki link that reaches no item, a link by a
// file name that several files have, and front matter that is not YAML. It holds the one writer of findings/items,
// which also writes the put findings of IT1.3.
//
// The findings are msg.Finding, the hub's message. CK1.1 (one finding shape) is to give every check one way to
// build them; until then this file builds them itself (finding).

import (
	"encoding/json"
	"maps"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/templates"
)

// The rules of the index findings. Each has the severity error.
const (
	RuleLinkMissing   = "items.link-missing"
	RuleLinkAmbiguous = "items.link-ambiguous"
	RuleUnreadable    = "items.unreadable"
)

// The rules of the template check (PS2.2). Each has the severity error.
const (
	RuleFieldValue      = "items.field-value"
	RuleFieldUnknown    = "items.field-unknown"
	RuleFieldMissing    = "items.field-missing"
	RuleTemplateUnknown = "items.template-unknown"
)

// The parts of findings/items: the links and front matter of the index (IT1.5), and the template check of each item
// (PS2.2).
const (
	partIndex    = "index"
	partTemplate = "template"
)

// stateFindings is the key of the index findings in Index.State.
const stateFindings = "items: findings"

// Reporter is the one writer of findings/items. It holds the findings in parts and writes their union, sorted by
// id, when the union changed. Its calls are safe at the same time.
type Reporter struct {
	port sio.HubPort

	mu    sync.Mutex
	parts map[string][]msg.Finding
	last  string // the union of the last write, as JSON; "" before the first write
	n     int    // the writes so far

	tmu     sync.Mutex             // the template check: one at a time
	set     *templates.Set         // the templates; nil: no template check
	cache   map[string]checkedItem // the template findings by path; a restart loses it (C8)
	checked int                    // the items checked so far, for the tests
}

// checkedItem is the template check of one item: its key (the file's hash and the template's version) and its
// findings.
type checkedItem struct {
	key string
	fs  []msg.Finding
}

// Templates gives the reporter the template set of the workspace, loaded by the module from the template files the
// hub pushes (PS2.1 Cache). With a set, each report checks every item that names a template; with nil, none. An item
// is checked again only when its file or its template's version changed.
func (r *Reporter) Templates(set *templates.Set) {
	r.tmu.Lock()
	r.set = set
	r.tmu.Unlock()
}

// NewReporter gives the writer of findings/items on the port of the instance items. It writes nothing until the
// first Set: the hub gives the default, unknown, until then.
func NewReporter(p sio.HubPort) *Reporter {
	return &Reporter{port: p, parts: map[string][]msg.Finding{}}
}

// Set replaces a part of the findings and writes the value when the union changed. A failed write is written
// again at the next Set.
func (r *Reporter) Set(part string, fs []msg.Finding) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.parts[part] = slices.Clone(fs)
	byID := map[string]msg.Finding{}
	for _, p := range slices.Sorted(maps.Keys(r.parts)) {
		for _, f := range r.parts[p] {
			if _, ok := byID[f.ID]; !ok {
				byID[f.ID] = f
			}
		}
	}
	ms := make([]msg.Message, 0, len(byID))
	for _, id := range slices.Sorted(maps.Keys(byID)) {
		f := byID[id]
		ms = append(ms, &f)
	}
	key, err := json.Marshal(ms)
	if err != nil {
		return err
	}
	if r.last == string(key) {
		return nil
	}
	if err := r.port.Write(FindingsName, ms...); err != nil {
		return err
	}
	r.last = string(key)
	r.n++
	return nil
}

// writes gives the number of writes so far.
func (r *Reporter) writes() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.n
}

// Index reports the findings of the index x. They are computed once per change of the index (Index.State).
func (r *Reporter) Index(x *Index) error {
	fs := x.State(stateFindings, func() any { return IndexFindings(x) }).([]msg.Finding)
	if err := r.Set(partIndex, fs); err != nil {
		return err
	}
	return r.Set(partTemplate, r.templateFindings(x))
}

// templateFindings checks each item of x that names a template against it (PS2.2): one finding per bad field, or
// one for a template the set does not have. A file without `template:` or with unreadable front matter is not
// checked.
func (r *Reporter) templateFindings(x *Index) []msg.Finding {
	r.tmu.Lock()
	defer r.tmu.Unlock()
	if r.set == nil {
		r.cache = nil
		return nil
	}
	if r.cache == nil {
		r.cache = map[string]checkedItem{}
	}
	var out []msg.Finding
	seen := map[string]bool{}
	for _, e := range x.All() {
		if e.Template == "" || e.Problem != "" {
			continue
		}
		seen[e.Path] = true
		name := templates.NameOf(e.Template)
		t := r.set.Get(name)
		key := e.Hash + "|"
		if t != nil {
			key += t.Version
		}
		c, ok := r.cache[e.Path]
		if !ok || c.key != key {
			r.checked++
			c = checkedItem{key: key, fs: checkItem(e, name, t)}
			r.cache[e.Path] = c
		}
		out = append(out, c.fs...)
	}
	for p := range r.cache {
		if !seen[p] {
			delete(r.cache, p)
		}
	}
	return out
}

// checkItem gives the template findings of one entry; t is nil for a template the set does not have.
func checkItem(e Entry, name string, t *templates.Template) []msg.Finding {
	if t == nil {
		f := finding(RuleTemplateUnknown, RuleTemplateUnknown+"@"+e.Path, e.Path,
			"the template "+name+" of "+e.Path+" is not in the project's templates",
			"every item names a template that the project has",
			"fix template: in "+e.Path+", or add the template "+name)
		f.Line = e.Lines["template"]
		return []msg.Finding{f}
	}
	line := func(field string) int {
		top, _, _ := strings.Cut(field, ".")
		if top == "body" {
			return e.BodyLine
		}
		return e.Lines[top]
	}
	return templates.Findings("items", e.Path, t.Name, templates.Check(t, templates.ItemOf(t, e.Fields, e.Body)), line)
}

// Report makes the server write the findings of the index through r after each put.
func (s *Server) Report(r *Reporter) {
	s.mu.Lock()
	s.rep = r
	s.mu.Unlock()
}

// finding builds one finding of the index (Q5: cause, expectation, remedy, link).
func finding(rule, id, p, cause, expectation, remedy string) msg.Finding {
	return msg.Finding{ID: id, Rule: rule, Severity: "error", Path: p, Cause: cause, Expectation: expectation,
		Remedy: remedy, Link: "se help " + rule}
}

// IndexFindings gives the findings of the index, sorted by id: an unreadable front matter, and each link target
// of an item that reaches no item (missing or ambiguous). Two links to one target in one item give one finding.
func IndexFindings(x *Index) []msg.Finding {
	x.mu.RLock()
	defer x.mu.RUnlock()
	byID := map[string]msg.Finding{}
	var named map[string][]string // file name without .md to its paths; built at the first ambiguous link
	for p, e := range x.entries {
		if e.Problem != "" {
			id := RuleUnreadable + "@" + p
			byID[id] = finding(RuleUnreadable, id, p, "the front matter of "+p+" is not YAML: "+e.Problem,
				"the front matter of every item is YAML", "fix the front matter of "+p)
		}
		x.valueFindings(p, e, byID)
		for _, t := range e.Links {
			if x.resolve(t) != "" {
				continue
			}
			name := linkName(t)
			if name == "" {
				continue
			}
			if p2, ok := x.byName[strings.TrimSuffix(name, ".md")]; ok && p2 == "" {
				if named == nil {
					named = map[string][]string{}
					for q := range x.entries {
						n := strings.TrimSuffix(path.Base(q), ".md")
						named[n] = append(named[n], q)
					}
				}
				files := slices.Clone(named[strings.TrimSuffix(name, ".md")])
				sort.Strings(files)
				id := RuleLinkAmbiguous + "@" + p + "#" + t // CK1.1, checks.ID
				byID[id] = finding(RuleLinkAmbiguous, id, p,
					"link [["+t+"]] names more than one item: "+strings.Join(files, ", "),
					"every link names exactly one item",
					"write the link with the folder, for example [["+strings.TrimSuffix(files[0], ".md")+"]]")
				continue
			}
			id := RuleLinkMissing + "@" + p + "#" + t // CK1.1, checks.ID
			byID[id] = finding(RuleLinkMissing, id, p, "link [["+t+"]] names no item",
				"every link names an existing item", "fix the link or add "+name)
		}
	}
	out := make([]msg.Finding, 0, len(byID))
	for _, id := range slices.Sorted(maps.Keys(byID)) {
		out = append(out, byID[id])
	}
	return out
}

// linkName gives the name a link target looks up: without its anchor or alias, and without / at the ends.
func linkName(target string) string {
	name := target
	if i := strings.IndexAny(name, "#|"); i >= 0 {
		name = name[:i]
	}
	return strings.Trim(strings.TrimSpace(name), "/")
}

// checks gives the number of items the template check has checked so far.
func (r *Reporter) checks() int {
	r.tmu.Lock()
	defer r.tmu.Unlock()
	return r.checked
}
