package checks

import (
	"fmt"
	"path"
	"slices"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/state"
)

// The rules that read the trace as a whole: only the graph knows what an ID is and what hangs on it. The owner of the
// findings runs them when a node changed, and a check without an owner once, at its end. Each is a pure function of the
// graph.

const (
	testRule   = string(errid.TraceTestNotRequirement) // a test that names no requirement (F31.b)
	servedRule = string(errid.TraceUnserved)           // a requirement that nothing serves (F57.a)
	// clippedRule is the rule that nothing in the work links to what is in the backlog (F53.c)
	clippedRule = string(errid.TraceClipped)
)

// graphRule is one rule of the graph. Its findings have no severity: atLevel gives it.
type graphRule struct {
	id   string
	find func(g *graph) []Finding
}

// graphRules are the rules of the graph; the open looks are a rule of their own, for they ask Git (looks).
func graphRules() []graphRule {
	return []graphRule{{testRule, testsWithoutRequirement}, {servedRule, unserved}, {clippedRule, linksIntoBacklog}}
}

// graphIDs are the IDs of the rules of the graph.
func graphIDs() []string {
	var out []string
	for _, r := range graphRules() {
		out = append(out, r.id)
	}
	return out
}

// judged gives the findings of every rule of the graph.
func (g *graph) judged() []Finding {
	out := []Finding{}
	for _, r := range graphRules() {
		for _, f := range r.find(g) {
			f.Rule = r.id
			out = append(out, f)
		}
	}
	return out
}

// atLevel gives those of fs whose rule is on, at the level in force in in.
func atLevel(in state.Layers, fs []Finding) []Finding {
	out := []Finding{}
	for _, f := range fs {
		if severity, on := level(in, f.Rule, ""); on {
			if f.Severity != "info" { // a place that does not fit waits for the person, and stops nothing on the way there
				f.Severity = severity
			}
			out = append(out, f)
		}
	}
	return out
}

// graphChanges gives what to keep and to close so that the rules ids have the findings now and no other: a closed one for
// each file with an old or a new finding of a rule, then now.
func graphChanges(x sio.IO, ids []string, now []Finding) ([]Finding, error) {
	o, err := openAt(x, ids[0]) // the rules of the graph share one set
	if err != nil {
		return nil, err
	}
	var out []Finding
	seen := map[[2]string]bool{}
	for _, f := range slices.Concat(now, o.Findings) {
		if at := [2]string{f.Rule, f.Path}; slices.Contains(ids, f.Rule) && !seen[at] {
			seen[at] = true
			out = append(out, api.Closed(f.Rule, f.Path))
		}
	}
	return append(out, now...), nil
}

// keptGraph gives the changes fs of graphChanges as they are kept: of each file, the findings of the rules ids.
func keptGraph(ids []string, fs []Finding) (out []keptFile, err error) {
	by, order := map[string][]Finding{}, []string{}
	for _, f := range fs {
		if _, ok := by[f.Path]; !ok {
			order = append(order, f.Path)
		}
		if by[f.Path] = by[f.Path]; f.Severity != "" {
			by[f.Path] = append(by[f.Path], f)
		}
	}
	slices.Sort(order)
	for _, p := range order {
		shaped, err := ShapeAll(by[p])
		if err != nil {
			return nil, err
		}
		out = append(out, keptFile{p: p, ids: ids, shaped: shaped})
	}
	return out, nil
}

// perFile gives one finding for each file of the nodes, in the order of the graph, at the line of its first node.
func perFile(nodes []Node, find func(ns []Node) Finding) []Finding {
	by, order := map[string][]Node{}, []string{}
	for _, n := range nodes {
		if by[n.Path] == nil {
			order = append(order, n.Path)
		}
		by[n.Path] = append(by[n.Path], n)
	}
	var out []Finding
	for _, p := range order {
		f := find(by[p])
		f.Path, f.Line = p, by[p][0].Line
		out = append(out, f)
	}
	return out
}

