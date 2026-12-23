package checks

import (
	sio "se/internal/io"
	"se/internal/state"
	wstate "se/internal/work/state"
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
			if keys, _ := wstate.FrontMatter(b); keys["id"] == n.ID {
				it.Gate = keys["gate"]
			}
		}
		out = append(out, it)
	}
	return out, nil
}
