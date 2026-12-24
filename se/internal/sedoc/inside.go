package sedoc

import (
	"slices"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/errors"

	"se/internal/sedoc/within"
)

// CUE names a list or an object with a wrong value in it as one wrong place. This file goes into it, so that the error
// stands at the element or the field that is wrong.

// place is a wrong place below another one: its path, and the message of CUE.
type place struct {
	at  []any
	msg string
}

// inside gives the wrong places in the value v at the path p of the instance; none when the value itself is wrong, such
// as a list that is too short.
func (t *Template) inside(p []any, v any) []place {
	switch v.(type) {
	case []any, map[string]any:
	default:
		return nil
	}
	tmpl := within.At(t.schema, p)
	if !tmpl.Exists() {
		return nil
	}
	var out []place
	walk(tmpl.Unify(within.Value(t.ctx, v)), tmpl, p, func(at []any, msg string) {
		if len(at) > len(p) && !slices.ContainsFunc(out, func(o place) bool { return within.Pointer(o.at) == within.Pointer(at) }) {
			out = append(out, place{at, msg}) // a disjunction gives one message per choice
		}
	})
	return out
}

// walk calls add for each place of v that the template tmpl does not allow. It goes into an object field by field and into
// a list element by element; any other value is validated as a whole.
func walk(v, tmpl cue.Value, at []any, add func([]any, string)) {
	err := v.Validate(cue.Concrete(true))
	if err == nil {
		return
	}
	k := v.IncompleteKind()
	if (k == cue.ListKind || k == cue.BottomKind) && walkList(v, tmpl, at, add) {
		return
	}
	if k == cue.StructKind || k == cue.BottomKind {
		if it, no := v.Fields(cue.Optional(true)); no == nil {
			for it.Next() {
				sel := it.Selector()
				if sel.LabelType() != cue.StringLabel { // the element of a list where the template wants another value: the place itself is wrong
					add(at, errors.Errors(err)[0].Error())
					return
				}
				p := append(slices.Clone(at), any(sel.Unquoted()))
				if !tmpl.Allows(sel) { // asked of the template: the unified value has lost its closedness at a conflict
					add(p, "field not allowed")
					continue
				}
				switch sel.ConstraintType() {
				case cue.OptionalConstraint:
				case cue.RequiredConstraint:
					add(p, "field is required but not present")
				default:
					walk(it.Value(), within.At(tmpl, []any{sel.Unquoted()}), p, add)
				}
			}
			return
		}
	}
	add(at, errors.Errors(err)[0].Error())
}

// walkList walks each element of the list v. false: v is no list, or its elements are right and the list is not.
func walkList(v, tmpl cue.Value, at []any, add func([]any, string)) bool {
	found := false
	for i, e := range elements(v) {
		sub := tmpl.LookupPath(cue.MakePath(cue.Index(i)))
		if !sub.Exists() {
			sub = tmpl.LookupPath(cue.MakePath(cue.AnyIndex))
		}
		walk(e, sub, append(slices.Clone(at), any(i)), func(p []any, m string) {
			found = true
			add(p, m)
		})
	}
	return found
}

// elements gives the elements of the list v; none for any other value. A list with a wrong element is an error for CUE,
// and then its elements come as fields.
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
