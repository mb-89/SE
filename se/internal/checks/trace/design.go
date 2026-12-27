// Package trace is the design branch of the trace (CK2.1, F31.a, DEC-8e): requirement ← element or function ←
// option or code file, and test → requirement. It derives the trace from what exists; nobody writes link tables.
// Readers turn items, code files and tests into a plain node list; Derive is pure and in memory.
//
// traces: CK2.1
package trace

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// Name is the value the trace is written to.
const Name = checks.TraceName

// The rules of the trace findings.
const (
	RuleOrphan  = string(errid.TraceOrphan)  // warning: a code file, element or test that traces to nothing (F31)
	RuleUnknown = string(errid.TraceUnknown) // error: a link to an id that no node has
	RuleClipped = string(errid.TraceClipped) // error: a link into a backlogged branch from outside it (F53.c)
)

// Node is one thing of the trace: an item, a code file or a test.
type Node struct {
	ID, Kind string
	Path     string   // the file; "" for a node of no file (the parity adapter)
	Traces   []string // the ids it traces to: upstream
	State    string   // "open" or "closed" for a change request; "backlogged" clips the node's branch
	Touches  []string // the ids a change request touches
	Need     bool     // something must trace to it, else it is a gap (unserved)
	Up       bool     // it must trace to something, else it is an orphan
	Parts    []string // a whole (a candidate): the ids of its parts
	Covers   string   // a whole: the kind of which each node must be reached by a part
	Absent   map[string]string
}

// Mark is one mark of the trace. Rules: unserved (nothing serves ID), orphan (ID traces to nothing), unknown and
// clipped (ID traces to To), incomplete (no part of the whole ID reaches To), absent (To is absent from ID by
// decision), absent-covered (To is absent from ID by decision, but a part reaches it).
type Mark struct{ Rule, ID, To string }

// Result is the derived trace: the message, the marks, and the findings for findings/checks.
type Result struct {
	Trace    msg.Trace
	Marks    []Mark
	Findings []msg.Finding
}

// Derive derives the trace of the nodes. The first node with an id wins.
func Derive(nodes []Node) Result {
	byID := map[string]*Node{}
	for i := range nodes {
		if _, ok := byID[nodes[i].ID]; !ok {
			byID[nodes[i].ID] = &nodes[i]
		}
	}
	below := map[string][]string{} // id to the ids that trace to it
	for _, n := range nodes {
		for _, t := range n.Traces {
			if _, ok := byID[t]; ok && !slices.Contains(below[t], n.ID) {
				below[t] = append(below[t], n.ID)
			}
		}
	}
	down := func(id string) []string { // the ids below id, through every node between; id not included
		seen := map[string]bool{id: true}
		var out []string
		for q := []string{id}; len(q) > 0; q = q[1:] {
			for _, b := range below[q[0]] {
				if !seen[b] {
					seen[b] = true
					out = append(out, b)
					q = append(q, b)
				}
			}
		}
		slices.Sort(out)
		return out
	}

	tr := msg.Trace{Type: "trace", V: msg.Version("trace"), Links: map[string][]string{},
		Orphans: []string{}, Suspects: map[string][]string{}, Clipped: []string{}}
	// A backlogged node clips itself and each node whose links all go into the clipped branch. A node that also
	// links elsewhere stays: its link in is an error; a link out of the branch is ignored.
	clipped := map[string]bool{}
	for _, n := range nodes {
		if n.State == "backlogged" {
			clipped[n.ID] = true
		}
	}
	for grew := len(clipped) > 0; grew; {
		grew = false
		for _, n := range nodes {
			known := slices.DeleteFunc(slices.Clone(n.Traces), func(t string) bool { return byID[t] == nil })
			if !clipped[n.ID] && len(known) > 0 && !slices.ContainsFunc(known, func(t string) bool { return !clipped[t] }) {
				clipped[n.ID], grew = true, true
			}
		}
	}
	tr.Clipped = sortedSet(clipped)

	var r Result
	for _, n := range nodes {
		if bs := below[n.ID]; len(bs) > 0 {
			tr.Links[n.ID] = sorted(bs)
		}
		if len(n.Touches) > 0 {
			tr.Links[n.ID] = sorted(append(tr.Links[n.ID], n.Touches...))
		}
		if n.State == "open" {
			for _, t := range n.Touches {
				if ds := down(t); len(ds) > 0 {
					tr.Suspects[t] = sorted(append(tr.Suspects[t], ds...))
				}
			}
		}
		if n.Need && !clipped[n.ID] {
			if !slices.ContainsFunc(below[n.ID], func(b string) bool { return !clipped[b] }) {
				r.Marks = append(r.Marks, Mark{"unserved", n.ID, ""})
				if tr.Links[n.ID] == nil {
					tr.Links[n.ID] = []string{} // a gap: nothing serves it
				}
			}
		}
		for _, t := range n.Traces {
			switch {
			case byID[t] == nil:
				r.Marks = append(r.Marks, Mark{"unknown", n.ID, t})
				r.Findings = append(r.Findings, finding(RuleUnknown, "error", n, t,
					label(n)+" traces to "+t+", which no item has", "every id a trace names is the id of an item",
					"fix the id, or add the item "+t))
			case clipped[t] && !clipped[n.ID]:
				r.Marks = append(r.Marks, Mark{"clipped", n.ID, t})
				r.Findings = append(r.Findings, finding(RuleClipped, "error", n, t,
					label(n)+" traces to "+t+", which is backlogged",
					"nothing outside a backlogged branch links into it (F53.c)",
					"drop the link, backlog "+n.ID+" too, or unbacklog "+t))
			}
		}
		if n.Up && len(n.Traces) == 0 && !clipped[n.ID] {
			r.Marks = append(r.Marks, Mark{"orphan", n.ID, ""})
			tr.Orphans = append(tr.Orphans, n.ID)
			remedy := "add traces: [<id>] to its front matter, naming what it serves"
			switch n.Kind {
			case "code":
				remedy = "add the comment line traces: <id> naming the element it implements"
			case "test":
				remedy = "add the doc comment line // Serves: <ids> naming the requirements it checks"
			}
			r.Findings = append(r.Findings, finding(RuleOrphan, "warning", n, "", label(n)+" traces to nothing",
				"every code file, element and test traces to an item (F31)", remedy))
		}
		if n.Covers != "" {
			r.Marks = append(r.Marks, whole(n, nodes, byID)...)
		}
	}
	slices.Sort(tr.Orphans)
	r.Trace = tr
	return r
}

