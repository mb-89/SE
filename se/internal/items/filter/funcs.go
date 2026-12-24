package filter

// This file holds the table of the functions and methods that SE runs (help.obsidian.md/bases/functions): per name
// and receiver type, the number of args and the code. The functions of the Bases pages that SE does not run are
// unrunGlobals and unrunMethods.

import (
	"cmp"
	"errors"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// key is a function: its receiver type ("" for a global function, "any" for a method of every type) and its name.
type key struct{ recv, name string }

// function runs one function over its receiver x and its args a; its answer can be an error. It takes least to most args; most -1
// is any.
type function struct {
	least, most int
	run         func(e *Runner, x any, a []any) any
}

// on is a function of its receiver and its args alone. The table names it for receivers of the type T; T is any for each type.
func on[T any](least, most int, run func(x T, a []any) any) function {
	return function{least, most, func(_ *Runner, x any, a []any) any {
		v, ok := x.(T)
		if !ok && x != nil { // note and se are objects, and SE runs no method of theirs
			return errors.New("SE runs no such method of note or se")
		}
		return run(v, a)
	}}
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
		{"", "list"}: on(0, -1, func(_ any, a []any) any {
			if len(a) == 0 {
				return []any{}
			}
			if l, ok := a[0].([]any); ok {
				return l
			}
			return []any{a[0]}
		}),
		{"", "number"}: on(1, 1, func(_ any, a []any) any { return number(a[0]) }),
		{"", "link"}:   {1, 2, func(e *Runner, x any, a []any) any { return Link{Path: e.pathOf(a[0]), Display: toString(arg(a, 1))} }},
		{"", "file"}:   {1, -1, func(e *Runner, x any, a []any) any { return fileAt{e.pathOf(a[0])} }},
		{"", "max"}:    on(1, -1, func(_ any, a []any) any { return best(a, 1) }),
		{"", "min"}:    on(1, -1, func(_ any, a []any) any { return best(a, -1) }),

		// The methods of every type.
		{"any", "isEmpty"}: on(0, 0, func(x any, a []any) any {
			l, list := x.([]any)
			m, object := x.(map[string]any)
			return x == nil || x == "" || list && len(l) == 0 || object && len(m) == 0
		}),
		{"any", "isTruthy"}: on(0, 0, func(x any, a []any) any { return truthy(x) }),
		{"any", "isType"}:   on(1, 1, func(x any, a []any) any { return toString(a[0]) == typeOf(x) }),
		{"any", "toString"}: on(0, 0, func(x any, a []any) any { return toString(x) }),

		// Texts.
		{"string", "contains"}:    {1, 1, holds(true, textHas(strings.Contains))},
		{"string", "startsWith"}:  {1, 1, holds(true, textHas(strings.HasPrefix))},
		{"string", "endsWith"}:    {1, 1, holds(true, textHas(strings.HasSuffix))},
		{"string", "containsAll"}: {0, -1, holds(true, textHas(strings.Contains))},
		{"string", "containsAny"}: {0, -1, holds(false, textHas(strings.Contains))},
		{"string", "lower"}:       on(0, 0, func(x string, a []any) any { return strings.ToLower(x) }), // a text in lower case already is not copied
		{"string", "trim"}:        on(0, 0, func(x string, a []any) any { return strings.TrimSpace(x) }),
		{"string", "title"}: on(0, 0, func(x string, a []any) any {
			words := strings.Fields(x)
			for i, w := range words {
				r, n := utf8.DecodeRuneInString(w)
				words[i] = strings.ToUpper(string(r)) + w[n:]
			}
			return strings.Join(words, " ")
		}),
		{"string", "reverse"}: on(0, 0, func(x string, a []any) any { return string(reversed([]rune(x))) }),
		{"string", "repeat"}:  on(0, 1, func(x string, a []any) any { return strings.Repeat(x, max(0, intArg(a, 0, 0))) }),
		{"string", "slice"}:   on(0, 2, func(x string, a []any) any { return string(slice([]rune(x), a)) }),
		{"string", "replace"}: on(2, 2, func(x string, a []any) any {
			if re, ok := a[0].(*regexp.Regexp); ok {
				return re.ReplaceAllString(x, toString(a[1]))
			}
			return strings.ReplaceAll(x, toString(a[0]), toString(a[1]))
		}),
		{"string", "split"}: on(1, 2, func(x string, a []any) any {
			parts := strings.Split(x, toString(a[0]))
			if re, ok := a[0].(*regexp.Regexp); ok {
				parts = re.Split(x, -1)
			}
			if n := intArg(a, 1, -1); n >= 0 && n < len(parts) {
				parts = parts[:n]
			}
			return anys(parts)
		}),
		{"string", "matches"}: on(1, 1, func(x string, a []any) any {
			if re, ok := a[0].(*regexp.Regexp); ok {
				return re.MatchString(x)
			}
			return errors.New("a text matches a regular expression only")
		}),

		// Numbers.
		{"number", "abs"}:   on(0, 0, func(x float64, a []any) any { return math.Abs(x) }),
		{"number", "ceil"}:  on(0, 0, func(x float64, a []any) any { return math.Ceil(x) }),
		{"number", "floor"}: on(0, 0, func(x float64, a []any) any { return math.Floor(x) }),
		{"number", "round"}: on(0, 1, func(x float64, a []any) any {
			p := math.Pow(10, float64(intArg(a, 0, 0)))
			return math.Round(x*p) / p
		}),
		{"number", "toFixed"}: on(0, 1, func(x float64, a []any) any { return strconv.FormatFloat(x, 'f', max(0, intArg(a, 0, 0)), 64) }),

		// Lists; filter(), map() and reduce() run in call. An element is found with ==.
		{"list", "contains"}:    {1, 1, holds(true, (*Runner).has)},
		{"list", "containsAll"}: {0, -1, holds(true, (*Runner).has)},
		{"list", "containsAny"}: {0, -1, holds(false, (*Runner).has)},
		{"list", "flat"}: on(0, 0, func(x []any, a []any) any {
			out := []any{}
			for _, v := range x {
				if inner, ok := v.([]any); ok {
					out = append(out, inner...)
				} else {
					out = append(out, v)
				}
			}
			return out
		}),
		{"list", "join"}: on(0, 1, func(x []any, a []any) any {
			sep := ","
			if len(a) > 0 {
				sep = toString(a[0])
			}
			return strings.Join(texts(x), sep)
		}),
		{"list", "reverse"}: on(0, 0, func(x []any, a []any) any { return reversed(x) }),
		{"list", "slice"}:   on(0, 2, func(x []any, a []any) any { return append([]any{}, slice(x, a)...) }),
		{"list", "sort"}: on(0, 0, func(x []any, a []any) any {
			var bad error
			x = slices.Clone(x)
			slices.SortStableFunc(x, func(a, b any) int {
				c, err := compare(a, b)
				bad = cmp.Or(bad, err)
				return c
			})
			if bad != nil {
				return bad
			}
			return x
		}),
		{"list", "unique"}: {0, 0, func(e *Runner, x any, a []any) any {
			out := []any{}
			for _, v := range x.([]any) {
				if !e.has(out, v) {
					out = append(out, v)
				}
			}
			return out
		}},

		// Objects, regular expressions and links.
		{"object", "keys"}: on(0, 0, func(x map[string]any, a []any) any { return anys(slices.Sorted(maps.Keys(x))) }),
		{"object", "values"}: on(0, 0, func(x map[string]any, a []any) any {
			out := []any{}
			for _, k := range slices.Sorted(maps.Keys(x)) {
				out = append(out, x[k])
			}
			return out
		}),
		{"regexp", "matches"}: on(1, 1, func(x *regexp.Regexp, a []any) any { return x.MatchString(toString(a[0])) }),
		{"link", "linksTo"}:   {1, 1, func(e *Runner, x any, a []any) any { return slices.Contains(e.r.LinksOf(e.reach(x)), e.reach(a[0])) }},
		{"link", "asFile"}:    {0, 0, func(e *Runner, x any, a []any) any { return fileAt{e.reach(x)} }},

		// The file of the record, and another file.
		{"file", "hasTag"}: {0, -1, func(e *Runner, x any, a []any) any {
			tags, _ := e.fileField("tags").([]any)
			for _, want := range texts(a) {
				w := strings.ToLower(strings.TrimPrefix(want, "#"))
				for _, t := range texts(tags) {
					t = strings.ToLower(strings.TrimPrefix(t, "#"))
					if t == w || strings.HasPrefix(t, w+"/") {
						return true
					}
				}
			}
			return false
		}},
		{"file", "hasLink"}: {1, 1, func(e *Runner, x any, a []any) any {
			want := e.reach(a[0])
			if h, ok := e.r.(LinkHolder); ok {
				return h.HasLink(want)
			}
			links, _ := e.fileField("links").([]any)
			return slices.ContainsFunc(links, func(l any) bool { return e.reach(l) == want })
		}},
		{"file", "hasProperty"}: {1, 1, func(e *Runner, x any, a []any) any {
			_, ok := e.r.Property(toString(a[0]))
			return ok
		}},
		{"file", "inFolder"}: {1, 1, func(e *Runner, x any, a []any) any {
			f := strings.Trim(toString(a[0]), "/")
			dir := pathField(e.pathOf(x), "folder").(string)
			return f == "" || dir == f || strings.HasPrefix(dir, f+"/")
		}},
		{"file", "linksTo"}:        {1, 1, func(e *Runner, x any, a []any) any { return slices.Contains(e.r.LinksOf(e.pathOf(x)), e.reach(a[0])) }},
		{"file", "asLink"}:         {0, 1, asLink},
		{"another file", "asLink"}: {0, 1, asLink},
	}
}

