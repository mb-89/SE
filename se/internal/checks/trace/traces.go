package trace

import (
	"errors"
	"strings"

	sio "se/internal/io"
	"se/internal/items"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// Items gives the nodes of the trace, each with what it rests on (C30). A decision
// has the gate that its front matter names.
func Items(x sio.IO) ([]state.Item, error) {
	t := NewRun(x)
	g := t.Graph()
	if t.Broken != nil {
		return nil, t.Broken
	}
	var out []state.Item
	for i, n := range g.Nodes {
		it := state.Item{ID: n.ID, Kind: n.Kind, Path: n.Path}
		for _, e := range g.above[i] {
			if e.Part == "" {
				it.Traces = append(it.Traces, g.Nodes[e.to].ID)
			}
			for _, c := range e.Part {
				it.Traces = append(it.Traces, g.Nodes[e.to].ID+"."+string(c))
			}
		}
		if n.Kind == "decision" {
			b, err := t.Read(n.Path)
			if err != nil {
				return nil, err
			}
			keys, _ := wstate.FrontMatter(b)
			if keys["id"] == n.ID { // the page is the decision itself
				it.Gate = keys["gate"]
			}
		}
		out = append(out, it)
	}
	return out, nil
}

// Clipped gives the IDs of what is in the backlog, and of what hangs on it alone, as trace/current names them; and cut, which
// gives a file without them (items.Without).
func Clipped(x sio.IO) (ids []string, cut func(p string, b []byte) (out []byte, keep bool), err error) {
	t := NewRun(x)
	g := t.Graph()
	if t.Broken != nil {
		return nil, nil, t.Broken
	}
	needs := t.Needs()
	return g.clipped, func(p string, b []byte) ([]byte, bool) { return items.Without(p, b, g.clipped, needs...) }, nil
}

// Backlog gives the items in the backlog that the Markdown files below the folders dirs hold: the front matter of each names
// its id, its title and the reason. A missing folder holds none.
func Backlog(f sio.Files, dirs []string) (out []state.Item, err error) {
	for _, p := range dirs {
		p = strings.TrimSuffix(p, "/")
		if b, err := f.Read(p); err == nil {
			if keys, _ := wstate.FrontMatter(b); strings.HasSuffix(p, ".md") && keys["id"] != "" && keys["state"] == "backlogged" {
				out = append(out, state.Item{ID: keys["id"], Path: p, Title: keys["title"], Reason: keys["reason"]})
			}
			continue
		}
		names, err := f.List(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, err
		}
		below := make([]string, len(names))
		for i, n := range names {
			below[i] = p + "/" + n
		}
		is, err := Backlog(f, below)
		if err != nil {
			return nil, err
		}
		out = append(out, is...)
	}
	return out, nil
}
