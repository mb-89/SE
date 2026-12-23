package checks

import (
	"errors"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/state"
)

// Items reads the trace data (C30) of the Markdown files below the folders dirs: each file whose front matter names
// an id is an item, with its kind, its gate (a decision) and the ids it traces to. A missing folder holds none.
func Items(f sio.Files, dirs []string) ([]state.Item, error) {
	var out []state.Item
	for _, d := range dirs {
		got, err := itemsIn(f, strings.TrimSuffix(d, "/"))
		if err != nil {
			return nil, err
		}
		out = append(out, got...)
	}
	return out, nil
}

// Backlog gives those of the items that are in the backlog, each with its title and the reason.
func Backlog(f sio.Files, dirs []string) ([]state.Item, error) {
	all, err := Items(f, dirs)
	return slices.DeleteFunc(all, func(it state.Item) bool { return it.State != "backlogged" }), err
}

func itemsIn(f sio.Files, p string) ([]state.Item, error) {
	if b, err := f.Read(p); err == nil {
		keys, _ := state.FrontMatter(b)
		if !strings.HasSuffix(p, ".md") || keys["id"] == "" {
			return nil, nil
		}
		return []state.Item{{ID: keys["id"], Kind: keys["kind"], Gate: keys["gate"], Path: p,
			Title: keys["title"], State: keys["state"], Reason: keys["reason"], Traces: state.List(keys["traces"])}}, nil
	}
	names, err := f.List(p)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []state.Item
	for _, n := range names {
		got, err := itemsIn(f, p+"/"+n)
		if err != nil {
			return nil, err
		}
		out = append(out, got...)
	}
	return out, nil
}
