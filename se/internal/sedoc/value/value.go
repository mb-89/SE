// Package value holds the parts that the write gate and the widgets of a form share: the places of a JSON value, and what a
// template says of a value.
package value

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	cuejson "cuelang.org/go/encoding/json"
)

// A path is the keys and list indices (string and int) of a place. No function here changes the value it gets.

// Get gives the value at the path p of v, and whether there is one.
func Get(v any, p []any) (any, bool) {
	for _, s := range p {
		switch x := v.(type) {
		case map[string]any:
			k, _ := s.(string)
			e, ok := x[k]
			if !ok {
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

// With gives v with x at the path p; an object on the way that is not there is made.
func With(v any, p []any, x any) any {
	if len(p) == 0 {
		return x
	}
	if i, ok := p[0].(int); ok {
		l, _ := v.([]any)
		out := slices.Clone(l)
		if i < len(out) {
			out[i] = With(out[i], p[1:], x)
		}
		return out
	}
	m, _ := v.(map[string]any)
	out := maps.Clone(m)
	if out == nil {
		out = map[string]any{}
	}
	k, _ := p[0].(string)
	out[k] = With(out[k], p[1:], x)
	return out
}

// Without gives v without the value at the path p; the rest is shared, not copied. An object in a list leaves {} there, so
// that the others keep their index; a plain entry gives its place to the next one.
func Without(v any, p []any) any {
	if len(p) == 0 {
		return nil
	}
	if _, ok := Get(v, p); !ok {
		return v
	}
	up, last := p[:len(p)-1], p[len(p)-1]
	switch held, _ := Get(v, up); x := held.(type) {
	case map[string]any:
		out := maps.Clone(x)
		delete(out, last.(string))
		return With(v, up, out)
	case []any:
		i := last.(int)
		if _, isMap := x[i].(map[string]any); isMap {
			return With(v, p, map[string]any{})
		}
		return With(v, up, slices.Delete(slices.Clone(x), i, i+1))
	}
	return v
}

// In gives the path of v that names spells, without the definition that a CUE path starts with.
func In(v any, names []string) []any {
	var p []any
	for i, n := range names {
		if i == 0 && strings.HasPrefix(n, "#") {
			continue
		}
		switch held, _ := Get(v, p); x := held.(type) {
		case []any:
			if j, err := strconv.Atoi(n); err == nil {
				p = append(p, j)
				continue
			}
		case map[string]any:
			if _, has := x[n]; has {
				p = append(p, n)
				continue
			}
		}
		if q, err := strconv.Unquote(n); err == nil { // CUE quotes a name that is no word
			n = q
		}
		p = append(p, n)
	}
	return p
}

// Escape writes a key as a token of a JSON Pointer (RFC 6901), and Unescape reads it.
func Escape(key string) string {
	return strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}

func Unescape(token string) string {
	return strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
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

// Tokens gives the names in the JSON Pointer p.
func Tokens(p string) []string {
	if p == "" {
		return nil
	}
	ts := strings.Split(strings.TrimPrefix(p, "/"), "/")
	for i, t := range ts {
		ts[i] = Unescape(t)
	}
	return ts
}

// Of gives v, which came from JSON, as a value of CUE beside schema: a number stays an integer.
func Of(schema cue.Value, v any) cue.Value {
	b, err := json.Marshal(v)
	if err == nil {
		x, no := cuejson.Extract("", b) // not CompileBytes: a context keeps every source compiled in it
		if no == nil {
			return schema.Context().BuildExpr(x)
		}
	}
	return schema.Context().CompileString("_|_")
}

// At gives what the template v has or allows at the path p, whatever a document holds there.
func At(v cue.Value, p []any) cue.Value {
	for _, s := range p {
		switch x := s.(type) {
		case string:
			v = Field(v, x)
		case int:
			v = Entry(v, x)
		}
	}
	return v
}

// Field gives what v allows in the field name: a required or an optional one included.
func Field(v cue.Value, name string) cue.Value {
	s := cue.Str(name)
	for _, s := range []cue.Selector{s, s.Required(), s.Optional()} {
		if f := v.LookupPath(cue.MakePath(s)); f.Exists() {
			return f
		}
	}
	return v.LookupPath(cue.MakePath(s))
}

// Entry gives what v has for the entry i of a list.
func Entry(v cue.Value, i int) cue.Value {
	if e := v.LookupPath(cue.MakePath(cue.Index(i))); e.Exists() {
		return e
	}
	return v.LookupPath(cue.MakePath(cue.AnyIndex))
}

// Names gives the names of the fields that v has or allows, in the template's order.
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

// Filled gives v without its empty texts, lists and maps.
func Filled(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			if e = Filled(e); e != nil {
				out[k] = e
			}
		}
		if len(out) > 0 {
			return out
		}
		return nil
	case []any:
		if len(x) == 0 {
			return nil
		}
	case string:
		if strings.TrimSpace(x) == "" {
			return nil
		}
	}
	return v
}
