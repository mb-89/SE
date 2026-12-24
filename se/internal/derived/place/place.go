// Package place finds a place in a document and in the template of it. A path has the keys and the list indices of a JSON
// Pointer (RFC 6901): a string for a key, an int for an index. No function changes the document it gets. It is of no module, for the
// gate of the documents (sedoc) and the widgets of the forms (pages) both read a field with it.
package place

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	cuejson "cuelang.org/go/encoding/json"
)

var (
	escapes   = strings.NewReplacer("~", "~0", "/", "~1")
	unescapes = strings.NewReplacer("~1", "/", "~0", "~")
)

// Escape gives a key as a JSON Pointer writes it.
func Escape(key string) string { return escapes.Replace(key) }

// Pointer gives the path p as a JSON Pointer.
func Pointer(p []any) string {
	var b strings.Builder
	for _, s := range p {
		b.WriteString("/" + Escape(fmt.Sprint(s)))
	}
	return b.String()
}

// Names gives the keys and indices of the JSON Pointer ptr.
func Names(ptr string) []string {
	if ptr == "" {
		return nil
	}
	ns := strings.Split(strings.TrimPrefix(ptr, "/"), "/")
	for i, n := range ns {
		ns[i] = unescapes.Replace(n)
	}
	return ns
}

// Get gives the value at the path p of v, whose indices may be texts, as Names gives them.
func Get[S any](v any, p []S) (any, error) {
	for _, s := range p {
		n := fmt.Sprint(s)
		switch x := v.(type) {
		case map[string]any:
			e, ok := x[n]
			if !ok {
				return nil, fmt.Errorf("no member %q", n)
			}
			v = e
		case []any:
			i, err := Index(n, len(x), false)
			if err != nil {
				return nil, err
			}
			v = x[i]
		default:
			return nil, fmt.Errorf("nothing at %q", n)
		}
	}
	return v, nil
}

// Index reads the index of a list with n entries; for an add, "-" and n are its end.
func Index(s string, n int, add bool) (int, error) {
	if add && s == "-" {
		return n, nil
	}
	i, err := strconv.Atoi(s)
	if err != nil || i < 0 || (s != "0" && strings.HasPrefix(s, "0")) {
		return 0, fmt.Errorf("%q is no array index", s)
	}
	if i > n || (!add && i == n) {
		return 0, fmt.Errorf("the index %d is out of the array of %d", i, n)
	}
	return i, nil
}

// In gives the path of doc that names spells: an index where doc has a list.
func In(doc any, names []string) []any {
	var p []any
	for _, n := range names {
		held, _ := Get(doc, p)
		if i, err := strconv.Atoi(n); err == nil {
			if _, ok := held.([]any); ok {
				p = append(p, i)
				continue
			}
		}
		p = append(p, n)
	}
	return p
}

// OfError gives the path of doc that a CUE error names: CUE begins with the definition, and quotes a name that is no word.
func OfError(doc any, names []string) []any {
	for len(names) > 0 && strings.HasPrefix(names[0], "#") {
		names = names[1:]
	}
	names = slices.Clone(names)
	for i, n := range names {
		if q, err := strconv.Unquote(n); err == nil {
			names[i] = q
		}
	}
	return In(doc, names)
}

// Without gives v without the value at the path p; the rest is shared, not copied. An object in a list leaves {} there, so
// that the others keep their index.
func Without(v any, p []any) any {
	if len(p) == 0 {
		return nil
	}
	switch x := v.(type) {
	case map[string]any:
		k, _ := p[0].(string)
		e, ok := x[k]
		if !ok {
			return v
		}
		out := maps.Clone(x)
		if len(p) == 1 {
			delete(out, k)
		} else {
			out[k] = Without(e, p[1:])
		}
		return out
	case []any:
		i, ok := p[0].(int)
		if !ok || i < 0 || i >= len(x) {
			return v
		}
		out := slices.Clone(x)
		if len(p) > 1 {
			out[i] = Without(x[i], p[1:])
		} else if _, isMap := x[i].(map[string]any); isMap {
			out[i] = map[string]any{}
		} else {
			out = slices.Delete(out, i, i+1)
		}
		return out
	}
	return v
}

// Value gives v, read from JSON, as a value of CUE: a number stays an integer.
func Value(ctx *cue.Context, v any) cue.Value {
	b, err := json.Marshal(v)
	if err == nil {
		if x, err := cuejson.Extract("", b); err == nil { // not CompileBytes: a context keeps every source compiled in it
			return ctx.BuildExpr(x)
		}
	}
	return ctx.CompileString("_|_")
}

// Fields gives the names of the fields that the struct v has or allows, in the order of the template.
func Fields(v cue.Value) []string {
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

// At gives what the template or the value v has or allows at the path p. Where a list has no entry of that index, it is what
// each entry may be.
func At(v cue.Value, p []any) cue.Value {
	for _, s := range p {
		i, ok := s.(int)
		if !ok {
			f, _ := Field(v, s.(string))
			if !f.Exists() { // a name that only a pattern of the template allows, such as the key of a mark
				f = v.LookupPath(cue.MakePath(cue.Str(s.(string)).Optional()))
			}
			v = f
		} else if e := v.LookupPath(cue.MakePath(cue.Index(i))); e.Exists() {
			v = e
		} else {
			v = v.LookupPath(cue.MakePath(cue.AnyIndex))
		}
	}
	return v
}
