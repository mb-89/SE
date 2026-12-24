// Package docpath reads the places of a document and of its template. A path has the keys and the list indices of a JSON
// Pointer (RFC 6901). No function changes the document that it gets: what does not change is shared with the result.
package docpath

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	cuejson "cuelang.org/go/encoding/json"
)

// Escape gives a name as a JSON Pointer writes it.
func Escape(name string) string {
	return strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
}

// Tokens gives the names and indices of the JSON Pointer ptr.
func Tokens(ptr string) []string {
	if ptr == "" {
		return nil
	}
	ts := strings.Split(strings.TrimPrefix(ptr, "/"), "/")
	for i, t := range ts {
		ts[i] = strings.ReplaceAll(strings.ReplaceAll(t, "~1", "/"), "~0", "~")
	}
	return ts
}

// Pointer gives the path p as a JSON Pointer.
func Pointer(p []any) string {
	var b strings.Builder
	for _, s := range p {
		b.WriteByte('/')
		switch x := s.(type) {
		case string:
			b.WriteString(Escape(x))
		case int:
			b.WriteString(strconv.Itoa(x))
		}
	}
	return b.String()
}

// Path gives the path of doc that names spells: a list index as an int.
func Path(doc any, names []string) []any {
	var p []any
	for _, n := range names {
		held, _ := Get(doc, p)
		if _, ok := held.([]any); ok {
			if i, err := strconv.Atoi(n); err == nil {
				p = append(p, i)
				continue
			}
		}
		p = append(p, n)
	}
	return p
}

// Blamed gives the path of doc that the path of a CUE error names, without the definition that it starts with.
func Blamed(doc any, names []string) []any {
	for len(names) > 0 && strings.HasPrefix(names[0], "#") {
		names = names[1:]
	}
	var p []any
	for _, n := range names {
		held, _ := Get(doc, p)
		q, err := strconv.Unquote(n)
		if _, has := Get(held, []any{n}); err == nil && !has { // CUE quotes a name that is no word; a key can have quotes of its own
			n = q
		}
		p = append(p, Path(held, []string{n})...)
	}
	return p
}

// Get gives the value at the path p of v, and whether there is one.
func Get(v any, p []any) (any, bool) {
	for _, s := range p {
		switch x := v.(type) {
		case map[string]any:
			k, isName := s.(string)
			e, ok := x[k]
			if !ok || !isName {
				return nil, false
			}
			v = e
		case []any:
			i, ok := s.(int)
			if !ok || i < 0 || i >= len(x) {
				return nil, false
			}
			v = x[i]
		default:
			return nil, false
		}
	}
	return v, true
}

// Under gives the value at the JSON Pointer ptr of v, and whether there is one.
func Under(v any, ptr string) (any, bool) { return Get(v, Path(v, Tokens(ptr))) }

// Without gives v without the value at the path p. An object in a list leaves {} there, so that the others keep their index.
func Without(v any, p []any) any {
	old, ok := Get(v, p)
	if !ok {
		return v
	}
	if len(p) == 0 {
		return nil
	}
	up, last := p[:len(p)-1], p[len(p)-1]
	held, _ := Get(v, up)
	if m, ok := held.(map[string]any); ok {
		m = maps.Clone(m)
		delete(m, last.(string))
		return With(v, up, m)
	}
	if _, isMap := old.(map[string]any); isMap {
		return With(v, p, map[string]any{})
	}
	return With(v, up, slices.Delete(slices.Clone(held.([]any)), last.(int), last.(int)+1))
}

// With gives v with x at the path p; an object on the way that is not there is made.
func With(v any, p []any, x any) any {
	if len(p) == 0 {
		return x
	}
	if i, ok := p[0].(int); ok {
		l, _ := v.([]any)
		if l = slices.Clone(l); i < len(l) {
			l[i] = With(l[i], p[1:], x)
		}
		return l
	}
	m, _ := v.(map[string]any)
	if m = maps.Clone(m); m == nil {
		m = map[string]any{}
	}
	k, _ := p[0].(string)
	m[k] = With(m[k], p[1:], x)
	return m
}

// Value gives v, read from JSON, as a value of CUE: a number stays an integer.
func Value(ctx *cue.Context, v any) cue.Value {
	b, err := json.Marshal(v)
	if err != nil {
		return ctx.CompileString("_|_")
	}
	x, err := cuejson.Extract("", b) // not CompileBytes: a context keeps every source compiled in it
	if err != nil {
		return ctx.CompileString("_|_")
	}
	return ctx.BuildExpr(x)
}

// Names gives the names of the fields that v has or allows, in the order of the template.
func Names(v cue.Value) []string {
	var out []string
	if it, err := v.Fields(cue.Optional(true)); v.Exists() && err == nil {
		for it.Next() {
			if it.Selector().LabelType() == cue.StringLabel {
				out = append(out, it.Selector().Unquoted())
			}
		}
	}
	return out
}

// Field gives the field name of the struct v and its mark: 0, or that it is required or optional.
func Field(v cue.Value, name string) (cue.Value, cue.SelectorType) {
	s := cue.Str(name)
	if f := v.LookupPath(cue.MakePath(s)); f.Exists() {
		return f, 0
	}
	if it, err := v.Fields(cue.Optional(true)); err == nil { // a path with a ! also finds a field with a ?
		for it.Next() {
			if it.Selector().LabelType() == cue.StringLabel && it.Selector().Unquoted() == name {
				return it.Value(), it.FieldType().ConstraintType()
			}
		}
	}
	return v.LookupPath(cue.MakePath(s)), 0
}

// At gives what v has or allows at the path p; of a list that has no such entry, what an entry may be.
func At(v cue.Value, p []any) cue.Value {
	for _, s := range p {
		switch x := s.(type) {
		case string:
			f, _ := Field(v, x)
			if may := v.LookupPath(cue.MakePath(cue.Str(x).Optional())); !f.Exists() && may.Exists() { // a pattern allows it
				f = may
			}
			v = f
		case int:
			e := v.LookupPath(cue.MakePath(cue.Index(x)))
			if !e.Exists() {
				e = v.LookupPath(cue.MakePath(cue.AnyIndex))
			}
			v = e
		}
	}
	return v
}
