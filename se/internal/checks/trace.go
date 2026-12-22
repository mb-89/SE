package checks

import (
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
)

// node is one thing of the trace data (C30): an item (id, its file) or a code file or test (its path), and the ids
// it traces to.
type node struct {
	name, label, kind string
	traces            []string
}

// traceData reads the items and code files of the tree.
func traceData(x sio.IO) ([]node, error) {
	tree, err := Tree(x.VCS)
	if err != nil {
		return nil, err
	}
	var out []node
	for _, p := range tree {
		b, err := x.Files.Read(p)
		if err != nil {
			continue // a deleted file
		}
		switch {
		case path.Ext(p) == ".md":
			if it, ok := itemOf(b); ok {
				out = append(out, node{it.id, it.id + " (" + p + ")", it.kind, it.traces})
			}
		case isCode(p):
			n := node{name: p, label: p}
			for _, l := range comments(b, "serves", "traces") {
				n.traces = append(n.traces, ids(l)...)
			}
			out = append(out, n)
		}
	}
	return out, nil
}

// Trace is `se trace <id>` (C30): each chain from the requirement down to what traces to it, then what serves only
// it: each item, code file and test that traces to it and to no other requirement. A requirement nothing traces
// to is a gap.
func Trace(x sio.IO, args []string) cli.Answer {
	if len(args) != 1 {
		return cli.Refuse("name one requirement", "se trace <id>")
	}
	nodes, err := traceData(x)
	if err != nil {
		return cli.Fail("cannot read the trace data ("+err.Error()+")", "se trace "+args[0])
	}
	byName := map[string]node{}
	for _, n := range nodes {
		byName[n.name] = n
	}
	id := args[0]
	if _, ok := byName[id]; !ok {
		var items []string
		for _, n := range nodes {
			if n.kind != "" {
				items = append(items, n.name)
			}
		}
		slices.Sort(items)
		if near := cli.Closest(id, items); len(near) > 0 {
			return cli.Refuse("no item "+id, "se trace "+strings.Join(near, " or se trace "))
		}
		return cli.Refuse("no item "+id+": an item is a Markdown file whose front matter names its id",
			"start the file with ---, id: "+id+", kind: <kind>, traces: [<ids>], --- (one per line), then se trace "+id)
	}
	var lines []string
	var walk func(chain string, on []string)
	walk = func(chain string, on []string) { // on: the names of the chain, so a loop in the traces ends
		leaf := true
		for _, n := range nodes {
			if slices.Contains(n.traces, on[len(on)-1]) && !slices.Contains(on, n.name) {
				leaf = false
				walk(chain+" -> "+n.label, append(slices.Clone(on), n.name))
			}
		}
		if leaf && len(on) > 1 {
			lines = append(lines, chain)
		}
	}
	walk(id, []string{id})
	if len(lines) == 0 {
		return cli.Result(id + ": no design (a gap)")
	}
	var only []string
	for _, n := range nodes {
		if reqs := requirements(byName, n.name, map[string]bool{}); n.name != id && len(reqs) == 1 && reqs[id] {
			only = append(only, n.label)
		}
	}
	if len(only) == 0 {
		only = []string{"nothing"}
	}
	return cli.Result(strings.Join(append(lines, "serves only "+id+": "+strings.Join(only, ", ")), "\n"))
}

// requirements gives the requirements the node traces to, through every item between.
func requirements(byName map[string]node, name string, seen map[string]bool) map[string]bool {
	out := map[string]bool{}
	n, ok := byName[name]
	if !ok || seen[name] {
		return out
	}
	seen[name] = true
	if n.kind == "requirement" {
		out[name] = true
	}
	for _, t := range n.traces {
		maps.Copy(out, requirements(byName, t, seen))
	}
	return out
}
