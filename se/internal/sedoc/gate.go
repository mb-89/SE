package sedoc

// The write gate (SET1.1, D5, D6): it checks an instance against the content of its template, field by field, and
// gives each wrong field with the values its template allows there. CUE's Validate stops at the first conflicts,
// and a conflict in one place can hide another (a wrong weight breaks the criteria that the marks refer to), so the
// gate checks each field against the template unified with the rest of the instance, without the fields it found
// wrong, until the list of wrong fields stays the same.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
)

// The states of an instance (D5).
const (
	Draft    = "draft"    // may miss required values; never holds a wrong one
	Complete = "complete" // has every required value and meets every rule
)

// The rules of an error.
const (
	RuleValue   = "doc.value"   // a value the template does not allow there
	RuleUnknown = "doc.unknown" // a field the template does not have there
	RuleMissing = "doc.missing" // a required value that a complete instance does not have
	RuleState   = "doc.state"   // a state that is neither draft nor complete
)

// Error is one wrong field of an instance (D13): where, which rule, what it holds, what the template allows there,
// an example from the template's examples, and what to do.
type Error struct {
	Path     string `json:"path"`
	Rule     string `json:"rule"`
	Observed string `json:"observed"`
	Allowed  string `json:"allowed"`
	Example  string `json:"example,omitempty"`
	Remedy   string `json:"remedy"`
}

// rounds bounds the gate's passes: each pass removes the fields found wrong and checks the rest again.
const rounds = 6

// Check gives the errors of the instance inst under t in the state state, sorted by path. A draft gives no error
// for a missing required value.
func (t *Template) Check(inst any, state string) []Error {
	if state != Draft && state != Complete {
		return []Error{{Path: "", Rule: RuleState, Observed: strconv.Quote(state), Allowed: Draft + ", " + Complete,
			Remedy: "name the state draft (values may be missing) or complete (every required value)"}}
	}
	root, ok := inst.(map[string]any)
	if !ok {
		b, _ := json.Marshal(inst)
		return []Error{{Path: "", Rule: RuleValue, Observed: string(b), Allowed: "an object",
			Remedy: "give the instance as one JSON object"}}
	}
	bad := map[string]Error{}
	var badPaths [][]any
	for range rounds {
		clean := any(root)
		for _, p := range badPaths {
			clean = without(clean, p)
		}
		found := map[string]Error{}
		var paths [][]any
		t.walk(root, clean, nil, func(p []any, e Error) {
			found[pointer(p)] = e
			paths = append(paths, p)
		})
		same := len(found) == len(bad)
		for k := range found {
			if _, ok := bad[k]; !ok {
				same = false
			}
		}
		bad, badPaths = found, paths
		if same {
			break
		}
	}
	out := make([]Error, 0, len(bad))
	for _, e := range bad {
		out = append(out, e)
	}
	if state == Complete {
		clean := any(root)
		for _, p := range badPaths {
			clean = without(clean, p)
		}
		for _, e := range t.missing(clean, root) {
			if _, wrong := bad[e.Path]; !wrong {
				out = append(out, e)
			}
		}
		if len(out) == 0 {
			if err := t.unify(clean).Validate(cue.Concrete(true)); err != nil {
				out = append(out, Error{Rule: RuleValue, Observed: "the whole instance", Allowed: firstLine(err),
					Remedy: "fix what the template " + t.Ref() + " names"})
			}
		}
	}
	slices.SortFunc(out, func(a, b Error) int { return strings.Compare(a.Path, b.Path) })
	return out
}

