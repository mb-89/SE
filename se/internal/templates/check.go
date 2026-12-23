package templates

// This file checks an item against its template (PS2.2, F44.d). CUE decides what is allowed; the check only walks
// the item field by field, so that each bad field gives its own problem. CUE's Validate stops at the first
// conflict, and a unified value loses its closedness there (PS2.6), so closedness and required fields are asked of
// the template value.

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	cueerrors "cuelang.org/go/cue/errors"
	cuejson "cuelang.org/go/encoding/json"

	"se/internal/errid"
	"se/internal/msg"
)

// The kinds of a problem.
const (
	KindValue   = "value"   // a wrong type, or a value outside an enum, a pattern or a bound
	KindUnknown = "unknown" // a field the closed template does not declare
	KindMissing = "missing" // a required field, or a regular field with no default, that the item does not write
)

// Problem is one field of an item that its template does not allow.
type Problem struct {
	Field   string // the path of the field, dotted: "title", "sipoc.outputs"
	Kind    string // KindValue, KindUnknown or KindMissing
	Got     string // the item's value as JSON; "" when the item has none
	Allowed string // what the template allows there, as CUE
}

// NameOf gives the template name of a front matter reference: "requirement" or "requirement@708ee71f" give
// "requirement". The version is PS2.3's.
func NameOf(ref string) string {
	name, _, _ := strings.Cut(strings.TrimSpace(ref), "@")
	return strings.TrimSpace(name)
}

// ItemOf gives the value an item is checked as: its front matter fields, and its body as parts (Parts) when the
// template has a field body (the work item templates of PS2.6).
func ItemOf(t *Template, fields map[string]any, body string) map[string]any {
	out := make(map[string]any, len(fields)+1)
	maps.Copy(out, fields)
	if t != nil && field(t.Value, cue.Str("body")).Exists() {
		out["body"] = Parts(body)
	}
	return out
}

// Check gives the problems of an item value under a template, one per field, sorted by field. The value is built
// from JSON bytes, so a number that came through JSON as 120.0 stays the integer 120.
func Check(t *Template, item map[string]any) []Problem {
	b, err := json.Marshal(item)
	if err != nil {
		return []Problem{{Kind: KindValue, Got: err.Error(), Allowed: "values that JSON can hold"}}
	}
	x, err := cuejson.Extract("", b) // not CompileBytes: a context keeps every source compiled in it
	if err != nil {
		return []Problem{{Kind: KindValue, Got: err.Error(), Allowed: "values that JSON can hold"}}
	}
	v := t.Value.Context().BuildExpr(x)
	if v.Err() != nil {
		return []Problem{{Kind: KindValue, Got: v.Err().Error(), Allowed: "values that JSON can hold"}}
	}
	byField := map[string]*Problem{}
	walk(t.Value.Unify(v), t.Value, nil, func(p []string, m string, tmpl cue.Value) {
		f := strings.Join(p, ".")
		if byField[f] != nil {
			return // a disjunction gives one message per choice; the first decides the kind
		}
		got, has := lookup(item, p)
		kind := KindValue
		switch {
		case m == "field not allowed":
			kind = KindUnknown
		case m == "field is required but not present", !has:
			kind = KindMissing
		}
		pr := &Problem{Field: f, Kind: kind, Got: got}
		if kind != KindUnknown {
			pr.Allowed = allowed(tmpl)
		}
		byField[f] = pr
	})
	out := make([]Problem, 0, len(byField))
	for _, f := range slices.Sorted(maps.Keys(byField)) {
		out = append(out, *byField[f])
	}
	return out
}

// walk calls add for each field of v that the template tmpl does not allow. It goes into a struct field by field and into
// a list element by element, whose name is its place from 0; any other field is validated as a whole (ported from PS2.6's
// test helper).
func walk(v, tmpl cue.Value, at []string, add func([]string, string, cue.Value)) {
	if v.Validate(cue.Concrete(true)) == nil {
		return
	}
	k := v.IncompleteKind()
	if (k == cue.ListKind || k == cue.BottomKind) && walkList(v, tmpl, at, add) {
		return
	}
	if k == cue.StructKind || k == cue.BottomKind {
		if it, err := v.Fields(cue.Optional(true)); err == nil {
			for it.Next() {
				sel := it.Selector()
				p := append(slices.Clone(at), sel.Unquoted())
				// The closedness of the template, asked of CUE: the unified value has lost it at a conflict.
				if !tmpl.Allows(sel) {
					add(p, "field not allowed", cue.Value{})
					continue
				}
				sub := field(tmpl, sel)
				switch sel.ConstraintType() {
				case cue.OptionalConstraint:
					continue
				case cue.RequiredConstraint:
					add(p, "field is required but not present", sub)
					continue
				}
				walk(it.Value(), sub, p, add)
			}
			return
		}
	}
	for _, e := range cueerrors.Errors(v.Validate(cue.Concrete(true))) {
		format, args := e.Msg()
		add(at, fmt.Sprintf(format, args...), tmpl)
	}
}

