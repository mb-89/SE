package checks

import (
	"errors"
	"strings"

	sio "se/internal/io"
	"se/internal/state"
)

// Items gives the nodes of the trace, each with what it rests on (C30), for the change requests (state.Change). A decision
// has the gate that its front matter names.
func Items(x sio.IO) ([]state.Item, error) {
	t := newRun(x)
	g := t.graph()
	if t.broken != nil {
		return nil, t.broken
	}
	var out []state.Item
	for i, n := range g.nodes {
		it := state.Item{ID: n.ID, Kind: n.Kind, Path: n.Path}
		for _, e := range g.above[i] {
			if e.part == "" {
				it.Traces = append(it.Traces, g.nodes[e.to].ID)
			}
			for _, c := range e.part {
				it.Traces = append(it.Traces, g.nodes[e.to].ID+"."+string(c))
			}
		}
		if n.Kind == "decision" {
			b, err := t.read(n.Path)
			if err != nil {
				return nil, err
			}
			keys, _ := state.FrontMatter(b)
			if keys["id"] == n.ID { // the page is the decision itself
				it.Gate = keys["gate"]
			}
		}
		out = append(out, it)
	}
	return out, nil
}

// Backlog gives the items in the backlog, wherever their page stands in the project: the front matter of each names its id, its title and
// the reason. The trace leaves them out, so they are read from the pages.
func Backlog(x sio.IO) ([]state.Item, error) {
	t := newRun(x)
	var out []state.Item
	for _, p := range t.tree() {
		if !strings.HasSuffix(p, ".md") {
			continue
		}
		b, err := t.read(p)
		if errors.Is(err, sio.ErrNotFound) { // deleted, and not committed yet
			continue
		}
		if err != nil {
			return nil, err
		}
		if keys, _ := state.FrontMatter(b); keys["id"] != "" && keys["state"] == "backlogged" {
			out = append(out, state.Item{ID: keys["id"], Path: p, Title: keys["title"], Reason: keys["reason"]})
		}
	}
	return out, t.broken
}