// walk checks each field of v, the instance at the path p, against the template unified with clean without
// that field. A field the template does not allow there is unknown; a value it does not allow is wrong.
func (t *Template) walk(v, clean any, p []any, add func([]any, Error)) {
	switch x := v.(type) {
	case map[string]any:
		for _, k := range slices.Sorted(keys(x)) {
			kp := append(slices.Clone(p), any(k))
			parent := t.unify(without(clean, kp)).LookupPath(selectors(p))
			if !parent.Allows(cue.Str(k)) {
				b, _ := json.Marshal(x[k])
				allowed := strings.Join(t.order(fieldNames(parent), p, clean), ", ")
				add(kp, Error{Path: pointer(kp), Rule: RuleUnknown, Observed: string(b), Allowed: allowed,
					Remedy: "remove " + pointer(kp) + ", or use one of the fields " + t.Ref() + " has there: " + allowed})
				continue
			}
			t.walk(x[k], clean, kp, add)
		}
	case []any:
		for i, e := range x {
			t.walk(e, clean, append(slices.Clone(p), any(i)), add)
		}
	default:
		f := constraint(t.unify(without(clean, p)), selectors(p))
		b, _ := json.Marshal(v)
		if err := f.Unify(t.ctx.CompileBytes(b)).Validate(cue.Concrete(true)); err != nil {
			allowed := allowedOf(f)
			add(p, Error{Path: pointer(p), Rule: RuleValue, Observed: string(b), Allowed: allowed, Example: t.example(p),
				Remedy: "set " + pointer(p) + " to a value " + t.Ref() + " allows: " + allowed})
		}
	}
}

// missing gives the required fields that a complete instance does not have.
func (t *Template) missing(clean, root any) []Error {
	u := t.unify(clean)
	var out []Error
	var visit func(v any, p []any)
	visit = func(v any, p []any) {
		switch x := v.(type) {
		case map[string]any:
			if it, err := u.LookupPath(selectors(p)).Fields(cue.Optional(true)); err == nil {
				for it.Next() {
					sel := it.Selector()
					name := sel.Unquoted()
					if sel.ConstraintType() != cue.RequiredConstraint {
						continue
					}
					if _, ok := x[name]; ok {
						continue
					}
					mp := append(slices.Clone(p), any(name))
					out = append(out, Error{Path: pointer(mp), Rule: RuleMissing, Observed: "nothing",
						Allowed: allowedOf(it.Value()), Example: t.example(mp),
						Remedy: "add " + pointer(mp) + ": a complete " + t.Ref() + " needs it; or keep the state draft"})
				}
			}
			for _, k := range slices.Sorted(keys(x)) {
				visit(x[k], append(slices.Clone(p), any(k)))
			}
		case []any:
			for i, e := range x {
				visit(e, append(slices.Clone(p), any(i)))
			}
		}
	}
	visit(clean, nil)
	return out
}

// order sorts the field names of the struct at the path p: first as the template declares them there, then the
// names the template takes from the instance (such as the criterion keys of marks) in the order the instance names
// them, then the rest by name.
func (t *Template) order(names []string, p []any, inst any) []string {
	rank := map[string]int{}
	ss := make([]cue.Selector, 0, len(p))
	for _, s := range p {
		if k, ok := s.(string); ok {
			ss = append(ss, cue.Str(k))
		} else {
			ss = append(ss, cue.AnyIndex)
		}
	}
	decl := t.schema
	for _, s := range ss {
		next := cue.Value{}
		for _, c := range []cue.Selector{s, s.Required(), s.Optional()} {
			if s.Type() == cue.IndexLabel {
				c = s
			}
			if f := decl.LookupPath(cue.MakePath(c)); f.Exists() {
				next = f
				break
			}
		}
		decl = next
	}
	for i, n := range fieldNames(decl) {
		rank[n] = i
	}
	seen := len(rank)
	var mention func(v any)
	mention = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for _, k := range slices.Sorted(keys(x)) {
				mention(x[k])
			}
		case []any:
			for _, e := range x {
				mention(e)
			}
		case string:
			if _, ok := rank[x]; !ok {
				rank[x] = seen
				seen++
			}
		}
	}
	mention(inst)
	out := slices.Clone(names)
	slices.SortStableFunc(out, func(a, b string) int {
		ra, oka := rank[a]
		rb, okb := rank[b]
		switch {
		case oka && okb:
			return ra - rb
		case oka:
			return -1
		case okb:
			return 1
		}
		return strings.Compare(a, b)
	})
	return out
}

