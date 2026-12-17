package sedoc

// JSON Patch (RFC 6902) on JSON Pointer (RFC 6901), with the operations an agent needs (SET1.1, D7): add, remove,
// replace and test. A patch applies all or nothing: it works on a copy.

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Op is one operation of a patch.
type Op struct {
	Op    string `json:"op"`
	Path  string `json:"path"`
	Value any    `json:"value,omitempty"`
}

// HashPath is the pointer of the instance's hash: a test on it checks the base of a patch (D7).
const HashPath = "/_hash"

// Apply applies ops to a copy of doc and gives the result, or the first operation that fails and why. hash is the
// hash of doc, which a test on HashPath compares.
func Apply(doc any, ops []Op, hash string) (any, error) {
	out := clone(doc)
	for i, o := range ops {
		var err error
		switch {
		case o.Op == "test" && o.Path == HashPath:
			if o.Value != hash {
				err = fmt.Errorf("the base hash is %v; the document's hash is %s: read it again with doc/get", o.Value, hash)
			}
		case o.Op == "test":
			var got any
			if got, err = get(out, o.Path); err == nil && !reflect.DeepEqual(normal(got), normal(o.Value)) {
				err = fmt.Errorf("the value at %s is not the one the test gives", o.Path)
			}
		case o.Op == "add", o.Op == "replace", o.Op == "remove":
			out, err = change(out, o)
		default:
			err = fmt.Errorf("the operation %q is not one of add, remove, replace, test", o.Op)
		}
		if err != nil {
			return nil, fmt.Errorf("operation %d (%s %s): %w", i+1, o.Op, o.Path, err)
		}
	}
	return out, nil
}

// tokens splits a JSON Pointer into its reference tokens.
func tokens(p string) ([]string, error) {
	if p == "" {
		return nil, nil
	}
	if !strings.HasPrefix(p, "/") {
		return nil, fmt.Errorf("the pointer %q does not start with /", p)
	}
	ts := strings.Split(p[1:], "/")
	for i, t := range ts {
		ts[i] = strings.ReplaceAll(strings.ReplaceAll(t, "~1", "/"), "~0", "~")
	}
	return ts, nil
}

func get(doc any, p string) (any, error) {
	ts, err := tokens(p)
	if err != nil {
		return nil, err
	}
	cur := doc
	for _, t := range ts {
		switch x := cur.(type) {
		case map[string]any:
			v, ok := x[t]
			if !ok {
				return nil, fmt.Errorf("no member %q", t)
			}
			cur = v
		case []any:
			i, err := index(t, len(x), false)
			if err != nil {
				return nil, err
			}
			cur = x[i]
		default:
			return nil, fmt.Errorf("nothing at %q", t)
		}
	}
	return cur, nil
}

// change does add, replace or remove at o.Path and gives the new document.
func change(doc any, o Op) (any, error) {
	ts, err := tokens(o.Path)
	if err != nil {
		return nil, err
	}
	if len(ts) == 0 {
		if o.Op == "remove" {
			return nil, fmt.Errorf("the whole document cannot be removed")
		}
		return normal(o.Value), nil
	}
	return set(doc, ts, o)
}

func set(cur any, ts []string, o Op) (any, error) {
	t := ts[0]
	last := len(ts) == 1
	switch x := cur.(type) {
	case map[string]any:
		v, ok := x[t]
		if last {
			switch {
			case o.Op == "remove" || o.Op == "replace":
				if !ok {
					return nil, fmt.Errorf("no member %q", t)
				}
			}
			if o.Op == "remove" {
				delete(x, t)
			} else {
				x[t] = normal(o.Value)
			}
			return x, nil
		}
		if !ok {
			return nil, fmt.Errorf("no member %q", t)
		}
		nv, err := set(v, ts[1:], o)
		if err != nil {
			return nil, err
		}
		x[t] = nv
		return x, nil
	case []any:
		if last {
			i, err := index(t, len(x), o.Op == "add")
			if err != nil {
				return nil, err
			}
			switch o.Op {
			case "add":
				x = append(x[:i], append([]any{normal(o.Value)}, x[i:]...)...)
			case "replace":
				x[i] = normal(o.Value)
			case "remove":
				x = append(x[:i], x[i+1:]...)
			}
			return x, nil
		}
		i, err := index(t, len(x), false)
		if err != nil {
			return nil, err
		}
		nv, err := set(x[i], ts[1:], o)
		if err != nil {
			return nil, err
		}
		x[i] = nv
		return x, nil
	}
	return nil, fmt.Errorf("nothing at %q", t)
}

// index reads an array index; "-" is the end for an add.
func index(t string, n int, add bool) (int, error) {
	if add && t == "-" {
		return n, nil
	}
	i, err := strconv.Atoi(t)
	if err != nil || i < 0 || (t != "0" && strings.HasPrefix(t, "0")) {
		return 0, fmt.Errorf("%q is no array index", t)
	}
	if i > n || (!add && i == n) {
		return 0, fmt.Errorf("the index %d is out of the array of %d", i, n)
	}
	return i, nil
}

// clone copies a JSON value deeply.
func clone(v any) any {
	b, _ := json.Marshal(v)
	out, _ := decode(b)
	return out
}

// normal gives v as decode gives JSON: float64 numbers, maps and lists of any.
func normal(v any) any { return clone(v) }
