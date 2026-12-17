package items

// This file gives the Items element's own findings (IT1.5, F31.e): a wiki link that reaches no item, a link by a
// file name that several files have, and front matter that is not YAML. It holds the one writer of findings/items,
// which also writes the put findings of IT1.3.
//
// The findings are msg.Finding, the hub's message. CK1.1 (one finding shape) is to give every check one way to
// build them; until then this file builds them itself (finding).

import (
	"encoding/json"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/msg"
)

// The rules of the index findings. Each has the severity error.
const (
	RuleLinkMissing   = "items.link-missing"
	RuleLinkAmbiguous = "items.link-ambiguous"
	RuleUnreadable    = "items.unreadable"
)

// The parts of findings/items: the findings of puts (IT1.3) and those of the index (IT1.5).
const (
	partPut   = "put"
	partIndex = "index"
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
	for _, p := range slices.Sorted(mapKeys(r.parts)) {
		for _, f := range r.parts[p] {
			if _, ok := byID[f.ID]; !ok {
				byID[f.ID] = f
			}
		}
	}
	ms := make([]msg.Message, 0, len(byID))
	for _, id := range slices.Sorted(mapKeys(byID)) {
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
	return r.Set(partIndex, fs)
}

// Report makes the server write its put findings through r, together with the findings of the index.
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
	for _, id := range slices.Sorted(mapKeys(byID)) {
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