// whole gives the marks of a whole: each node of the covered kind that no part reaches, and the absent ones.
func whole(n Node, nodes []Node, byID map[string]*Node) []Mark {
	got := map[string]bool{}
	for _, p := range n.Parts {
		if pn := byID[p]; pn != nil {
			for _, t := range pn.Traces {
				got[t] = true
			}
		}
	}
	var out []Mark
	for _, m := range nodes {
		if m.Kind != n.Covers {
			continue
		}
		_, absent := n.Absent[m.ID]
		switch {
		case absent && got[m.ID]:
			out = append(out, Mark{"absent-covered", n.ID, m.ID})
		case absent:
			out = append(out, Mark{"absent", n.ID, m.ID})
		case !got[m.ID]:
			out = append(out, Mark{"incomplete", n.ID, m.ID})
		}
	}
	return out
}

func label(n Node) string {
	if n.Path != "" && n.Path != n.ID && !strings.HasPrefix(n.ID, n.Path+"#") {
		return n.ID + " (" + n.Path + ")"
	}
	return n.ID
}

func finding(rule, severity string, n Node, part, cause, expectation, remedy string) msg.Finding {
	p := n.Path
	if p == "" {
		p = n.ID
	}
	if _, test, ok := strings.Cut(n.ID, "#"); ok && part == "" {
		part = test
	}
	return checks.New(rule, severity, p, 0, strings.ReplaceAll(part, " ", "_"), cause, expectation, remedy)
}

func sorted(s []string) []string {
	s = slices.Clone(s)
	slices.Sort(s)
	return slices.Compact(s)
}

func sortedSet(m map[string]bool) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// needs tells whether an item of the kind must be served (a requirement), and whether it must trace to something
// (an element, function, option, test or code file).
func needs(kind string) (need, up bool) {
	switch kind {
	case "requirement":
		return true, false
	case "element", "function", "option", "test", "code":
		return false, true
	}
	return false, false
}

var wiki = regexp.MustCompile(`\[\[([^\]|#]+)`)

