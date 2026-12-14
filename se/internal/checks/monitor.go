// monitor.go is CK1.3: the rules of Checks run as monitors in the Checks module process (DEC-8d, DEC-U46). The hub
// asks the monitor once per workspace when a declared input changes; the monitor gives the open set findings/checks.
package checks

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// Inputs are the declared inputs of one ask, pushed by the hub, and the capability of the ask.
type Inputs struct {
	Port         sio.HubPort    // the capability of this ask: vc/read of its workspace
	Session      string         // the session of the asks; "" gives "se"
	Changed      []msg.Item     // items/changed: the items that changed on disk; fields.gone true: deleted
	Settings     []msg.Settings // settings/effective
	Open         []msg.Finding  // findings/checks as the hub holds it
	Results      []msg.Result   // results/tests
	ResultsKnown bool           // results/tests has a writer; false: its default, not provided

	rules []Rule // tests: the rule list; nil gives Rules()
}

// Sidecar is the private state of the monitor per workspace, which the hub keeps (DEC-U46).
type Sidecar struct {
	Head string `json:"head"` // the last head commit the tree rules ran on
}

// Outputs are the declared outputs of one ask.
type Outputs struct {
	Findings []msg.Finding // the whole open set, sorted by id
	Write    bool          // the open set changed: the hub writes findings/checks
}

// MonitorRule is the rule of the monitors' own failures: a rule that failed, or vc/read that failed (M5).
const MonitorRule = "checks.monitor"

// Run is one ask of the monitor (M1). It reads the head through vc/read; at a new head the tree rules run over the
// committed tree (M3). The item rules run over each changed item (M2). The output is the whole open set; Write
// is false when it did not change (M4). A rule that fails is one critical finding; the others still run (M5).
func Run(in Inputs, side Sidecar) (Outputs, Sidecar) {
	rules := in.rules
	if rules == nil {
		rules = Rules()
	}
	hv := &hubView{port: in.Port, session: in.Session, shown: map[string][]byte{}}
	if hv.session == "" {
		hv.session = "se"
	}
	open := map[string]msg.Finding{}
	for _, f := range in.Open {
		open[f.ID] = f
	}
	failed := map[string]string{} // the rule, or vc/read, to its error in this run
	ran := map[string]bool{}      // the rules that ran in this run: their old failure findings go
	drop := func(keep func(f msg.Finding) bool) {
		for id, f := range open {
			if !keep(f) {
				delete(open, id)
			}
		}
	}
	add := func(r Rule, fs []msg.Finding, err error) {
		ran[r.ID] = true
		if err != nil {
			failed[r.ID] = err.Error()
		}
		for _, f := range leveled(in.Settings, fs) {
			open[f.ID] = f
		}
	}
	c := Ctx{Stale: staleFrom(in.Results, in.ResultsKnown)}

	head, err := hv.head()
	ran["vc/read"] = true
	if err != nil {
		failed["vc/read"] = err.Error()
	}
	if err == nil && head != "" && head != side.Head { // the tree rules, at a new head
		hv.at = head
		c.View = hv
		for _, r := range rules {
			if !r.Tree {
				continue
			}
			drop(func(f msg.Finding) bool { return !r.owns(f.Rule) })
			ps, err := hv.Paths()
			if err != nil {
				add(r, nil, err)
				continue
			}
			var all []msg.Finding
			var errs []error
			if r.Reads == nil {
				fs, err := r.run(c, Doc{})
				all, errs = fs, append(errs, err)
			}
			for _, p := range ps {
				if r.Reads == nil || !r.Reads(p) {
					continue
				}
				b, err := hv.Read(p)
				if err == nil {
					var fs []msg.Finding
					fs, err = r.run(c, Doc{Path: p, Data: b})
					all = append(all, fs...)
				}
				errs = append(errs, err)
			}
			add(r, all, errors.Join(errs...))
		}
		side.Head = head
	}

	if len(in.Changed) > 0 { // the item rules, over the changed items, with the changed items on top of the tree
		hv.at = head
		over := &overView{base: hv, items: map[string]*msg.Item{}}
		for i := range in.Changed {
			it := &in.Changed[i]
			over.items[it.Path] = it
		}
		c.View = over
		for _, r := range rules {
			if r.Tree {
				continue
			}
			var all []msg.Finding
			var errs []error
			did := false
			for _, it := range in.Changed {
				if r.Reads == nil || !r.Reads(it.Path) {
					continue
				}
				did = true
				drop(func(f msg.Finding) bool { return f.Path != it.Path || !r.owns(f.Rule) })
				if deleted(it) {
					continue
				}
				fs, err := r.run(c, Doc{Path: it.Path, Data: []byte(it.Body), Item: &it})
				all, errs = append(all, fs...), append(errs, err)
			}
			if did {
				add(r, all, errors.Join(errs...))
			}
		}
	}

	for _, f := range in.Open { // the levels in force now; a rule that is off reports nothing
		if g, ok := open[f.ID]; ok && !strings.HasPrefix(f.Rule, MonitorRule) {
			if r, ok := ruleOf(rules, f.Rule); ok && r.Full == nil {
				if s, on := Level(in.Settings, f.Rule, r.Severity); !on {
					delete(open, f.ID)
				} else {
					g.Severity = s
					open[f.ID] = g
				}
			}
		}
	}
	for name := range ran { // the failures of this run replace those of the runs before
		id := ID(MonitorRule, name, 0, "")
		delete(open, id)
		if e, ok := failed[name]; ok {
			open[id] = New(MonitorRule, "critical", name, 0, "", "the rule "+name+" failed: "+e,
				"every rule of Checks runs on every change", "report it; SE's checks are not in force for "+name)
		}
	}

	out := make([]msg.Finding, 0, len(open))
	for _, id := range slices.Sorted(mapKeysOf(open)) {
		out = append(out, open[id])
	}
	return Outputs{Findings: out, Write: !same(out, in.Open)}, side
}

