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

	"se/internal/docpath"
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
	return strings.Join(docpath.Tokens(e.Path), ".")
}

// rounds bounds the gate's passes.
const rounds = 6

// mostErrors is how many wrong places one check names: for each, CUE reads the whole instance again.
const mostErrors = 200

// The work of a check is at most mostWork: the bytes of the instance times the places that it names, a few seconds on a slow machine. The check
// of a long instance names fewer places, and at least leastErrors.
const (
	mostWork    = 3 << 20
	leastErrors = 3
)

// most is how many wrong places the check of root names.
func most(root map[string]any) int {
	b, _ := json.Marshal(root)
	return min(max(mostWork/max(len(b), 1), leastErrors), mostErrors)
}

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
	seen, clean := map[string]bool{}, any(root)
	out := []Error{}
	var bad [][]any
	many := most(root)
	full := func() bool { return len(out) >= many }
	add := func(e Error) {
		if !seen[e.Path] && !full() {
			seen[e.Path] = true
			out = append(out, e)
		}
	}
	for range rounds {
		err := t.unify(clean).Validate(cue.Concrete(state == Complete), cue.All())
		before := len(bad)
		for _, e := range errors.Errors(err) {
			p := docpath.Blamed(root, e.Path())
			at := docpath.Pointer(p)
			if seen[at] || strings.HasPrefix(at, "/_") {
				continue // a disjunction gives one error per choice; a hidden field follows from a wrong one
			}
			if full() {
				break
			}
			v, _ := docpath.Get(root, p)
			for _, w := range t.inside(p, v, e.Error()) {
				add(t.errorAt(root, clean, w.at, w.msg, err))
			}
			seen[at], bad = true, append(bad, p)
		}
		if len(bad) == before {
			break
		}
		for _, p := range bad[before:] {
			clean = docpath.Without(clean, p)
		}
		if full() {
			break
		}
	}
	if len(bad) == 0 { // the common case, and no field is unknown
		if state == Complete {
			return t.broken(root, root, nil)
		}
		return out
	}
	// CUE leaves out a field whose place a wrong value took away (the marks of a wrong criterion key): the gate
	// names each such field as unknown, read against the instance without every wrong field found.
	if !full() {
		right := t.unify(clean).Validate(cue.All()) == nil
		t.unknown(root, clean, nil, func(p []any) bool { // CUE is not asked anew for a field of what is right that the template has whatever the instance holds
			_, held := docpath.Get(clean, p)
			k, _ := p[len(p)-1].(string)
			return !right || !held || !docpath.At(t.schema, p[:len(p)-1]).Allows(cue.Str(k))
		}, add)
	}
	more := full()
	out = slices.DeleteFunc(out, func(e Error) bool { // CUE names a list beside its wrong entry
		v, _ := docpath.Under(root, e.Path)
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
			if slices.ContainsFunc(out, func(e Error) bool { return e.Path == docpath.Pointer(p) }) {
				clean = docpath.Without(clean, p)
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
			if q := docpath.Pointer(p); q != e.Path && !strings.HasPrefix(e.Path, q+"/") && !strings.HasPrefix(q, e.Path+"/") {
				doc = docpath.Without(doc, p)
			}
		}
		if !stands {
			for _, x := range errors.Errors(t.unify(doc).Validate(cue.All())) {
				p := docpath.Pointer(docpath.Blamed(doc, x.Path()))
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
		rule := it.Selector().Unquoted()
		out = append(out, Error{Path: at, Rule: RuleBroken, Observed: observed(root, docpath.Path(root, docpath.Tokens(at))), Allowed: rule,
			Remedy: "change " + at + " so that this holds: " + rule})
	}
	return out
}

// unknown walks v, the instance at the path p, and gives each field that the template, unified with clean without
// that field, does not allow there. may says whether that can be.
func (t *Template) unknown(v, clean any, p []any, may func([]any) bool, add func(Error)) {
	switch x := v.(type) {
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(x)) {
			kp := append(slices.Clone(p), any(k))
			if may(kp) {
				rest := docpath.Without(clean, kp)
				parent := docpath.At(t.unify(rest), p)
				if _, held := docpath.Get(rest, p); held && !parent.Allows(cue.Str(k)) {
					b, _ := json.Marshal(x[k])
					add(t.noField(kp, string(b), docpath.Names(parent), clean))
					continue
				}
			}
			if f := docpath.At(t.schema, kp); f.Exists() && f.IncompleteKind() == cue.TopKind {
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

// noField gives the error of the place p, which is not among the fields names that inst can have there.
func (t *Template) noField(p []any, observed string, names []string, inst any) Error {
	ptr, allowed := docpath.Pointer(p), strings.Join(t.order(names, p[:len(p)-1], inst), ", ")
	return Error{Path: ptr, Rule: RuleUnknown, Observed: observed, Allowed: allowed,
		Remedy: "remove " + ptr + ", or use one of the fields " + t.Ref() + " has there: " + allowed}
}

// observed gives the value at the path p as JSON, or nothing.
func observed(root any, p []any) string {
	v, ok := docpath.Get(root, p)
	if !ok {
		return "nothing"
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// errorAt gives the error of the place p of root that CUE names with the message msg, found in clean: root
// without the wrong fields found before.
func (t *Template) errorAt(root map[string]any, clean any, p []any, msg string, all error) Error {
	if len(p) == 0 {
		return Error{Rule: RuleValue, Observed: "the whole instance", Allowed: firstLine(all),
			Remedy: "fix what the template " + t.Ref() + " names"}
	}
	rest := docpath.Without(clean, p)
	may, own := docpath.At(t.unify(rest), p), docpath.At(t.schema, p)
	e := Error{Path: docpath.Pointer(p), Rule: RuleValue, Observed: observed(root, p)}
	switch {
	case strings.HasSuffix(msg, "field not allowed"):
		return t.noField(p, e.Observed, docpath.Names(docpath.At(t.unify(rest), p[:len(p)-1])), rest)
	case strings.HasSuffix(msg, "field is required but not present") || e.Observed == "nothing": // a field with no mark and no value too
		e.Rule, e.Observed, e.Allowed = RuleMissing, "nothing", allowedOf(may)
		e.Remedy = "add " + e.Path + ": a complete " + t.Ref() + " needs it; or keep the state draft"
	default:
		if _, isEntry := p[len(p)-1].(int); isEntry && !strings.HasPrefix(e.Observed, "{") { // an entry that is gone gives its place to the next one
			list := p[:len(p)-1]
			may = docpath.At(t.unify(docpath.Without(clean, list)), list).LookupPath(cue.MakePath(cue.AnyIndex))
		}
		if !may.Exists() { // a wrong entry takes the whole list away
			may = own
		}
		e.Allowed = allowedOf(may)
		e.Remedy = "set " + e.Path + " to a value " + t.Ref() + " allows: " + e.Allowed
	}
	e.Example, e.Constraint = t.example(p), asCUE(own)
	return e
}

// place is a wrong place below another one: its path, and the message of CUE.
type place struct {
	at  []any
	msg string
}

// inside gives the wrong places in the value x at the path p of the instance, for CUE names a list or an object with a wrong
// value in it as one wrong place. It is p with the message msg of CUE when x itself is wrong, such as a list that is too short.
func (t *Template) inside(p []any, x any, msg string) []place {
	var out []place
	if tmpl := docpath.At(t.schema, p); tmpl.Exists() {
		walk(x, tmpl.Unify(docpath.Value(t.ctx, x)), tmpl, p, func(at []any, msg string) { out = append(out, place{at, msg}) })
	}
	if out = slices.DeleteFunc(out, func(w place) bool { return len(w.at) == len(p) }); len(out) == 0 {
		return []place{{p, msg}}
	}
	return out // a disjunction gives one message per choice
}

// walk calls add for each place of x that the template tmpl does not allow; v is x unified with it. It goes into an object
// field by field and into a list element by element; a value with nothing wrong below it is wrong as a whole.
func walk(x any, v, tmpl cue.Value, at []any, add func([]any, string)) {
	err := v.Validate(cue.Concrete(true))
	if err == nil {
		return
	}
	found := false
	wrong := func(p []any, msg string) { found = true; add(p, msg) }
	switch x := x.(type) {
	case []any:
		for i, e := range x {
			if held := v.LookupPath(cue.MakePath(cue.Index(i))); held.Exists() {
				walk(e, held, docpath.At(tmpl, []any{i}), append(slices.Clone(at), i), wrong)
			}
		}
	case map[string]any:
		it, no := v.Fields(cue.Optional(true))
		for no == nil && it.Next() {
			sel := it.Selector()
			p := append(slices.Clone(at), any(sel.Unquoted()))
			switch mark := sel.ConstraintType(); {
			case !tmpl.Allows(sel): // asked of the template: the unified value has lost its closedness at a conflict
				wrong(p, "field not allowed")
			case mark == cue.RequiredConstraint:
				wrong(p, "field is required but not present")
			case mark != cue.OptionalConstraint:
				walk(x[sel.Unquoted()], it.Value(), docpath.At(tmpl, p[len(p)-1:]), p, wrong)
			}
		}
		found = found || no == nil
	}
	if !found {
		add(at, errors.Errors(err)[0].Error())
	}
}

// asCUE gives a constraint as CUE writes it, on one line and short.
func asCUE(v cue.Value) string {
	if !v.Exists() {
		return ""
	}
	s := strings.Join(strings.Fields(fmt.Sprint(v)), " ")
	if strings.IndexAny(s, "!=<>") == 0 { // CUE prints string & !="" as !="": name the kind before a bare bound or pattern
		s = v.IncompleteKind().String() + " & " + s
	}
	return short(s)
}

// short cuts a long text of CUE.
func short(s string) string {
	if len(s) > 160 {
		return s[:157] + "..."
	}
	return s
}

// order sorts the field names of the struct at the path p: first as the template declares them there, then the
// names the template takes from the instance inst (such as the criterion keys of marks) in the order the instance
// names them, then the rest by name.
func (t *Template) order(names []string, p []any, inst any) []string {
	rank := docpath.Names(docpath.At(t.schema, p))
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
			rank = append(rank, x)
		}
	}
	mention(inst)
	at := func(n string) int {
		if i := slices.Index(rank, n); i >= 0 {
			return i
		}
		return len(rank) // one that nobody names comes last
	}
	out := slices.Clone(names)
	slices.SortStableFunc(out, func(a, b string) int { return cmp.Or(at(a)-at(b), strings.Compare(a, b)) })
	return out
}

// unify gives the content definition unified with the instance v.
func (t *Template) unify(v any) cue.Value { return t.schema.Unify(docpath.Value(t.ctx, v)) }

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
		return "an object with " + strings.Join(docpath.Names(e), ", ")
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
	return short(s)
}

func firstLine(err error) string { s, _, _ := strings.Cut(err.Error(), "\n"); return s }