// unify gives the content definition unified with the instance v, read from JSON: a number stays an integer.
func (t *Template) unify(v any) cue.Value {
	b, err := json.Marshal(v)
	if err != nil {
		return t.ctx.CompileString("_|_")
	}
	return t.schema.Unify(t.ctx.CompileBytes(b))
}

// constraint gives what the template allows at the path p of u: a required or optional field included.
func constraint(u cue.Value, p cue.Path) cue.Value {
	ss := p.Selectors()
	if len(ss) == 0 {
		return u
	}
	last, head := ss[len(ss)-1], ss[:len(ss)-1:len(ss)-1]
	if last.Type() == cue.IndexLabel {
		return u.LookupPath(p)
	}
	for _, s := range []cue.Selector{last, last.Required(), last.Optional()} {
		if f := u.LookupPath(cue.MakePath(append(head, s)...)); f.Exists() {
			return f
		}
	}
	return u.LookupPath(p)
}

// allowedOf gives what a value allows, short: the choices of a disjunction, separated by commas.
func allowedOf(f cue.Value) string {
	e := f.Eval()
	if op, args := e.Expr(); op == cue.OrOp {
		out := make([]string, 0, len(args))
		for _, a := range args {
			out = append(out, oneLine(a))
		}
		return strings.Join(out, ", ")
	}
	if e.IncompleteKind() == cue.StructKind {
		return "an object with " + strings.Join(fieldNames(e), ", ")
	}
	if e.IncompleteKind() == cue.ListKind {
		return "a list"
	}
	return oneLine(e)
}

func oneLine(v cue.Value) string {
	s := strings.Join(strings.Fields(fmt.Sprint(v)), " ")
	if len(s) > 160 {
		s = s[:157] + "..."
	}
	return s
}

// fieldNames gives the names of the fields that v has or allows, in the template's order.
func fieldNames(v cue.Value) []string {
	var out []string
	if !v.Exists() {
		return nil
	}
	if it, err := v.Fields(cue.Optional(true)); err == nil {
		for it.Next() {
			out = append(out, it.Selector().Unquoted())
		}
	}
	return out
}

func firstLine(err error) string { s, _, _ := strings.Cut(err.Error(), "\n"); return s }

// without gives v without the value at the path p; the rest is shared, not copied.
func without(v any, p []any) any {
	if len(p) == 0 {
		return nil
	}
	switch x := v.(type) {
	case map[string]any:
		k, ok := p[0].(string)
		if !ok {
			return v
		}
		out := make(map[string]any, len(x))
		for kk, e := range x {
			out[kk] = e
		}
		if len(p) == 1 {
			delete(out, k)
		} else if e, ok := x[k]; ok {
			out[k] = without(e, p[1:])
		}
		return out
	case []any:
		i, ok := p[0].(int)
		if !ok || i < 0 || i >= len(x) {
			return v
		}
		out := slices.Clone(x)
		if len(p) == 1 {
			out[i] = map[string]any{} // keeps the indices of the other items
			if _, isMap := x[i].(map[string]any); !isMap {
				out = slices.Delete(out, i, i+1)
			}
		} else {
			out[i] = without(x[i], p[1:])
		}
		return out
	}
	return v
}

// selectors gives the CUE path of p.
func selectors(p []any) cue.Path {
	ss := make([]cue.Selector, 0, len(p))
	for _, s := range p {
		switch x := s.(type) {
		case string:
			ss = append(ss, cue.Str(x))
		case int:
			ss = append(ss, cue.Index(x))
		}
	}
	return cue.MakePath(ss...)
}

// pointer gives p as a JSON Pointer (RFC 6901).
func pointer(p []any) string {
	var b strings.Builder
	for _, s := range p {
		b.WriteByte('/')
		switch x := s.(type) {
		case string:
			b.WriteString(strings.ReplaceAll(strings.ReplaceAll(x, "~", "~0"), "/", "~1"))
		case int:
			b.WriteString(strconv.Itoa(x))
		}
	}
	return b.String()
}

func keys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}