// deleted says whether a changed item is the item of a deleted file (fields.gone).
func deleted(it msg.Item) bool { g, _ := it.Fields["gone"].(bool); return g }

// ruleOf gives the rule of the list that reports rule.
func ruleOf(rules []Rule, rule string) (Rule, bool) {
	for _, r := range rules {
		if r.owns(rule) {
			return r, true
		}
	}
	return Rule{}, false
}

// staleFrom tells from results/tests whether the suite of an I/O module is stale: no passing result of its suite.
func staleFrom(results []msg.Result, known bool) func(m Module) (bool, bool) {
	return func(m Module) (bool, bool) {
		if !known {
			return false, false
		}
		return !slices.ContainsFunc(results, func(r msg.Result) bool { return r.Test == m.Suite && r.Pass }), true
	}
}

// same says whether two open sets hold the same findings, the hub's stamps left out.
func same(a, b []msg.Finding) bool {
	if len(a) != len(b) {
		return false
	}
	key := func(f msg.Finding) msg.Finding { f.Stamp = msg.Stamp{}; return f }
	m := map[string]msg.Finding{}
	for _, f := range b {
		m[f.ID] = key(f)
	}
	for _, f := range a {
		if g, ok := m[f.ID]; !ok || g != key(f) {
			return false
		}
	}
	return true
}

func mapKeysOf[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// hubView is the committed tree at a head, read through vc/read in one ask. Its reads are kept for the ask.
type hubView struct {
	port    sio.HubPort
	session string
	at      string            // the head
	paths   []string          // the files at the head; nil until read
	shown   map[string][]byte // the files read
}

// ask asks vc/read and gives its item.
func (v *hubView) ask(args map[string]any) (*msg.Item, error) {
	if v.port == nil {
		return nil, errors.New("no port to vc/read")
	}
	ms, err := v.port.Call("vc/read", &msg.Request{Stamp: msg.Stamp{Type: "request", V: msg.Version("request")},
		Kind: "vc/read", Args: args, Actor: "agent", Session: v.session})
	if err != nil {
		return nil, err
	}
	if len(ms) != 1 {
		return nil, fmt.Errorf("vc/read %v gave %d messages, not one item", args["op"], len(ms))
	}
	it, ok := ms[0].(*msg.Item)
	if !ok {
		return nil, fmt.Errorf("vc/read %v gave a %s, not an item", args["op"], msg.NameOf(ms[0]))
	}
	return it, nil
}

// head gives the id of the head commit; "" when the answer has no commit (no commit yet).
func (v *hubView) head() (string, error) {
	it, err := v.ask(map[string]any{"op": "log", "ref": "HEAD"})
	if err != nil {
		return "", err
	}
	log, _ := it.Fields["log"].([]any)
	if len(log) == 0 {
		return "", nil
	}
	c, _ := log[0].(map[string]any)
	id, _ := c["id"].(string)
	return id, nil
}

func (v *hubView) Paths() ([]string, error) {
	if v.paths != nil {
		return v.paths, nil
	}
	if v.at == "" {
		return []string{}, nil
	}
	it, err := v.ask(map[string]any{"op": "files", "ref": v.at})
	if err != nil {
		return nil, err
	}
	ps := []string{}
	switch fs := it.Fields["files"].(type) {
	case []any:
		for _, p := range fs {
			if s, ok := p.(string); ok {
				ps = append(ps, s)
			}
		}
	case []string:
		ps = append(ps, fs...)
	}
	slices.Sort(ps)
	v.paths = ps
	return ps, nil
}

func (v *hubView) Read(p string) ([]byte, error) {
	if b, ok := v.shown[p]; ok {
		return b, nil
	}
	ps, err := v.Paths()
	if err != nil {
		return nil, err
	}
	if _, ok := slices.BinarySearch(ps, p); !ok {
		return nil, sio.ErrNotFound
	}
	it, err := v.ask(map[string]any{"op": "show", "ref": v.at, "path": p})
	if err != nil {
		return nil, err
	}
	v.shown[p] = []byte(it.Body)
	return v.shown[p], nil
}

// overView is the committed tree with the changed items on top: a deleted item is gone, a new one is there.
type overView struct {
	base  View
	items map[string]*msg.Item
}

func (v *overView) Read(p string) ([]byte, error) {
	if it, ok := v.items[p]; ok {
		if deleted(*it) {
			return nil, sio.ErrNotFound
		}
		return []byte(it.Body), nil
	}
	return v.base.Read(p)
}

func (v *overView) Paths() ([]string, error) {
	ps, err := v.base.Paths()
	if err != nil {
		return nil, err
	}
	out := slices.Clone(ps)
	for p, it := range v.items {
		i, found := slices.BinarySearch(out, p)
		switch {
		case deleted(*it) && found:
			out = slices.Delete(out, i, i+1)
		case !deleted(*it) && !found:
			out = slices.Insert(out, i, p)
		}
	}
	return out, nil
}
