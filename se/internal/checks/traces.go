package checks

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

// Backlog gives the items in the backlog that the Markdown files below the folders dirs hold: the front matter of each names
// its id, its title and the reason. A missing folder holds none.
func Backlog(f sio.Files, dirs []string) ([]state.Item, error) {
	var out []state.Item
	for _, d := range dirs {
		got, err := backlogIn(f, strings.TrimSuffix(d, "/"))
		if err != nil {
			return nil, err
		}
		out = append(out, got...)
	}
	return out, nil
}

func backlogIn(f sio.Files, p string) ([]state.Item, error) {
	if b, err := f.Read(p); err == nil {
		keys, _ := wstate.FrontMatter(b)
		if !strings.HasSuffix(p, ".md") || keys["id"] == "" || keys["state"] != "backlogged" {
			return nil, nil
		}
		return []state.Item{{ID: keys["id"], Path: p, Title: keys["title"], Reason: keys["reason"]}}, nil
	}
	names, err := f.List(p)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	dirs := make([]string, len(names))
	for i, n := range names {
		dirs[i] = p + "/" + n
	}
	return Backlog(f, dirs)
}

// Defined gives what the text of the page p defines, as the review of a late change compares it (F37.e).
func Defined(p, text string) []state.Definition {
	var out []state.Definition
	for _, d := range items.Definitions(p, []byte(text)) {
		out = append(out, state.Definition{ID: d.ID, Kind: d.Kind, Text: d.Text, Own: d.Own})
	}
	return out
}
