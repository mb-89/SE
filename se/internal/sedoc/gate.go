package sedoc

// The write gate (SET1.1, D5, D6): it checks an instance against the content of its template with CUE and gives
// each wrong field with the values its template allows there. CUE's Validate names every wrong place; the gate maps
// each to one error, and reads what the template allows there from the template unified with the rest of the
// instance, without the wrong value.

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/errors"

	"se/internal/errid"

	"se/internal/sedoc/value"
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
	return strings.Join(value.Tokens(e.Path), ".")
}

// rounds bounds the gate's passes.
const rounds = 6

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
	clean := any(root) // root without every wrong field of the rounds before
	for range rounds {
		rest, found := clean, false
		err := t.unify(clean).Validate(cue.Concrete(state == Complete), cue.All())
		for _, e := range errors.Errors(err) {
			p := value.In(root, e.Path())
			if seen[value.Pointer(p)] || hidden(p) {
				continue // a disjunction gives one error per choice; a hidden field follows from a wrong one
			}
			seen[value.Pointer(p)], found = true, true
			bad, rest = append(bad, p), value.Without(rest, p)
			v, _ := get(root, value.Pointer(p))
			in := t.inside(p, v)
			for _, w := range in {
				if at := value.Pointer(w.at); !seen[at] {
					seen[at] = true
					out = append(out, t.errorAt(root, clean, w.at, w.msg, err))
				}
			}
			if len(in) == 0 {
				out = append(out, t.errorAt(root, clean, p, e.Error(), err))
			}
		}
		if clean = rest; !found {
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
	t.unknown(root, clean, nil, func(p []any, e Error) {
		if !seen[e.Path] {
			seen[e.Path] = true
			out = append(out, e)
		}
	})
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
			if slices.ContainsFunc(out, func(e Error) bool { return e.Path == value.Pointer(p) }) {
				clean = value.Without(clean, p)
			}
		}
		out = append(out, t.broken(root, clean, out)...)
	}
	slices.SortStableFunc(out, func(a, b Error) int { return strings.Compare(a.Path, b.Path) })
	return out
}

// Next gives the end of the answer to a write of a draft: the first field that a complete document still needs, with what the
// template allows there and an example, so that the one who fills it in tries nothing out. "" for a complete document.
func (t *Template) Next(d Doc) string {
	if d.State != Draft {
		return ""
	}
	all := t.Check(clone(d.Instance), Complete)
	open := slices.DeleteFunc(slices.Clone(all), func(e Error) bool { return e.Rule != RuleMissing })
	if len(open) == 0 && len(all) > 0 { // a rule over several fields: each has its value, and they do not fit together
		return "; every field has a value, but not this yet: " + all[0].Path + ": " + all[0].Allowed + "; " + all[0].Remedy
	}
	if len(open) == 0 {
		return "; nothing is open: doc/patch with the state complete ends it"
	}
	order := value.Names(t.schema) // a field can rest on one that the template has before it
	top := func(e Error) int {
		name, _, _ := strings.Cut(strings.TrimPrefix(e.Path, "/"), "/")
		return slices.Index(order, name)
	}
	slices.SortStableFunc(open, func(a, b Error) int { return top(a) - top(b) })
	e := open[0]
	text := "; next: " + e.Path + ", which takes " + e.Allowed
	if e.Example != "" {
		text += ", such as " + e.Example
	}
	if n := len(open) - 1; n > 0 {
		text += fmt.Sprintf("; %d more open after it", n)
	}
	return text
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
			if q := value.Pointer(p); !within(e.Path, q) && !within(q, e.Path) {
				doc = value.Without(doc, p)
			}
		}
		if !stands {
			for _, x := range errors.Errors(t.unify(doc).Validate(cue.All())) {
				p := value.Pointer(value.In(doc, x.Path()))
				stands = stands || within(p, e.Path)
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

// within says whether the pointer p is at or stands below it.
func within(p, at string) bool { return p == at || strings.HasPrefix(p, at+"/") }

// observed gives what root holds at the pointer at, as JSON.
func observed(root any, at string) string {
	v, err := get(root, at)
	if err != nil {
		return "nothing"
	}
	b, _ := json.Marshal(v)
	return string(b)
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
		if err != nil || err2 != nil || holds || slices.ContainsFunc(found, func(e Error) bool { return within(e.Path, at) }) {
			continue
		}
		rule := it.Selector().Unquoted()
		out = append(out, Error{Path: at, Rule: RuleBroken, Observed: observed(root, at), Allowed: rule, Remedy: "change " + at + " so that this holds: " + rule})
	}
	return out
}

// unknown walks v, the instance at the path p, and gives each field that the template, unified with clean without
// that field, does not allow there.
func (t *Template) unknown(v, clean any, p []any, add func([]any, Error)) {
	switch x := v.(type) {
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(x)) {
			kp := append(slices.Clone(p), any(k))
			parent := t.unify(value.Without(clean, kp)).LookupPath(selectors(p))
			if parent.Exists() && !parent.Allows(cue.Str(k)) {
				b, _ := json.Marshal(x[k])
				add(kp, t.noField(kp, string(b), parent, clean))
				continue
			}
			if f := t.at(kp); f.Exists() && f.IncompleteKind() == cue.TopKind {
				continue // an open place of the template (...): it says nothing about what is in there
			}
			t.unknown(x[k], clean, kp, add)
		}
	case []any:
		for i, e := range x {
			t.unknown(e, clean, append(slices.Clone(p), any(i)), add)
		}
	}
}

