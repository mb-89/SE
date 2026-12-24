package sedoc

// The write gate (SET1.1, D5, D6): it checks an instance against the content of its template with CUE and gives
// each wrong field with the values its template allows there. CUE's Validate names every wrong place; the gate maps
// each to one error, and reads what the template allows there from the template unified with the rest of the
// instance, without the wrong value.

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/errors"
	cuejson "cuelang.org/go/encoding/json"

	"se/internal/errid"
)

// The states of an instance (D5).
const (
	Draft    = "draft"    // may miss required values; never holds a wrong one
	Complete = "complete" // has every required value and meets every rule
)

// The rules of an error.
const (
	RuleValue   = string(errid.DocValue)   // a value the template does not allow there
	RuleUnknown = string(errid.DocUnknown) // a field the template does not have there
	RuleBroken  = string(errid.DocRule)    // a rule across rows or fields that a complete instance breaks
	RuleMissing = string(errid.DocMissing) // a required value that a complete instance does not have
	RuleState   = string(errid.DocState)   // a state that is neither draft nor complete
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
	// Constraint is what the template allows there as CUE writes it, for the finding on an item.
	Constraint string `json:"-"`
}

// Field gives the place of the error with dots: facets.0.verification.
func (e Error) Field() string {
	var out []string
	for _, p := range strings.Split(strings.TrimPrefix(e.Path, "/"), "/") {
		out = append(out, strings.NewReplacer("~1", "/", "~0", "~").Replace(p))
	}
	return strings.Join(out, ".")
}

// rounds bounds the gate's passes.
const rounds = 6

// mostErrors is how many wrong places one check names: for each, CUE reads the whole instance again.
const mostErrors = 50

// Check gives the errors of the instance inst under t in the state state, sorted by path. A draft gives no error
// for a missing required value: only a complete instance is validated as concrete.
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
	// A wrong value can make CUE drop what depends on it (a wrong criterion key drops its marks), so the gate checks
	// again without the wrong fields until no new one shows.
	seen := map[string]bool{}
	out := []Error{}
	var bad [][]any
	full := func() bool { return len(out) >= mostErrors }
	for range rounds {
		clean := any(root)
		for _, p := range bad {
			clean = without(clean, p)
		}
		err := t.unify(clean).Validate(cue.Concrete(state == Complete), cue.All())
		found := false
		for _, e := range errors.Errors(err) {
			p := pathIn(root, e.Path())
			if seen[pointer(p)] || hidden(p) {
				continue // a disjunction gives one error per choice; a hidden field follows from a wrong one
			}
			if full() {
				break
			}
			seen[pointer(p)], found = true, true
			bad = append(bad, p)
			v, _ := get(root, pointer(p))
			in := t.inside(p, v)
			for _, w := range in {
				if at := pointer(w.at); !seen[at] && !full() {
					seen[at] = true
					out = append(out, t.errorAt(root, clean, w.at, w.msg, err))
				}
			}
			if len(in) == 0 {
				out = append(out, t.errorAt(root, clean, p, e.Error(), err))
			}
		}
		if !found || full() {
			break
		}
	}
	if len(bad) == 0 && state == Draft {
		return out
	}
	if len(bad) == 0 { // the common case, and no field is unknown
		return t.broken(root, root, nil)
	}
	// CUE leaves out a field whose place a wrong value took away (the marks of a wrong criterion key): the gate
	// names each such field as unknown, read against the instance without every wrong field found.
	clean := any(root)
	for _, p := range bad {
		clean = without(clean, p)
	}
	if !full() {
		right := t.unify(clean).Validate(cue.All()) == nil
		t.unknown(root, clean, nil, func(p []any) bool { // CUE is not asked anew for a field of what is right that the template has whatever the instance holds
			_, gone := get(clean, pointer(p))
			k, _ := p[len(p)-1].(string)
			return !right || gone != nil || !t.at(p[:len(p)-1]).Allows(cue.Str(k))
		}, func(p []any, e Error) {
			if !seen[e.Path] && !full() {
				seen[e.Path] = true
				out = append(out, e)
			}
		})
	}
	more := full()
	out = slices.DeleteFunc(out, func(e Error) bool { // CUE names a list beside its wrong entry
		v, _ := get(root, e.Path)
		_, isList := v.([]any)
		return isList && e.Rule == RuleValue && slices.ContainsFunc(out, func(o Error) bool {
			at, ok := strings.CutPrefix(o.Path, e.Path+"/")
			return ok && !strings.Contains(at, "/")
		})
	})
	out = t.causes(root, bad, out)
	if state == Complete {
		clean = root
		for _, p := range bad {
			if slices.ContainsFunc(out, func(e Error) bool { return e.Path == pointer(p) }) {
				clean = without(clean, p)
			}
		}
		out = append(out, t.broken(root, clean, out)...)
	}
	slices.SortStableFunc(out, func(a, b Error) int { return strings.Compare(a.Path, b.Path) })
	if more {
		out = append(out, Error{Rule: RuleValue, Observed: "wrong in more places than these", Allowed: "what " + t.Ref() + " allows",
			Constraint: "no wrong place", Remedy: "mend these " + strconv.Itoa(len(out)) + " places first; SE then names the others"})
	}
	return out
}

