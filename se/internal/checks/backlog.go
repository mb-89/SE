package checks

import (
	"errors"
	"maps"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/items"
)

// BacklogMoves gives what the commits of work since from do to the backlog, one text for each item: "F12 goes in, with D4" or "F12 comes out"
// (F53.a). What leaves with an item comes from the files of now.
func BacklogMoves(x sio.IO, from, work string) ([]string, error) {
	ps, err := x.VCS.Changed(from + ".." + work)
	if err != nil {
		return nil, err
	}
	was, is, there := map[string]string{}, map[string]string{}, map[string]bool{}
	needs := newRun(x).needs()
	for _, p := range ps {
		if !strings.HasSuffix(p, ".md") {
			continue
		}
		for rev, marks := range map[string]map[string]string{from: was, work: is} {
			b, err := x.VCS.Show(rev, p)
			if errors.Is(err, sio.ErrNotFound) {
				continue // a new file, or one that is gone
			} else if err != nil {
				return nil, err
			}
			maps.Copy(marks, items.Marks(b))
			if rev == work {
				for _, d := range items.Definitions(p, b, needs...) {
					there[d.ID] = true
				}
			}
		}
	}
	var out []string
	var g *graph
	for _, id := range slices.Sorted(maps.Keys(was)) {
		if why, in := is[id]; in && why != was[id] {
			out = append(out, id+" has another reason")
		} else if !in && there[id] { // else the item itself is gone, which is no move of the backlog
			out = append(out, id+" comes out")
		}
	}
	for _, id := range slices.Sorted(maps.Keys(is)) {
		if _, before := was[id]; before {
			continue
		}
		if g == nil {
			t := newRun(x)
			if g = t.graph(); t.broken != nil {
				return nil, t.broken
			}
		}
		says := id + " goes in"
		if with := g.hangs[id]; len(with) > 0 {
			says += ", with " + strings.Join(with, ", ")
		}
		out = append(out, says)
	}
	return out, nil
}

// BacklogLine says in one line what the commits of work since from do to the backlog, for the answer of a push; "" for nothing. The person
// hears of it before the hand-in, also when the issue is about something else.
func BacklogLine(x sio.IO, from, work string) string {
	moves, err := BacklogMoves(x, from, work)
	switch {
	case err != nil:
		return "not known what this work does to the backlog (" + err.Error() + ")"
	case len(moves) == 0:
		return ""
	}
	return "the backlog changes: " + strings.Join(moves, "; ") + "; say so in the hand-in, and ask the person there"
}