// linksIntoBacklog is trace.clipped: each link from the work to what is in the backlog. A link out of the backlog is no
// matter: the graph does not hold what makes it.
func linksIntoBacklog(g *graph) []Finding {
	if len(g.clipped) == 0 {
		return nil
	}
	var out []Finding
	for _, n := range g.nodes {
		for _, l := range n.On {
			if _, _, ok := g.find(l.ID); ok || !g.inBacklog(l.ID) {
				continue
			}
			name, too := n.ID, ""
			if n.ID != n.Path && n.Kind != kindTest { // an item can go into the backlog too, code and a test cannot
				name, too = n.ID+" ("+n.Path+")", " backlog "+n.ID+" too,"
			}
			out = append(out, Finding{Path: n.Path, Line: n.Line, Cause: fmt.Sprintf("%s traces to %s, which is backlogged", name, l.ID),
				Remedy: "drop the link," + too + " or unbacklog " + l.ID})
		}
	}
	return out
}

// testsWithoutRequirement is trace.test-not-requirement: the tests of a file with a trace line that name no requirement. A
// test that names what the graph does not know is silent: chk-028 and nameless tell of it, and chk-035 of a contract use.
// So is one that names an item of no kind, for it can be a requirement, and one with no line in a module, which is its trace.
func testsWithoutRequirement(g *graph) []Finding {
	names := func(n Node) (others []string, bare bool) {
		for _, l := range n.On {
			i, _, ok := g.find(l.ID)
			if !ok || g.nodes[i].Kind == "" || g.requires(g.nodes[i].ID) {
				return nil, false
			}
			others = append(others, l.ID)
		}
		return others, true
	}
	var bare []Node
	for _, n := range g.nodes {
		if n.Kind != kindTest {
			continue
		}
		if len(n.On) == 0 && g.inModule != nil && g.inModule(n.Path) {
			continue
		}
		if _, is := names(n); is {
			bare = append(bare, n)
		}
	}
	return perFile(bare, func(ns []Node) Finding {
		var said []string
		for _, n := range ns {
			s := n.Name
			if s == "" { // a file that is one test
				s = path.Base(n.Path)
			}
			if others, _ := names(n); len(others) > 0 {
				s += " (serves " + few(others) + ")"
			}
			said = append(said, s)
		}
		head := "1 test names"
		if len(ns) > 1 {
			head = fmt.Sprintf("%d tests name", len(ns))
		}
		return Finding{Cause: fmt.Sprintf("%s: %s no requirement: %s", ns[0].Path, head, few(said)),
			Remedy: "write above each test the comment line serves: <id>, with the ID of its requirement"}
	})
}

// requires says whether a requirement has the ID, also when another item, such as a contract, has it too.
func (g *graph) requires(id string) bool {
	return slices.ContainsFunc(g.nodes, func(n Node) bool { return n.ID == id && n.Kind == items.KindRequirement })
}

// unserved is trace.unserved: the requirements that no design, no code and no test names. While the project has none that
// is served, it says nothing: the requirements come before the design.
func unserved(g *graph) []Finding {
	var open []Node
	some := false
	for i, n := range g.nodes {
		if n.Kind != items.KindRequirement {
			continue
		}
		if slices.ContainsFunc(g.below[i], func(e edge) bool {
			return e.why == whyServes && stage(g.nodes[e.to].Kind) > stage(items.KindRequirement)
		}) {
			some = true
			continue
		}
		open = append(open, n)
	}
	if !some {
		return nil
	}
	return perFile(open, func(ns []Node) Finding {
		var ids []string
		for _, n := range ns {
			ids = append(ids, n.ID)
		}
		head := "1 requirement has"
		if len(ns) > 1 {
			head = fmt.Sprintf("%d requirements have", len(ns))
		}
		return Finding{Cause: fmt.Sprintf("%s: %s no design, no code and no test: %s", ns[0].Path, head, few(ids)),
			Remedy: "add serves: <id> to what serves it; or drop the requirement, or put it into the backlog"}
	})
}
