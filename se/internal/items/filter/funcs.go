package filter

// This file holds the table of the functions and methods that SE runs (help.obsidian.md/bases/functions): per name
// and receiver type, the number of args and the code. The functions of the Bases pages that SE does not run are
// unrunGlobals and unrunMethods.

import (
	"errors"
	"maps"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// key is a function: its receiver type ("" for a global function, "any" for a method of every type) and its name.
type key struct{ recv, name string }

// function runs one function over its receiver x and its args a. It takes least to most args; most -1 is any.
type function struct {
	least, most int
	run         func(e *env, x any, a []any) (any, error)
}

// runs tells whether SE runs the global function (recv "") or a method (recv "any") of that name.
func runs(recv, name string) bool {
	for k := range functions() {
		if k.name == name && (k.recv == "") == (recv == "") {
			return true
		}
	}
	return name == "if" && recv == "" || listed("filter map reduce", name) && recv != ""
}

func functions() map[key]function {
	return map[key]function{
		// Global functions; if() runs in call.
		{"", "list"}: {0, -1, func(e *env, x any, a []any) (any, error) {
			if len(a) == 0 {
				return []any{}, nil
			}
			if l, ok := a[0].([]any); ok {
				return l, nil
			}
			return []any{a[0]}, nil
		}},
		{"", "number"}: {1, 1, func(e *env, x any, a []any) (any, error) { return number(a[0]) }},
		{"", "link"}: {1, 2, func(e *env, x any, a []any) (any, error) {
			return Link{Path: e.pathOf(a[0]), Display: toString(arg(a, 1))}, nil
		}},
		{"", "file"}: {1, -1, func(e *env, x any, a []any) (any, error) { return fileAt{e.pathOf(a[0])}, nil }},
		{"", "max"}:  {1, -1, func(e *env, x any, a []any) (any, error) { return best(a, 1) }},
		{"", "min"}:  {1, -1, func(e *env, x any, a []any) (any, error) { return best(a, -1) }},

		// The methods of every type.
		{"any", "isEmpty"}: {0, 0, func(e *env, x any, a []any) (any, error) {
			l, list := x.([]any)
			m, object := x.(map[string]any)
			return x == nil || x == "" || list && len(l) == 0 || object && len(m) == 0, nil
		}},
		{"any", "isTruthy"}: {0, 0, func(e *env, x any, a []any) (any, error) { return truthy(x), nil }},
		{"any", "isType"}: {1, 1, func(e *env, x any, a []any) (any, error) {
			return toString(a[0]) == typeOf(x), nil
		}},
		{"any", "toString"}: {0, 0, func(e *env, x any, a []any) (any, error) { return toString(x), nil }},

		// Texts.
		{"string", "contains"}: {1, 1, func(e *env, x any, a []any) (any, error) {
			return strings.Contains(x.(string), toString(a[0])), nil
		}},
		{"string", "startsWith"}: {1, 1, func(e *env, x any, a []any) (any, error) {
			return strings.HasPrefix(x.(string), toString(a[0])), nil
		}},
		{"string", "endsWith"}: {1, 1, func(e *env, x any, a []any) (any, error) {
			return strings.HasSuffix(x.(string), toString(a[0])), nil
		}},
		{"string", "containsAll"}: {0, -1, func(e *env, x any, a []any) (any, error) {
			return !slices.ContainsFunc(texts(a), func(w string) bool { return !strings.Contains(x.(string), w) }), nil
		}},
		{"string", "containsAny"}: {0, -1, func(e *env, x any, a []any) (any, error) {
			return slices.ContainsFunc(texts(a), func(w string) bool { return strings.Contains(x.(string), w) }), nil
		}},
		{"string", "lower"}: {0, 0, func(e *env, x any, a []any) (any, error) {
			return strings.ToLower(x.(string)), nil // a text in lower case already is not copied
		}},
		{"string", "trim"}: {0, 0, func(e *env, x any, a []any) (any, error) { return strings.TrimSpace(x.(string)), nil }},
		{"string", "title"}: {0, 0, func(e *env, x any, a []any) (any, error) {
			words := strings.Fields(x.(string))
			for i, w := range words {
				r, n := utf8.DecodeRuneInString(w)
				words[i] = strings.ToUpper(string(r)) + w[n:]
			}
			return strings.Join(words, " "), nil
		}},
		{"string", "reverse"}: {0, 0, func(e *env, x any, a []any) (any, error) {
			rs := []rune(x.(string))
			slices.Reverse(rs)
			return string(rs), nil
		}},
		{"string", "repeat"}: {0, 1, func(e *env, x any, a []any) (any, error) {
			return strings.Repeat(x.(string), max(0, intArg(a, 0, 0))), nil
		}},
		{"string", "slice"}: {0, 2, func(e *env, x any, a []any) (any, error) {
			rs := []rune(x.(string))
			i, j := slice(len(rs), a)
			return string(rs[i:j]), nil
		}},
		{"string", "replace"}: {2, 2, func(e *env, x any, a []any) (any, error) {
			if re, ok := a[0].(*regexp.Regexp); ok {
				return re.ReplaceAllString(x.(string), toString(a[1])), nil
			}
			return strings.ReplaceAll(x.(string), toString(a[0]), toString(a[1])), nil
		}},
		{"string", "split"}: {1, 2, func(e *env, x any, a []any) (any, error) {
			parts := strings.Split(x.(string), toString(a[0]))
			if re, ok := a[0].(*regexp.Regexp); ok {
				parts = re.Split(x.(string), -1)
			}
			if n := intArg(a, 1, -1); n >= 0 && n < len(parts) {
				parts = parts[:n]
			}
			return anys(parts), nil
		}},
		{"string", "matches"}: {1, 1, func(e *env, x any, a []any) (any, error) {
			re, ok := a[0].(*regexp.Regexp)
			if !ok {
				return nil, errors.New("a text matches a regular expression only")
			}
			return re.MatchString(x.(string)), nil
		}},

		// Numbers.
		{"number", "abs"}:   {0, 0, func(e *env, x any, a []any) (any, error) { return math.Abs(x.(float64)), nil }},
		{"number", "ceil"}:  {0, 0, func(e *env, x any, a []any) (any, error) { return math.Ceil(x.(float64)), nil }},
		{"number", "floor"}: {0, 0, func(e *env, x any, a []any) (any, error) { return math.Floor(x.(float64)), nil }},
		{"number", "round"}: {0, 1, func(e *env, x any, a []any) (any, error) {
			p := math.Pow(10, float64(intArg(a, 0, 0)))
			return math.Round(x.(float64)*p) / p, nil
		}},
		{"number", "toFixed"}: {0, 1, func(e *env, x any, a []any) (any, error) {
			return strconv.FormatFloat(x.(float64), 'f', max(0, intArg(a, 0, 0)), 64), nil
		}},

		// Lists; filter(), map() and reduce() run in call. An element is found with ==.
		{"list", "contains"}: {1, 1, func(e *env, x any, a []any) (any, error) { return e.has(x, a[0]), nil }},
		{"list", "containsAll"}: {0, -1, func(e *env, x any, a []any) (any, error) {
			return !slices.ContainsFunc(a, func(w any) bool { return !e.has(x, w) }), nil
		}},
		{"list", "containsAny"}: {0, -1, func(e *env, x any, a []any) (any, error) {
			return slices.ContainsFunc(a, func(w any) bool { return e.has(x, w) }), nil
		}},
		{"list", "flat"}: {0, 0, func(e *env, x any, a []any) (any, error) {
			out := []any{}
			for _, v := range x.([]any) {
				if inner, ok := v.([]any); ok {
					out = append(out, inner...)
				} else {
					out = append(out, v)
				}
			}
			return out, nil
		}},
		{"list", "join"}: {0, 1, func(e *env, x any, a []any) (any, error) {
			sep := ","
			if len(a) > 0 {
				sep = toString(a[0])
			}
			return strings.Join(texts(x.([]any)), sep), nil
		}},
		{"list", "reverse"}: {0, 0, func(e *env, x any, a []any) (any, error) {
			out := slices.Clone(x.([]any))
			slices.Reverse(out)
			return out, nil
		}},
		{"list", "slice"}: {0, 2, func(e *env, x any, a []any) (any, error) {
			i, j := slice(len(x.([]any)), a)
			return append([]any{}, x.([]any)[i:j]...), nil
		}},
		{"list", "sort"}: {0, 0, func(e *env, x any, a []any) (any, error) {
			out := slices.Clone(x.([]any))
			var bad error
			sort.SliceStable(out, func(i, j int) bool {
				c, err := compare(out[i], out[j])
				if bad == nil {
					bad = err
				}
				return c < 0
			})
			if bad != nil {
				return nil, bad
			}
			return out, nil
		}},
		{"list", "unique"}: {0, 0, func(e *env, x any, a []any) (any, error) {
			out := []any{}
			for _, v := range x.([]any) {
				if !e.has(out, v) {
					out = append(out, v)
				}
			}
			return out, nil
		}},

		// Objects, regular expressions and links.
		{"object", "keys"}: {0, 0, func(e *env, x any, a []any) (any, error) {
			return anys(slices.Sorted(maps.Keys(x.(map[string]any)))), nil
		}},
		{"object", "values"}: {0, 0, func(e *env, x any, a []any) (any, error) {
			m := x.(map[string]any)
			out := []any{}
			for _, k := range slices.Sorted(maps.Keys(m)) {
				out = append(out, m[k])
			}
			return out, nil
		}},
		{"regexp", "matches"}: {1, 1, func(e *env, x any, a []any) (any, error) {
			return x.(*regexp.Regexp).MatchString(toString(a[0])), nil
		}},
		{"link", "linksTo"}: {1, 1, func(e *env, x any, a []any) (any, error) {
			return slices.Contains(e.r.LinksOf(e.reach(x)), e.reach(a[0])), nil
		}},
		{"link", "asFile"}: {0, 0, func(e *env, x any, a []any) (any, error) { return fileAt{e.reach(x)}, nil }},

		// The file of the record, and another file.
		{"file", "hasTag"}: {0, -1, func(e *env, x any, a []any) (any, error) {
			tags, _ := e.fileField("tags").([]any)
			for _, want := range texts(a) {
				w := strings.ToLower(strings.TrimPrefix(want, "#"))
				for _, t := range texts(tags) {
					t = strings.ToLower(strings.TrimPrefix(t, "#"))
					if t == w || strings.HasPrefix(t, w+"/") {
						return true, nil
					}
				}
			}
			return false, nil
		}},
		{"file", "hasLink"}: {1, 1, func(e *env, x any, a []any) (any, error) {
			want := e.reach(a[0])
			if h, ok := e.r.(LinkHolder); ok {
				return h.HasLink(want), nil
			}
			links, _ := e.fileField("links").([]any)
			return slices.ContainsFunc(links, func(l any) bool { return e.reach(l) == want }), nil
		}},
		{"file", "hasProperty"}: {1, 1, func(e *env, x any, a []any) (any, error) {
			_, ok := e.r.Property(toString(a[0]))
			return ok, nil
		}},
		{"file", "inFolder"}: {1, 1, func(e *env, x any, a []any) (any, error) {
			f := strings.Trim(toString(a[0]), "/")
			dir := pathField(e.pathOf(x), "folder").(string)
			return f == "" || dir == f || strings.HasPrefix(dir, f+"/"), nil
		}},
		{"file", "linksTo"}: {1, 1, func(e *env, x any, a []any) (any, error) {
			return slices.Contains(e.r.LinksOf(e.pathOf(x)), e.reach(a[0])), nil
		}},
		{"file", "asLink"}:         {0, 1, asLink},
		{"another file", "asLink"}: {0, 1, asLink},
	}
}

func asLink(e *env, x any, a []any) (any, error) {
	return Link{Path: e.pathOf(x), Display: toString(arg(a, 0))}, nil
}

// has tells whether the list l holds w.
func (e *env) has(l, w any) bool {
	return slices.ContainsFunc(l.([]any), func(v any) bool { return e.equal(v, w) })
}

func arg(a []any, i int) any {
	if i < len(a) {
		return a[i]
	}
	return nil
}

func intArg(a []any, i int, def int) int {
	if f, ok := arg(a, i).(float64); ok {
		return int(f)
	}
	return def
}

func anys[T any](l []T) []any {
	out := make([]any, 0, len(l))
	for _, v := range l {
		out = append(out, v)
	}
	return out
}

// slice gives the part [start, end) of a length n, with negative places from the end, as JavaScript does. An end
// before the start is the start.
func slice(n int, a []any) (int, int) {
	at := func(i int) int {
		if i < 0 {
			i += n
		}
		return max(0, min(i, n))
	}
	i := at(intArg(a, 0, 0))
	return i, max(i, at(intArg(a, 1, n)))
}

// number reads a number, a boolean or a text as a number.
func number(v any) (any, error) {
	switch v := v.(type) {
	case float64:
		return v, nil
	case bool:
		if v {
			return 1.0, nil
		}
		return 0.0, nil
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return f, nil
		}
	}
	return nil, errors.New("no number in " + typeOf(v) + " " + toString(v))
}

// best gives the largest number (sign 1) or the smallest (sign -1).
func best(a []any, sign float64) (any, error) {
	out := math.NaN()
	for i, v := range a {
		f, ok := v.(float64)
		if !ok {
			return nil, errors.New("needs numbers, not " + typeOf(v))
		}
		if i == 0 || f*sign > out*sign {
			out = f
		}
	}
	return out, nil
}
