package items

// This file joins the named values (IT2.1, package values) to the index: it resolves each value link
// [[<item>#<name>]] through the link index (IT1.4), gives the uses of an item to items/get, and gives the value
// findings to the index findings (IT1.5). Nothing here is stored: the uses are derived on read (C11).

import (
	"maps"
	"slices"
	"strings"

	"se/internal/errid"
	"se/internal/items/values"
	"se/internal/msg"
)

// The rules of the value findings. Each has the severity error.
const (
	RuleValueMissing = string(errid.ValuesMissing)
	RuleValueClash   = string(errid.ValuesClash)
	RuleValueBad     = string(errid.ValuesBad)
)

// The derived fields of items/get. A put of a field with the prefix is refused.
const (
	derivedPrefix = "se."
	fieldValues   = "se.values"
	fieldShown    = "se.shown"
)

// anchor gives the part of a link target after its first # and before its alias, trimmed: "" for none.
func anchor(target string) string {
	_, part, ok := strings.Cut(target, "#")
	if !ok {
		return ""
	}
	part, _, _ = strings.Cut(part, "|")
	return strings.TrimSpace(part)
}

// valueName gives the value name an anchor names, or "" when the anchor is a heading path or a block.
func valueName(part string) string {
	if part == "" || strings.ContainsAny(part, "#^") {
		return ""
	}
	return strings.ToLower(part)
}

// headings gives the headings of a Markdown body, outside fenced code.
func headings(body string) []string {
	var out []string
	fence := false
	for _, l := range strings.Split(body, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = !fence
			continue
		}
		if fence || !strings.HasPrefix(t, "#") {
			continue
		}
		h := strings.TrimLeft(t, "#")
		if n := len(t) - len(h); n <= 6 && strings.HasPrefix(h, " ") {
			out = append(out, strings.TrimSpace(strings.TrimRight(strings.TrimSpace(h), "#")))
		}
	}
	return out
}

// slug gives a heading as a value name would write it: lower case, words joined by -.
func slug(h string) string { return strings.ToLower(strings.Join(strings.Fields(h), "-")) }

// hasHeading tells whether the anchor part names a heading of body: the last part of a heading path, case and
// spaces ignored.
func hasHeading(body, part string) bool {
	if i := strings.LastIndex(part, "#"); i >= 0 {
		part = part[i+1:]
	}
	want := slug(part)
	for _, h := range headings(body) {
		if slug(h) == want {
			return true
		}
	}
	return false
}

// usesOf gives the value uses of the item at p, one per link target, in the order of its links.
func (x *Index) usesOf(p string) []values.Use {
	var out []values.Use
	seen := map[string]bool{}
	for _, l := range x.Links(p) {
		name := valueName(anchor(l.Target))
		if l.To == "" || name == "" || seen[l.Target] {
			continue
		}
		e, ok := x.Get(l.To)
		if !ok {
			continue
		}
		vs, _ := x.values().Parse(e.Fields)
		v, ok := vs[name]
		if !ok {
			continue
		}
		if v.Kind == values.Derived {
			r, err := x.valueAt(x.locked(), e.Path, name, nil)
			if err != nil {
				continue // values.flow or values.derive on the defining item
			}
			v = r
		}
		seen[l.Target] = true
		out = append(out, values.Use{Link: l.Target, Item: e.Path, ID: e.ID, Name: name, Value: v})
	}
	return out
}

// derived gives the item message of e with its derived fields: se.values and se.shown when it uses a value, and
// se.derived when it has a derived value.
func (x *Index) derived(e Entry) *msg.Item {
	it := answer(e)
	us := x.usesOf(e.Path)
	ds := x.derivedList(e)
	if len(us) == 0 && len(ds) == 0 {
		return it
	}
	fields := make(map[string]any, len(it.Fields)+3)
	maps.Copy(fields, it.Fields)
	if len(us) > 0 {
		list := make([]any, 0, len(us))
		for _, u := range us {
			list = append(list, u.Fields())
		}
		fields[fieldValues] = list
		fields[fieldShown] = values.Show(e.Body, us)
	}
	if len(ds) > 0 {
		fields[fieldDerived] = ds
	}
	it.Fields = fields
	return it
}

// lineOf gives the line of the first place of a link target in the file of e, 0 when it is not in the body.
func lineOf(e *Entry, target string) int {
	i := strings.Index(e.Body, target)
	if i < 0 || e.BodyLine == 0 {
		return 0
	}
	return e.BodyLine + strings.Count(e.Body[:i], "\n")
}

// valueFindings adds the value findings of the item e at p to byID: its bad definitions, its value names that
// equal a heading, and its value links to a name that its target does not have. The caller holds the read lock.
func (x *Index) valueFindings(p string, e *Entry, byID map[string]msg.Finding) {
	vs, faults := x.values().Parse(e.Fields)
	for _, f := range faults {
		id := RuleValueBad + "@" + p + "#" + f.Name
		byID[id] = finding(RuleValueBad, id, p, f.Cause, "every value of "+e.ID+" is a number, a text or a date "+
			"with a name of lower-case letters, digits and -", f.Remedy)
	}
	x.deriveFindings(p, e, vs, byID)
	if len(vs) > 0 {
		hs := map[string]string{}
		for _, h := range headings(e.Body) {
			hs[slug(h)] = h
		}
		for _, n := range slices.Sorted(maps.Keys(vs)) {
			if h, ok := hs[n]; ok {
				id := RuleValueClash + "@" + p + "#" + n
				byID[id] = finding(RuleValueClash, id, p,
					"the value "+n+" of "+e.ID+" has the name of its heading \""+h+"\"",
					"a value name differs from the headings of its item, so that a link means one thing",
					"rename the value "+n+" or the heading \""+h+"\"")
			}
		}
	}
	for _, t := range e.Links {
		part := anchor(t)
		if part == "" || strings.HasPrefix(part, "^") {
			continue
		}
		to := x.resolve(t)
		if to == "" {
			continue // items.link-missing or items.link-ambiguous
		}
		target := x.entries[to]
		if hasHeading(target.Body, part) {
			continue
		}
		if n := valueName(part); n != "" {
			tv, _ := x.values().Parse(target.Fields)
			if _, ok := tv[n]; ok {
				continue
			}
		}
		id := RuleValueMissing + "@" + p + "#" + t
		f := finding(RuleValueMissing, id, p, "link [["+t+"]]: "+target.ID+" has no value "+part,
			"a value link names a value of the item", "name the value in "+target.ID+"'s values, or fix the link")
		f.Line = lineOf(e, t)
		byID[id] = f
	}
}

// views gives what each item with a value link shows of its values (values.View), by path. The watcher compares
// the views before and after a burst, so that an item whose shown values changed is sent again (IT2.2).
func (x *Index) views() map[string]string {
	x.mu.RLock()
	ps := slices.Collect(maps.Keys(x.valued))
	x.mu.RUnlock()
	out := map[string]string{}
	for _, p := range ps {
		out[p] = values.View(x.usesOf(p))
	}
	return out
}
