package widgets

// The places of a document: a path has the keys and list indices of a JSON Pointer (RFC 6901). No function changes the
// document it gets.

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// get gives the value at the path p of v, and whether there is one.
func get(v any, p []any) (any, bool) {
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

// without gives v without the value at the path p. An item of a list leaves {} there, so that the others keep their
// index; a list with a wrong plain entry is left out whole.
func without(v any, p []any) any {
	if len(p) == 0 {
		return map[string]any{}
	}
	if old, ok := get(v, p); !ok {
		return v
	} else if _, isEntry := p[len(p)-1].(int); isEntry {
		if _, isMap := old.(map[string]any); !isMap {
			return without(v, p[:len(p)-1])
		}
		return with(v, p, map[string]any{})
	}
	held, _ := get(v, p[:len(p)-1])
	out := maps.Clone(held.(map[string]any)) // the value has a key, so an object holds it
	delete(out, p[len(p)-1].(string))
	return with(v, p[:len(p)-1], out)
}

// with gives v with x at the path p; an object on the way that is not there is made.
func with(v any, p []any, x any) any {
	if len(p) == 0 {
		return x
	}
	if i, ok := p[0].(int); ok {
		l, _ := v.([]any)
		out := slices.Clone(l)
		if i < len(out) {
			out[i] = with(out[i], p[1:], x)
		}
		return out
	}
	m, _ := v.(map[string]any)
	out := maps.Clone(m)
	if out == nil {
		out = map[string]any{}
	}
	k, _ := p[0].(string)
	out[k] = with(out[k], p[1:], x)
	return out
}

// place reads the JSON Pointer ptr as a path of doc, and says whether doc holds something there.
func place(doc any, ptr string) ([]any, bool) {
	if ptr == "" {
		return nil, true
	}
	unescape := strings.NewReplacer("~1", "/", "~0", "~")
	var names []string
	for _, s := range strings.Split(strings.TrimPrefix(ptr, "/"), "/") {
		names = append(names, unescape.Replace(s))
	}
	p := pathIn(doc, names)
	_, ok := get(doc, p)
	return p, ok
}

// pathIn gives the path of doc that names spells, without the definition that a CUE path starts with.
func pathIn(doc any, names []string) []any {
	var p []any
	for i, n := range names {
		if i == 0 && strings.HasPrefix(n, "#") {
			continue
		}
		held, _ := get(doc, p)
		if _, ok := held.([]any); ok {
			if j, err := strconv.Atoi(n); err == nil {
				p = append(p, j)
				continue
			}
		}
		p = append(p, n)
	}
	return p
}

// pointer gives the path p as a JSON Pointer.
func pointer(p []any) string {
	escape := strings.NewReplacer("~", "~0", "/", "~1")
	var b strings.Builder
	for _, s := range p {
		b.WriteByte('/')
		switch x := s.(type) {
		case string:
			b.WriteString(escape.Replace(x))
		case int:
			b.WriteString(strconv.Itoa(x))
		}
	}
	return b.String()
}