// elements gives the elements of the list v; none for any other value. A list with a wrong element is an error for CUE, and
// then its elements come as fields.
func elements(v cue.Value) []cue.Value {
	var out []cue.Value
	if it, err := v.List(); err == nil {
		for it.Next() {
			out = append(out, it.Value())
		}
		return out
	}
	it, err := v.Fields()
	for err == nil && it.Next() {
		if it.Selector().LabelType() != cue.IndexLabel {
			return nil
		}
		out = append(out, it.Value())
	}
	return out
}

// walkList walks each element of the list v. false: v is no list, or its elements are right and the list is not, such as
// one that is too short.
func walkList(v, tmpl cue.Value, at []string, add func([]string, string, cue.Value)) bool {
	found := false
	for i, e := range elements(v) {
		sub := tmpl.LookupPath(cue.MakePath(cue.Index(i)))
		if !sub.Exists() {
			sub = tmpl.LookupPath(cue.MakePath(cue.AnyIndex))
		}
		walk(e, sub, append(slices.Clone(at), strconv.Itoa(i)), func(p []string, m string, t cue.Value) {
			found = true
			add(p, m, t)
		})
	}
	return found
}

// field gives the template's field for a selector, whether the template marks it required, optional or neither.
func field(tmpl cue.Value, sel cue.Selector) cue.Value {
	for _, s := range []cue.Selector{sel, sel.Required(), sel.Optional()} {
		if f := tmpl.LookupPath(cue.MakePath(s)); f.Exists() {
			return f
		}
	}
	return tmpl.LookupPath(cue.MakePath(sel))
}

// lookup gives the item's value at a path as JSON, and whether the item has one.
func lookup(item map[string]any, p []string) (string, bool) {
	var cur any = item
	for _, k := range p {
		if l, ok := cur.([]any); ok {
			i, err := strconv.Atoi(k)
			if err != nil || i >= len(l) {
				return "", false
			}
			cur = l[i]
			continue
		}
		m, ok := cur.(map[string]any)
		if !ok {
			return "", false
		}
		if cur, ok = m[k]; !ok {
			return "", false
		}
	}
	b, err := json.Marshal(cur)
	if err != nil {
		return fmt.Sprint(cur), true
	}
	return string(b), true
}

// allowed gives what a template allows at a field, on one line and short.
func allowed(v cue.Value) string {
	if !v.Exists() {
		return ""
	}
	s := strings.Join(strings.Fields(fmt.Sprint(v)), " ")
	// CUE prints string & !="" as !="": name the kind before a bare bound or pattern.
	for _, op := range []string{"!=", "=~", "!~", "<", ">"} {
		if strings.HasPrefix(s, op) {
			s = v.IncompleteKind().String() + " & " + s
			break
		}
	}
	if len(s) > 160 {
		s = s[:157] + "..."
	}
	return s
}

// Findings turns the problems of the item at p into findings of one value (Q5). The rules are items.field-value,
// items.field-unknown and items.field-missing, all errors; the id is <rule>@<p>#<field>, with "-" for a
// space. line gives the line of a field in the file, 0 for none; it may be nil.
func Findings(p, template string, ps []Problem, line func(field string) int) []msg.Finding {
	out := make([]msg.Finding, 0, len(ps))
	for _, pr := range ps {
		rule := map[string]string{KindValue: string(errid.ItemsFieldValue), KindUnknown: string(errid.ItemsFieldUnknown), KindMissing: string(errid.ItemsFieldMissing)}[pr.Kind]
		f := msg.Finding{ID: rule + "@" + p + "#" + strings.ReplaceAll(pr.Field, " ", "-"), Rule: rule,
			Severity: "error", Path: p, Link: "se help " + rule}
		if line != nil {
			f.Line = line(pr.Field)
		}
		switch pr.Kind {
		case KindUnknown:
			f.Cause = "the template " + template + " has no field " + pr.Field
			f.Expectation = "an item has only the fields of its template"
			f.Remedy = "remove " + pr.Field + " from " + p + ", or name a template that has it"
		case KindMissing:
			f.Cause = pr.Field + " is missing; the template " + template + " requires it"
			f.Expectation = "an item has every field that its template requires"
			f.Remedy = "add " + pr.Field + " to the front matter of " + p
			if sec, ok := strings.CutPrefix(pr.Field, "body.sections."); ok && !strings.Contains(sec, ".") {
				f.Remedy = "add the section \"## " + sec + "\" to " + p
			}
		default:
			f.Cause = pr.Field + " is " + pr.Got + "; the template " + template + " allows " + pr.Allowed
			f.Expectation = "each field has a value that its template allows"
			f.Remedy = "set " + pr.Field + " in " + p + " to a value that " + template + " allows: " + pr.Allowed
		}
		out = append(out, f)
	}
	return out
}