// noField gives the error of a field at p that the object parent does not have, in the instance clean without it.
func (t *Template) noField(p []any, observed string, parent cue.Value, clean any) Error {
	at, allowed := value.Pointer(p), strings.Join(t.order(value.Names(parent), p[:len(p)-1], clean), ", ")
	return Error{Path: at, Rule: RuleUnknown, Observed: observed, Allowed: allowed,
		Remedy: "remove " + at + ", or use one of the fields " + t.Ref() + " has there: " + allowed}
}

// errorAt gives the error of the place p of root that CUE names with the message msg, found in clean: root
// without the wrong fields found before.
func (t *Template) errorAt(root map[string]any, clean any, p []any, msg string, all error) Error {
	ptr := value.Pointer(p)
	if len(p) == 0 {
		return Error{Rule: RuleValue, Observed: "the whole instance", Allowed: firstLine(all),
			Remedy: "fix what the template " + t.Ref() + " names"}
	}
	rest, has := t.unify(value.Without(clean, p)), observed(root, ptr)
	if strings.HasSuffix(msg, "field not allowed") {
		return t.noField(p, has, rest.LookupPath(selectors(p[:len(p)-1])), value.Without(clean, p))
	}
	e := Error{Path: ptr, Rule: RuleValue, Observed: has, Example: t.example(p), Constraint: asCUE(t.at(p))}
	may := constraint(rest, selectors(p))
	if strings.HasSuffix(msg, "field is required but not present") || has == "nothing" { // a field with no mark and no value too
		e.Rule, e.Observed, e.Allowed = RuleMissing, "nothing", allowedOf(may)
		e.Remedy = "add " + ptr + ": a complete " + t.Ref() + " needs it; or keep the state draft"
		return e
	}
	if _, isEntry := p[len(p)-1].(int); isEntry && !strings.HasPrefix(has, "{") { // an entry that is gone gives its place to the next one
		list := p[:len(p)-1]
		may = constraint(t.unify(value.Without(clean, list)), selectors(list)).LookupPath(cue.MakePath(cue.AnyIndex))
	}
	e.Allowed = allowedOf(may)
	e.Remedy = "set " + ptr + " to a value " + t.Ref() + " allows: " + e.Allowed
	return e
}

// hidden says whether p is in a hidden field of the template, such as _keys.
func hidden(p []any) bool { return len(p) > 0 && strings.HasPrefix(fmt.Sprint(p[0]), "_") }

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
		v = fieldAt(v, s.(string))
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
	rank := map[string]int{}
	for i, n := range value.Names(t.at(p)) {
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
	place := func(name string) int {
		if i, ok := rank[name]; ok {
			return i
		}
		return len(rank)
	}
	out := slices.Clone(names)
	slices.SortStableFunc(out, func(a, b string) int {
		return cmp.Or(place(a)-place(b), strings.Compare(a, b))
	})
	return out
}

// unify gives the content definition unified with the instance v.
func (t *Template) unify(v any) cue.Value { return t.schema.Unify(value.Of(t.schema, v)) }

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

// fieldAt gives what the template allows in the field name of v.
func fieldAt(v cue.Value, name string) cue.Value { return constraint(v, cue.MakePath(cue.Str(name))) }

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
		return "an object with " + strings.Join(value.Names(e), ", ")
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

func firstLine(err error) string { s, _, _ := strings.Cut(err.Error(), "\n"); return s }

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