func asLink(e *Runner, x any, a []any) any {
	return Link{Path: e.pathOf(x), Display: toString(arg(a, 0))}
}

func reversed[T any](l []T) []T {
	l = slices.Clone(l)
	slices.Reverse(l)
	return l
}

// holds runs has(x, w) for each arg w: true when all hold (all) or when one holds (not all).
func holds(all bool, has func(e *Runner, x, w any) bool) func(e *Runner, x any, a []any) any {
	return func(e *Runner, x any, a []any) any {
		return slices.ContainsFunc(a, func(w any) bool { return has(e, x, w) != all }) != all
	}
}

// textHas makes a test of two texts a test of a text receiver and a value.
func textHas(test func(s, w string) bool) func(e *Runner, x, w any) bool {
	return func(e *Runner, x, w any) bool { return test(x.(string), toString(w)) }
}

// has tells whether the list l holds w.
func (e *Runner) has(l, w any) bool {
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

// slice gives the part [start, end) of a list, with negative places from the end, as JavaScript does. An end
// before the start is the start.
func slice[T any](l []T, a []any) []T {
	at := func(i int) int {
		if i < 0 {
			i += len(l)
		}
		return max(0, min(i, len(l)))
	}
	i := at(intArg(a, 0, 0))
	return l[i:max(i, at(intArg(a, 1, len(l))))]
}

// number reads a number, a boolean or a text as a number.
func number(v any) any {
	switch v := v.(type) {
	case float64:
		return v
	case bool:
		if v {
			return 1.0
		}
		return 0.0
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return f
		}
	}
	return errors.New("no number in " + typeOf(v) + " " + toString(v))
}

// best gives the largest number (sign 1) or the smallest (sign -1).
func best(a []any, sign float64) any {
	out := math.NaN()
	for i, v := range a {
		f, ok := v.(float64)
		if !ok {
			return errors.New("needs numbers, not " + typeOf(v))
		}
		if i == 0 || f*sign > out*sign {
			out = f
		}
	}
	return out
}
