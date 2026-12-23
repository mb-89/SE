package forms

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"se/internal/pages/forms/widgets"
	"se/internal/sedoc"
)

// none stands for a value that is not there.
type none struct{}

func alike(a, b any) bool {
	_, x := a.(none)
	_, y := b.(none)
	return x == y && (x || sedoc.Hash(a) == sedoc.Hash(b))
}

// under gives the value of the key k in v, or none.
func under(v any, k string) any {
	if m, ok := v.(map[string]any); ok {
		if x, ok := m[k]; ok {
			return x
		}
	}
	return none{}
}

// naming gives the field that names the row, and its value: "" for a row that has none.
func naming(row any) (field, name string) {
	for _, k := range []string{"id", "key", "name", "title", "label"} {
		if s, _ := under(row, k).(string); s != "" {
			return k, s
		}
	}
	return "", ""
}

// place gives the index in old of the row i of now: the one row with its name, or, for a row without a name, the one at
// its place in a list of the same length. fresh says that the row is a new one: every row of old is still in now.
func place(now, old []any, i int) (at int, found, fresh bool) {
	in := func(rows []any, k, name string) (at, n int) {
		for j, r := range rows {
			if under(r, k) == any(name) {
				at, n = j, n+1
			}
		}
		return at, n
	}
	k, name := naming(now[i])
	if name == "" {
		return i, len(now) == len(old), false
	}
	if _, n := in(now, k, name); n != 1 {
		return 0, false, false
	}
	at, n := in(old, k, name)
	return at, n == 1, n == 0 && !slices.ContainsFunc(old, func(r any) bool {
		k, name := naming(r)
		_, n := in(now, k, name)
		return name == "" || n != 1
	})
}

// back gives now with the value at the tokens ts as it was in old, or without it. No value of old is lost: where it is not
// certain which row of a list is meant, the whole old list comes back.
func back(now, old any, ts []string) any {
	if len(ts) == 0 {
		return old
	}
	switch x := now.(type) {
	case map[string]any:
		k := strings.NewReplacer("~1", "/", "~0", "~").Replace(ts[0])
		out := maps.Clone(x)
		if v := back(under(x, k), under(old, k), ts[1:]); v == any(none{}) {
			delete(out, k)
		} else {
			out[k] = v
		}
		return out
	case []any:
		i, err := strconv.Atoi(ts[0])
		if err != nil || i < 0 || i >= len(x) || len(ts) == 1 { // an entry of a list is one answer with its list
			return old
		}
		was, _ := old.([]any)
		out := slices.Clone(x)
		k, _ := naming(x[i])
		j, found, fresh := place(x, was, i)
		switch {
		case len(ts) == 2 && ts[1] == k && len(was) > 0: // the name itself is wrong: only the old list knows the row
			return old
		case found:
			out[i] = back(x[i], was[j], ts[1:])
			if k == "" && !alike(out[i], was[j]) {
				return old
			}
		case fresh || len(was) == 0:
			out[i] = back(x[i], none{}, ts[1:])
		default:
			return old
		}
		return out
	}
	return old
}

// follows says that now holds nothing but the document was, as it went out, and answers of the form: nobody else changed
// it. So a form comes back again, after SE took its good answers and the person corrected the others.
func follows(now, was, answers any) bool {
	if alike(now, was) || alike(now, answers) {
		return true
	}
	switch x := now.(type) {
	case none:
		return false
	case map[string]any:
		m, ok := answers.(map[string]any)
		if !ok {
			return false
		}
		w, _ := was.(map[string]any)
		for _, keys := range []map[string]any{x, m, w} {
			for k := range keys {
				if !follows(under(x, k), under(w, k), under(m, k)) {
					return false
				}
			}
		}
		return true
	case []any:
		m, _ := answers.([]any)
		w, _ := was.([]any)
		if len(m) != len(x) {
			return false
		}
		for i := range x {
			before := any(none{})
			if j, found, _ := place(m, w, i); found {
				before = w[j]
			}
			if !follows(x[i], before, m[i]) {
				return false
			}
		}
		return true
	}
	return false
}

// join brings the answers of a form into now, which somebody changed since the form went out as was. Each value that only one
// of them changed is taken. Where both changed it, now stays, and lost gets the place with the answer that was not taken.
func join(was, now, answers any, at string, lost *[]widgets.Problem) any {
	switch {
	case alike(now, was), alike(now, answers):
		return answers
	case alike(answers, was):
		return now
	}
	if x, ok := now.(map[string]any); ok {
		if a, ok := answers.(map[string]any); ok {
			keys := maps.Clone(x)
			maps.Copy(keys, a)
			out := map[string]any{}
			for _, k := range slices.Sorted(maps.Keys(keys)) {
				v := join(under(was, k), under(x, k), under(a, k), at+"/"+strings.NewReplacer("~", "~0", "/", "~1").Replace(k), lost)
				if v != any(none{}) {
					out[k] = v
				}
			}
			return out
		}
	}
	if x, ok := now.([]any); ok {
		if a, ok := answers.([]any); ok {
			w, _ := was.([]any)
			if out, ok := joinRows(w, x, a, at, lost); ok {
				return out
			}
		}
	}
	says := "This answer was not taken: " + brief(answers) + "."
	if answers == any(none{}) {
		says = "The answer that takes it out was not taken."
	}
	*lost = append(*lost, widgets.Problem{Pointer: at, Text: "It says " + brief(now) + " since the form went out. " + says})
	return now
}

// joinRows joins the rows of a list by the name of each row: those of now first, then the new ones of the form. false: a row has
// no name, or two have the same one, so nobody can say which row is meant.
func joinRows(was, now, answers []any, at string, lost *[]widgets.Problem) ([]any, bool) {
	row := func(rows []any, name string) any {
		for _, r := range rows {
			if _, n := naming(r); n == name {
				return r
			}
		}
		return none{}
	}
	var names []string
	for _, rows := range [][]any{was, now, answers} {
		seen := map[string]bool{}
		for _, r := range rows {
			_, n := naming(r)
			if n == "" || seen[n] {
				return nil, false
			}
			seen[n] = true
		}
	}
	for _, r := range slices.Concat(now, answers) {
		if _, n := naming(r); !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	out := []any{}
	for _, n := range names {
		if v := join(row(was, n), row(now, n), row(answers, n), at+"/"+strconv.Itoa(len(out)), lost); v != any(none{}) {
			out = append(out, v)
		}
	}
	return out, true
}

// brief shows a value in a few words.
func brief(v any) string {
	if v == any(none{}) {
		return "nothing"
	}
	if s, ok := v.(string); ok {
		return `"` + shown(s) + `"`
	}
	b, _ := json.Marshal(v)
	return shown(string(b))
}

// size counts the values in v, with those that hold others.
func size(v any) int {
	n := 1
	switch x := v.(type) {
	case map[string]any:
		for _, e := range x {
			n += size(e)
		}
	case []any:
		for _, e := range x {
			n += size(e)
		}
	}
	return n
}

// shown gives s as a line may show it: words of a page are of anybody. What no line can hold is quoted, and a long text cut.
func shown(s string) string {
	r := []rune(s)
	if len(r) > 80 {
		s = string(r[:80]) + "…"
	}
	if strings.ContainsFunc(s, func(c rune) bool { return !strconv.IsPrint(c) }) {
		return strconv.Quote(s)
	}
	return s
}