// causes leaves out each error that is gone once the other wrong values are, such as a right reference to an item that
// holds a wrong value. When none is left, the values contradict each other, and all of them stay.
func (t *Template) causes(root any, bad [][]any, found []Error) []Error {
	if len(bad) < 2 {
		return found
	}
	var out []Error
	for _, e := range found {
		doc, stands := root, e.Rule != RuleValue
		for _, p := range bad {
			if q := pointer(p); q != e.Path && !strings.HasPrefix(e.Path, q+"/") && !strings.HasPrefix(q, e.Path+"/") {
				doc = without(doc, p)
			}
		}
		if !stands {
			for _, x := range errors.Errors(t.unify(doc).Validate(cue.All())) {
				p := pointer(pathIn(doc, x.Path()))
				stands = stands || p == e.Path || strings.HasPrefix(p, e.Path+"/")
			}
		}
		if stands {
			out = append(out, e)
		}
	}
	if len(out) == 0 {
		return found
	}
	return out
}

// rulesPath gives the hidden field with the rules of a template.
func rulesPath() cue.Path { return cue.MakePath(cue.Hid("_rules", "_")) }

// broken gives the rules of the template that the instance root breaks. A template states a rule across rows or fields
// in its hidden field _rules, by its text: at, the place that it is about, and holds, whether it holds. A place with an
// error of its own in found is judged once that is mended, and a rule whose fields are not there yet says nothing.
func (t *Template) broken(root map[string]any, clean any, found []Error) []Error {
	var out []Error
	it, err := t.unify(clean).LookupPath(rulesPath()).Fields()
	if err != nil {
		return nil // the template has no such rules
	}
	for it.Next() {
		at, err := it.Value().LookupPath(cue.ParsePath("at")).String()
		holds, err2 := it.Value().LookupPath(cue.ParsePath("holds")).Bool()
		if err != nil || err2 != nil || holds || slices.ContainsFunc(found, func(e Error) bool {
			return e.Path == at || strings.HasPrefix(e.Path, at+"/")
		}) {
			continue
		}
		rule, observed := it.Selector().Unquoted(), "nothing"
		if v, err := get(root, at); err == nil {
			b, _ := json.Marshal(v)
			observed = string(b)
		}
		out = append(out, Error{Path: at, Rule: RuleBroken, Observed: observed, Allowed: rule, Remedy: "change " + at + " so that this holds: " + rule})
	}
	return out
}

