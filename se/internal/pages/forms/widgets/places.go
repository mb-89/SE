package widgets

import (
	"maps"
	"slices"

	"se/internal/derived/place"
)

// without gives v without the value at the path p; a list with a wrong plain entry is left out whole.
func without(v any, p []any) any {
	if len(p) > 0 {
		if old, err := place.Get(v, p); err != nil {
			return v
		} else if _, isMap := old.(map[string]any); !isMap {
			if _, isEntry := p[len(p)-1].(int); isEntry {
				p = p[:len(p)-1]
			}
		}
	}
	if len(p) == 0 {
		return map[string]any{}
	}
	return place.Without(v, p)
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