// FromItems gives the nodes of items (D2): the id is the front matter id, else the file name; the links are
// `serves`, `traces` and the ids written inline as [[id]]. The kind is the front matter kind, else the template's
// name before its version.
func FromItems(items []*msg.Item) []Node {
	var out []Node
	for _, it := range items {
		f := it.Fields
		id, _ := f["id"].(string)
		if id == "" {
			id = strings.TrimSuffix(path.Base(it.Path), ".md")
		}
		kind, _ := f["kind"].(string)
		if kind == "" {
			kind, _, _ = strings.Cut(it.Template, "/")
		}
		n := Node{ID: id, Kind: kind, Path: it.Path, Touches: list(f["touches"])}
		n.State, _ = f["state"].(string)
		var ts []string
		ts = append(ts, list(f["serves"])...)
		ts = append(ts, list(f["traces"])...)
		for _, m := range wiki.FindAllStringSubmatch(it.Body, -1) {
			ts = append(ts, strings.TrimSpace(m[1]))
		}
		for _, t := range ts {
			if t != "" && t != id && !slices.Contains(n.Traces, t) {
				n.Traces = append(n.Traces, t)
			}
		}
		n.Need, n.Up = needs(kind)
		out = append(out, n)
	}
	return out
}

// list reads a front matter list of ids: a YAML list, or one id.
func list(v any) []string {
	switch x := v.(type) {
	case string:
		return ids(x)
	case []any:
		var out []string
		for _, e := range x {
			out = append(out, fmt.Sprint(e))
		}
		return out
	case []string:
		return x
	}
	return nil
}

func ids(s string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '[' || r == ']' }) {
		out = append(out, strings.Trim(f, `"'`))
	}
	return out
}

var (
	// tracesLine is the mark of a code file (D3, C30): a comment line `traces: <ids>`.
	tracesLine = regexp.MustCompile(`(?m)^\s*(?://|#|--|/?\*)\s*traces:\s*(.+?)\s*(?:\*/)?\s*$`)
	// servesLine is the doc comment line of a test (D4).
	servesLine = regexp.MustCompile(`^//\s*Serves:\s*(.+?)\s*$`)
	testFunc   = regexp.MustCompile(`^func (Test\w*)\(`)
)

// IsCode tells whether the trace reads the file at p as code: a source file of a language or a build script (F31).
func IsCode(p string) bool {
	switch path.Base(p) {
	case "Makefile", "Dockerfile", "RUNME", "Justfile":
		return true
	}
	return slices.Contains([]string{".go", ".py", ".js", ".jsx", ".ts", ".tsx", ".rs", ".java", ".kt", ".c", ".h",
		".cpp", ".cs", ".rb", ".swift", ".php", ".sh", ".ps1", ".mk"}, path.Ext(p))
}

// FromFile gives the nodes of a file (D3, D4). A Go test file gives one node per test function, linked by the
// "Serves:" line of its doc comment. Another code file gives one node, linked by its traces lines. Other files
// give none.
func FromFile(p string, text []byte) []Node {
	if strings.HasSuffix(p, "_test.go") {
		var out []Node
		var doc []string
		for _, l := range strings.Split(string(text), "\n") {
			if m := testFunc.FindStringSubmatch(l); m != nil {
				n := Node{ID: p + "#" + m[1], Kind: "test", Path: p, Up: true}
				for _, d := range doc {
					if s := servesLine.FindStringSubmatch(d); s != nil {
						n.Traces = append(n.Traces, ids(s[1])...)
					}
				}
				out = append(out, n)
			}
			if strings.HasPrefix(l, "//") {
				doc = append(doc, l)
			} else {
				doc = nil
			}
		}
		return out
	}
	if !IsCode(p) {
		return nil
	}
	n := Node{ID: p, Kind: "code", Path: p, Up: true}
	for _, m := range tracesLine.FindAllSubmatch(text, -1) {
		n.Traces = append(n.Traces, ids(string(m[1]))...)
	}
	return []Node{n}
}

// Refresh reads the items of items/changed, derives their trace and writes it as trace/current. It gives the
// result, whose findings the Checks monitor (CK1.3) adds to its write of findings/checks: that value has one
// writer, so this function does not write it.
func Refresh(port sio.HubPort) (Result, error) {
	v, err := port.Read("items/changed")
	if err != nil {
		return Result{}, err
	}
	var items []*msg.Item
	for _, m := range v.Messages {
		if it, ok := m.(*msg.Item); ok {
			items = append(items, it)
		}
	}
	r := Derive(FromItems(items))
	return r, Publish(port, r)
}

// Publish writes the trace of r as trace/current.
func Publish(port sio.HubPort, r Result) error {
	t := r.Trace
	return port.Write(Name, &t)
}