// unknown walks v, the instance at the path p, and gives each field that the template, unified with clean without
// that field, does not allow there. may says whether that can be.
func (t *Template) unknown(v, clean any, p []any, may func([]any) bool, add func([]any, Error)) {
	switch x := v.(type) {
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(x)) {
			kp := append(slices.Clone(p), any(k))
			var parent cue.Value
			if may(kp) {
				parent = t.unify(without(clean, kp)).LookupPath(selectors(p))
			}
			if parent.Exists() && !parent.Allows(cue.Str(k)) {
				b, _ := json.Marshal(x[k])
				allowed := strings.Join(t.order(fieldNames(parent), p, clean), ", ")
				add(kp, Error{Path: pointer(kp), Rule: RuleUnknown, Observed: string(b), Allowed: allowed,
					Remedy: "remove " + pointer(kp) + ", or use one of the fields " + t.Ref() + " has there: " + allowed})
				continue
			}
			if f := t.at(kp); f.Exists() && f.IncompleteKind() == cue.TopKind {
				continue // an open place of the template (...): it says nothing about what is in there
			}
			t.unknown(x[k], clean, kp, may, add)
		}
	case []any:
		for i, e := range x {
			t.unknown(e, clean, append(slices.Clone(p), any(i)), may, add)
		}
	}
}

// errorAt gives the error of the place p of root that CUE names with the message msg, found in clean: root
// without the wrong fields found before.
func (t *Template) errorAt(root map[string]any, clean any, p []any, msg string, all error) (e Error) {
	ptr := pointer(p)
	if len(p) == 0 {
		return Error{Rule: RuleValue, Observed: "the whole instance", Allowed: firstLine(all),
			Remedy: "fix what the template " + t.Ref() + " names"}
	}
	rest := t.unify(without(clean, p))
	observed := "nothing"
	if v, err := get(root, ptr); err == nil {
		b, _ := json.Marshal(v)
		observed = string(b)
	}
	c := ""
	defer func() { e.Constraint = c }()
	switch {
	case strings.HasSuffix(msg, "field not allowed"):
		names := fieldNames(rest.LookupPath(selectors(p[:len(p)-1])))
		allowed := strings.Join(t.order(names, p[:len(p)-1], without(clean, p)), ", ")
		return Error{Path: ptr, Rule: RuleUnknown, Observed: observed, Allowed: allowed,
			Remedy: "remove " + ptr + ", or use one of the fields " + t.Ref() + " has there: " + allowed}
	case strings.HasSuffix(msg, "field is required but not present") || observed == "nothing": // a field with no mark and no value too
		c = asCUE(t.at(p))
		return Error{Path: ptr, Rule: RuleMissing, Observed: "nothing", Allowed: allowedOf(constraint(rest, selectors(p))),
			Example: t.example(p), Remedy: "add " + ptr + ": a complete " + t.Ref() + " needs it; or keep the state draft"}
	}
	may := constraint(rest, selectors(p))
	if _, isEntry := p[len(p)-1].(int); isEntry && !strings.HasPrefix(observed, "{") { // an entry that is gone gives its place to the next one
		list := p[:len(p)-1]
		may = constraint(t.unify(without(clean, list)), selectors(list)).LookupPath(cue.MakePath(cue.AnyIndex))
	}
	allowed := allowedOf(may)
	c = asCUE(t.at(p))
	return Error{Path: ptr, Rule: RuleValue, Observed: observed, Allowed: allowed, Example: t.example(p),
		Remedy: "set " + ptr + " to a value " + t.Ref() + " allows: " + allowed}
}

// pathIn gives the place of root that a CUE error path names, without the definition it starts with: a list
// index as an int.
func pathIn(root any, names []string) []any {
	var p []any
	cur := root
	for _, n := range names {
		if strings.HasPrefix(n, "#") && len(p) == 0 {
			continue
		}
		if q, err := strconv.Unquote(n); err == nil { // CUE quotes a name that is no word
			n = q
		}
		if l, ok := cur.([]any); ok {
			if i, err := strconv.Atoi(n); err == nil {
				p = append(p, i)
				if i >= 0 && i < len(l) {
					cur = l[i]
				}
				continue
			}
		}
		p = append(p, n)
		if m, ok := cur.(map[string]any); ok {
			cur = m[n]
		}
	}
	return p
}

// hidden says whether p is in a hidden field of the template, such as _keys.
func hidden(p []any) bool {
	if len(p) == 0 {
		return false
	}
	k, ok := p[0].(string)
	return ok && strings.HasPrefix(k, "_")
}

