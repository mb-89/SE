package items

// This file joins the derivations (IT2.3, values/derive.go) to the index. It resolves the input links of each
// derived value, follows chains of derived values, keeps each computed result with its inputs (C11.d), and gives
// the findings values.flow and values.derive. Nothing is written to a file (C11.b).

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"se/internal/errid"
	"se/internal/items/values"
	"se/internal/msg"
)

// The rules of the derivation findings. Each has the severity error.
const (
	RuleValueFlow   = string(errid.ValuesFlow)   // a derivation that does more than calculate (C11.c)
	RuleValueDerive = string(errid.ValuesDerive) // a derivation that cannot compute: units, cycle, input, division by zero
)

// fieldDerived is the derived field of items/get with the computed values of the item itself.
const fieldDerived = "se.derived"

// keptValues holds the computed results and the compiled calculations. Its own lock lets a reader under the index's
// read lock keep a result.
type keptValues struct {
	once     sync.Once
	checker  *values.Checker // the value shape and the CUE context (values.New)
	mu       sync.Mutex
	results  map[string]keptResult         // <path>#<name> to the kept result
	compiled map[string]*values.Derivation // calculation text to its compiled form
}

// keptResult is a kept result and the unit its definition declared.
type keptResult struct {
	values.Cached
	unit string
}

// cycleError is a derived value that uses itself.
type cycleError struct{ chain []string }

func (e *cycleError) Error() string {
	return "the value uses itself through " + strings.Join(e.chain, ", then ")
}

// look reads the index, either under the caller's lock (held) or with a read lock per call (locked).
type look struct {
	get     func(p string) (Entry, bool)
	resolve func(target string) string
}

// held reads the index while the caller holds its lock.
func (x *Index) held() look {
	return look{
		get: func(p string) (Entry, bool) {
			e, ok := x.entries[p]
			if !ok {
				return Entry{}, false
			}
			return *e, true
		},
		resolve: x.resolve,
	}
}

// locked reads the index with a read lock per call.
func (x *Index) locked() look {
	return look{
		get: x.Get,
		resolve: func(t string) string {
			x.mu.RLock()
			defer x.mu.RUnlock()
			return x.resolve(t)
		},
	}
}

// values gives the checker of the value shape, made at the first use.
func (x *Index) values() *values.Checker {
	x.kept.once.Do(func() { x.kept.checker = values.New() })
	return x.kept.checker
}

// compile gives the compiled calculation, compiled once per text.
func (x *Index) compile(calc string) (*values.Derivation, error) {
	x.kept.mu.Lock()
	d, ok := x.kept.compiled[calc]
	x.kept.mu.Unlock()
	if ok {
		return d, nil
	}
	d, err := x.values().Compile(calc)
	if err != nil {
		return nil, err
	}
	x.kept.mu.Lock()
	if x.kept.compiled == nil {
		x.kept.compiled = map[string]*values.Derivation{}
	}
	x.kept.compiled[calc] = d
	x.kept.mu.Unlock()
	return d, nil
}

// valueAt gives the value name of the item at p. A derived value is computed: from the kept result when no input
// changed, else again (C11.d). stack holds the derived values on the way here, to find a cycle.
func (x *Index) valueAt(l look, p, name string, stack []string) (values.Value, error) {
	e, ok := l.get(p)
	if !ok {
		return values.Value{}, fmt.Errorf("no item %s", p)
	}
	vs, _ := x.values().Parse(e.Fields)
	v, ok := vs[name]
	if !ok {
		return values.Value{}, fmt.Errorf("%s has no value %s", e.ID, name)
	}
	if v.Kind != values.Derived {
		return v, nil
	}
	key := p + "#" + name
	if i := slices.Index(stack, key); i >= 0 {
		return values.Value{}, &cycleError{chain: append(slices.Clone(stack[i+1:]), key)}
	}
	d, in, err := x.inputsOf(l, p, v, append(stack, key))
	if err != nil {
		return values.Value{}, err
	}
	x.kept.mu.Lock()
	c, ok := x.kept.results[key]
	x.kept.mu.Unlock()
	if ok && c.Derive == v.Derive && c.unit == v.Unit && len(c.Stale(in)) == 0 {
		return c.Result, nil
	}
	r, err := d.Eval(in, v.Unit)
	if err != nil {
		return values.Value{}, err
	}
	r.Name = name
	x.kept.mu.Lock()
	if x.kept.results == nil {
		x.kept.results = map[string]keptResult{}
	}
	x.kept.results[key] = keptResult{Cached: values.Cached{Derive: v.Derive, Inputs: in, Result: r}, unit: v.Unit}
	x.kept.mu.Unlock()
	return r, nil
}

