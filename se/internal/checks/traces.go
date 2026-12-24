package checks

import (
	"errors"
	"path"

	sio "se/internal/io"
	"se/internal/items"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// Items gives the nodes of the trace, each with what it rests on (C30). A decision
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
	t := newRun(x)
	g := t.graph()
	if t.broken != nil {
		return nil, nil, t.broken
	}
	needs := t.needs()
	return g.clipped, func(p string, b []byte) ([]byte, bool) { return items.Without(p, b, g.clipped, needs...) }, nil
}

// Backlog gives all that is in the backlog of the project, by path: each item, each facet and each line of a list, with its title and its
// reason. It reads every Markdown file of the tree, for a project keeps its requirements where it likes.
func Backlog(x sio.IO) ([]state.Item, error) {
	files, err := Tree(x.VCS)
	if err != nil {
		return nil, err
	}
	var out []state.Item
	for _, p := range files {
		if path.Ext(p) != ".md" {
			continue
		}
		b, err := x.Files.Read(p)
		if errors.Is(err, sio.ErrNotFound) {
			continue // a file that is gone, but not committed yet
		}
		if err != nil {
			return nil, err
		}
		for _, w := range items.Waits(p, b) {
			out = append(out, state.Item{ID: w.ID, Path: p, Title: w.Title, Reason: w.Reason})
		}
	}
	return out, nil
}

// Defined gives what the text of the page p defines, as the review of a late change compares it (F37.e).
func Defined(p, text string) []state.Definition {
	var out []state.Definition
	for _, d := range items.Definitions(p, []byte(text)) {
		out = append(out, state.Definition{ID: d.ID, Kind: d.Kind, Text: d.Text, Own: d.Own})
	}
	return out
}
