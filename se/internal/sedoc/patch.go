package sedoc

// JSON Patch (RFC 6902) on JSON Pointer (RFC 6901), with the operations an agent needs (SET1.1, D7): add, remove,
// replace and test. A patch applies all or nothing: it works on a copy.

import (
	"encoding/json"
	"errors"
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
		switch o.Op {
		case "test":
			if o.Path == HashPath {
				if o.Value != hash {
					err = fmt.Errorf("the base hash is %v; the document's hash is %s: read it again with doc/get", o.Value, hash)
				}
				break
			}
			var got any
			if got, err = get(out, o.Path); err == nil && !reflect.DeepEqual(clone(got), clone(o.Value)) {
				err = fmt.Errorf("the value at %s is not the one the test gives", o.Path)
			}
		case "add", "replace", "remove":
			var ts []string
			if ts, err = tokens(o.Path); err == nil {
				if len(ts) == 0 && o.Op == "remove" {
					err = errors.New("the whole document cannot be removed")
				} else {
					out, err = change(out, ts, o)
				}
			}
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

// get gives the value at the pointer p of doc.
func get(doc any, p string) (any, error) {
	ts, err := tokens(p)
	for _, t := range ts {
		if err != nil {
			break
		}
		switch x := doc.(type) {
		case map[string]any:
			var ok bool
			if doc, ok = x[t]; !ok {
				err = fmt.Errorf("no member %q", t)
			}
		case []any:
			var i int
			if i, err = index(t, len(x), false); err == nil {
				doc = x[i]
			}
		default:
			err = fmt.Errorf("nothing at %q", t)
		}
	}
	if err != nil {
		return nil, err
	}
	return doc, nil
}

// change does the add, replace or remove o at the tokens ts of cur, and gives the new cur.
func change(cur any, ts []string, o Op) (any, error) {
	if len(ts) == 0 {
		return clone(o.Value), nil
	}
	t, rest := ts[0], ts[1:]
	last := len(rest) == 0
	switch x := cur.(type) {
	case map[string]any:
		v, ok := x[t]
		if !ok && !(last && o.Op == "add") {
			return nil, fmt.Errorf("no member %q", t)
		}
		if last && o.Op == "remove" {
			delete(x, t)
			return x, nil
		}
		nv, err := change(v, rest, o)
		if err != nil {
			return nil, err
		}
		x[t] = nv
		return x, nil
	case []any:
		i, err := index(t, len(x), last && o.Op == "add")
		if err != nil {
			return nil, err
		}
		switch {
		case last && o.Op == "add":
			return append(x[:i], append([]any{clone(o.Value)}, x[i:]...)...), nil
		case last && o.Op == "remove":
			return append(x[:i], x[i+1:]...), nil
		}
		nv, err := change(x[i], rest, o)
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

// clone copies a JSON value deeply, as decode gives JSON: float64 numbers, maps and lists of any.
func clone(v any) any {
	b, _ := json.Marshal(v)
	out, _ := decode(b)
	return out
}

// At gives the value at the JSON Pointer p of doc, or an error for a place that it does not have.
func At(doc any, p string) (any, error) { return get(doc, p) }
