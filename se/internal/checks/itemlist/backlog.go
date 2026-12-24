package itemlist

import (
	"errors"
	"strings"

	"se/internal/checks/trace"
	"se/internal/checks/worktree"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/vc/idform"
)

// BacklogMoves gives what the commits of work since from do to the backlog, one text for each item: "F12 goes in, with D4 and
// fee.py" or "F12 comes out" (F53.a). What leaves with an item comes from the files of now.
func BacklogMoves(x sio.IO, from, work string) ([]string, error) {
	ps, err := x.VCS.Changed(from + ".." + work)
	if err != nil {
		return nil, err
	}
	var out []string
	var g *trace.Graph
	for _, p := range ps {
		if !strings.HasSuffix(p, ".md") {
			continue
		}
		old, err := x.VCS.Show(from, p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) { // none: a new file
			return nil, err
		}
		now, err := x.VCS.Show(work, p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) { // none: a file that is gone
			return nil, err
		}
		was, before := items.Backlog(old)
		is, after := items.Backlog(now)
		id := idform.ItemID(now)
		switch {
		case id == "" || before == after && was == is: // the same mark, or an item that is gone: no move of the backlog
		case !after:
			out = append(out, id+" comes out")
		case before:
			out = append(out, id+" has another reason")
		default:
			if g == nil {
				t := worktree.NewRun(x)
				if g = t.Graph(); t.Broken != nil {
					return nil, t.Broken
				}
			}
			says := id + " goes in"
			if with := g.Hangs[id]; len(with) > 0 {
				says += ", with " + strings.Join(with, ", ")
			}
			out = append(out, says)
		}
	}
	return out, nil
}
