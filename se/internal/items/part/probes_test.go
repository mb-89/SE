package part

import (
	"slices"
	"sort"
	"strings"

	"se/internal/errid"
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

// Len gives the number of items.
func (x *Index) Len() int { return len(x.All()) }

// Hash gives the hash of the bytes of the item at path.
func (x *Index) Hash(p string) (string, bool) {
	e, ok := x.Get(p)
	return e.Hash, ok
}

// Known gives those of ids that the project holds, and the paths of the items that share one.
func (x *Index) Known(ids []string) (known []string, twice map[string][]string) {
	a := x.About(ids, "")
	return a.Known, a.Twice
}

// State gives a derived value of the whole index, as a query keeps it.
func (x *Index) State(key string, compute func() any) any {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return derived(x, key, compute)
}

// The rules of the findings, as a finding names them. Each has the severity error, but for the two warnings.
const (
	RuleLinkMissing            = string(errid.ItemsLinkMissing)
	RuleLinkAmbiguous          = string(errid.ItemsLinkAmbiguous)
	RuleUnreadable             = string(errid.ItemsUnreadable)
	RuleTooMany                = string(errid.ItemsTooMany) // a warning
	RuleFieldValue             = string(errid.ItemsFieldValue)
	RuleFieldUnknown           = string(errid.ItemsFieldUnknown)
	RuleFieldMissing           = string(errid.ItemsFieldMissing)
	RuleTemplateUnknown        = string(errid.ItemsTemplateUnknown)
	RuleTemplateOld            = string(errid.ItemsTemplateOld) // a warning
	RuleTemplateVersionMissing = string(errid.ItemsTemplateVersionMissing)
	RuleFrozenEdited           = string(errid.TemplatesFrozenEdited)
	// RuleFacet is the rule of the letters, the names and the texts of the facets of a requirement.
	RuleFacet = string(errid.ItemsFacet)
)