// inputsOf compiles the derived value v of the item at p and gives the value of each of its input links. A link
// [[#name]] is a value of the same item.
func (x *Index) inputsOf(l look, p string, v values.Value, stack []string) (*values.Derivation, map[string]values.Value, error) {
	d, err := x.compile(v.Derive)
	if err != nil {
		return nil, nil, err
	}
	in := map[string]values.Value{}
	for _, link := range d.Inputs() {
		at := p
		if !strings.HasPrefix(link, "#") {
			at = l.resolve(link)
			if at == "" {
				return nil, nil, fmt.Errorf("the input [[%s]] reaches no item", link)
			}
		}
		name := valueName(anchor(link))
		if name == "" {
			return nil, nil, fmt.Errorf("the input [[%s]] names no value", link)
		}
		iv, err := x.valueAt(l, at, name, stack)
		var cyc *cycleError
		if errors.As(err, &cyc) {
			return nil, nil, err
		}
		if err != nil {
			return nil, nil, fmt.Errorf("the input [[%s]]: %v", link, err)
		}
		in[link] = iv
	}
	return d, in, nil
}

// cached gives the kept result of the value name of the item at p.
func (x *Index) cached(p, name string) (values.Cached, bool) {
	x.kept.mu.Lock()
	defer x.kept.mu.Unlock()
	c, ok := x.kept.results[p+"#"+name]
	return c.Cached, ok
}

// stale names the inputs of the kept result of p#name whose values changed since it was computed. It computes
// nothing and keeps nothing.
func (x *Index) stale(p, name string) []string {
	c, ok := x.cached(p, name)
	if !ok {
		return nil
	}
	l := x.locked()
	e, ok := l.get(p)
	if !ok {
		return []string{p}
	}
	vs, _ := x.values().Parse(e.Fields)
	v, ok := vs[name]
	if !ok || v.Kind != values.Derived {
		return []string{p + "#" + name}
	}
	_, in, err := x.inputsOf(l, p, v, []string{p + "#" + name})
	if err != nil {
		return slices.Sorted(maps.Keys(c.Inputs))
	}
	return c.Stale(in)
}

// derivedList gives se.derived of the item e: each derived value that computes, in name order.
func (x *Index) derivedList(e Entry) []any {
	vs, _ := x.values().Parse(e.Fields)
	var out []any
	for _, n := range slices.Sorted(maps.Keys(vs)) {
		if vs[n].Kind != values.Derived {
			continue
		}
		r, err := x.valueAt(x.locked(), e.Path, n, nil)
		if err != nil {
			continue
		}
		out = append(out, map[string]any{"name": n, "derive": r.Derive, "value": r.Value, "unit": r.Unit,
			"guess": r.Guess, "shown": r.Marked()})
	}
	return out
}

// deriveFindings adds a finding for each derived value of the item e at p that does not compute. The caller holds
// the read lock.
func (x *Index) deriveFindings(p string, e *Entry, vs map[string]values.Value, byID map[string]msg.Finding) {
	for _, n := range slices.Sorted(maps.Keys(vs)) {
		if vs[n].Kind != values.Derived {
			continue
		}
		_, err := x.valueAt(x.held(), p, n, nil)
		if err == nil {
			continue
		}
		cause := "the value " + n + " of " + e.ID + ": " + err.Error()
		var flow *values.FlowError
		if errors.As(err, &flow) {
			id := RuleValueFlow + "@" + p + "#" + n
			byID[id] = finding(RuleValueFlow, id, p, cause,
				"a derivation only calculates; logic with flow lives in SE's code (C11.c)",
				"remove "+flow.Construct+" from the calculation of "+n+", or write "+n+" as a plain value")
			continue
		}
		id := RuleValueDerive + "@" + p + "#" + n
		byID[id] = finding(RuleValueDerive, id, p, cause,
			"a derivation computes a number from named values whose units fit",
			"fix the calculation of "+n+" or its inputs")
	}
}