// at gives what the template has at the path p, whatever the instance holds.
func (t *Template) at(p []any) cue.Value {
	v := t.schema
	for _, s := range p {
		if i, ok := s.(int); ok {
			if e := v.LookupPath(cue.MakePath(cue.Index(i))); e.Exists() {
				v = e
				continue
			}
			v = v.LookupPath(cue.MakePath(cue.AnyIndex))
			continue
		}
		v = constraint(v, cue.MakePath(cue.Str(s.(string))))
	}
	return v
}

// asCUE gives a constraint as CUE writes it, on one line and short.
func asCUE(v cue.Value) string {
	if !v.Exists() {
		return ""
	}
	s := strings.Join(strings.Fields(fmt.Sprint(v)), " ")
	// CUE prints string & !="" as !="": name the kind before a bare bound or pattern.
	for _, op := range []string{"!=", "=~", "!~", "<", ">"} {
		if strings.HasPrefix(s, op) {
			s = v.IncompleteKind().String() + " & " + s
			break
		}
	}
	if len(s) > 160 {
		s = s[:157] + "..."
	}
	return s
}

// order sorts the field names of the struct at the path p: first as the template declares them there, then the
// names the template takes from the instance inst (such as the criterion keys of marks) in the order the instance
// names them, then the rest by name.
func (t *Template) order(names []string, p []any, inst any) []string {
	decl := t.schema
	for _, s := range p {
		sel := cue.AnyIndex
		if k, ok := s.(string); ok {
			sel = cue.Str(k)
		}
		decl = constraint(decl, cue.MakePath(sel))
	}
	rank := map[string]int{}
	for i, n := range fieldNames(decl) {
		rank[n] = i
	}
	var mention func(v any)
	mention = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(x)) {
				mention(x[k])
			}
		case []any:
			for _, e := range x {
				mention(e)
			}
		case string:
			if _, ok := rank[x]; !ok {
				rank[x] = len(rank)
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

// unify gives the content definition unified with the instance v.
func (t *Template) unify(v any) cue.Value { return t.schema.Unify(t.value(v)) }

// value gives v, read from JSON, as a value of CUE: a number stays an integer.
func (t *Template) value(v any) cue.Value {
	b, err := json.Marshal(v)
	if err != nil {
		return t.ctx.CompileString("_|_")
	}
	x, err := cuejson.Extract("", b) // not CompileBytes: a context keeps every source compiled in it
	if err != nil {
		return t.ctx.CompileString("_|_")
	}
	return t.ctx.BuildExpr(x)
}

// constraint gives what the template allows at the path p of u: a required or optional field included.
func constraint(u cue.Value, p cue.Path) cue.Value {
	ss := p.Selectors()
	if len(ss) == 0 || ss[len(ss)-1].Type()&(cue.IndexLabel|cue.PatternConstraint) != 0 {
		return u.LookupPath(p)
	}
	last, head := ss[len(ss)-1], ss[:len(ss)-1:len(ss)-1]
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
	switch e.IncompleteKind() {
	case cue.StructKind:
		return "an object with " + strings.Join(fieldNames(e), ", ")
	case cue.ListKind:
		n := 0
		for e.LookupPath(cue.MakePath(cue.Index(n))).Exists() {
			n++
		}
		switch n {
		case 0:
			return "a list"
		case 1:
			return "a list with at least one entry"
		}
		return fmt.Sprintf("a list with at least %d entries", n)
	}
	return oneLine(e)
}

// formText is what CUE prints for a text of a form (se-std/form, #Text).
const formText = `!="" & !~"<[a-z][^<>]*>"`

func oneLine(v cue.Value) string {
	s := strings.Join(strings.Fields(fmt.Sprint(v)), " ")
	if s == formText { // the #Text of the forms, in words
		return "a text that is not empty and holds no <placeholder>"
	}
	if len(s) > 160 {
		s = s[:157] + "..."
	}
	return s
}

// fieldNames gives the names of the fields that v has or allows, in the template's order.
func fieldNames(v cue.Value) []string {
	var out []string
	if it, err := v.Fields(cue.Optional(true)); v.Exists() && err == nil {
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
			b.WriteString(escapeToken(x))
		case int:
			b.WriteString(strconv.Itoa(x))
		}
	}
	return b.String()
}
