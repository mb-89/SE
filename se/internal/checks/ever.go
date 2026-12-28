package checks

import (
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	"se/internal/items"
	wstate "se/internal/work/state"
)

// This file asks the history whether an ID once was (F37.d). An ID that was deleted leaves behind what served it. One that never was is a slip of
// the pen, or a requirement of another branch: what names it only lacks its link.

// ever is what the history said, kept with the project: a yes stays, and a no holds up to the commit at which it was asked.
type ever struct {
	mu  sync.Mutex
	yes map[string]bool
	no  map[string]string // the ID -> the commit
	cut map[string]string // the ID -> why nobody knows it
}

func newEver() *ever {
	return &ever{yes: map[string]bool{}, no: map[string]string{}, cut: map[string]string{}}
}

// everWas says whether a page of the history defined the item id. When Git does not tell, it is no yes, and doubts says why.
func (t *checkRun) everWas(id string) bool {
	e := t.ever
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.yes[id] {
		return true
	}
	head, err := t.x.VCS.Tip("HEAD")
	if err != nil { // no commit yet: nothing was deleted
		return false
	}
	ref := head
	if at := e.no[id]; at == head {
		return false
	} else if at != "" {
		ref = at + ".." + head
	}
	delete(e.cut, id)
	was, err := t.definedIn(ref, id)
	if err != nil && ref != head { // the commit is gone, as after a rebase
		was, err = t.definedIn(head, id)
	}
	switch {
	case was:
		e.yes[id] = true
		return true
	case err != nil:
		e.cut[id] = "Git does not tell whether it was deleted (" + err.Error() + ")"
		return false
	}
	if cut, err := t.x.VCS.Cut(); err != nil || cut != "" { // asked again each time: a fetch can bring the rest
		e.cut[id] = "the history here is cut; git fetch --unshallow tells whether it was deleted"
		return false
	}
	e.no[id] = head
	return false
}

// definedIn looks for a page that defined id in the commits of ref, each at the commit and before it.
func (t *checkRun) definedIn(ref, id string) (bool, error) {
	whole := id
	if m := facetOf.FindStringSubmatch(id); m != nil {
		whole = m[1]
	}
	cs, err := t.x.VCS.Naming(ref, whole)
	if err != nil {
		return false, err
	}
	for _, c := range cs { // unbatched: few commits bring an ID or take it away, and the first page that defines it ends the search
		for _, p := range c.Files {
			for _, at := range []string{c.ID, c.ID + "~1"} {
				if b, err := t.x.VCS.Show(at, p); err == nil && t.defines(p, b, id, whole) {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

// defines says whether the page p with the text b defines the item id, or the item whole with the part that id names.
func (t *checkRun) defines(p string, b []byte, id, whole string) bool {
	holds := func(text string) bool {
		return id == whole || strings.Contains(text, strings.TrimPrefix(strings.TrimPrefix(id, whole), ".")+". ")
	}
	for _, d := range items.Definitions(p, b, t.needs()...) {
		if d.ID == id || d.ID == whole && holds(d.Text) {
			return true
		}
	}
	return wstate.Defines(t.outputs(), whole, func(from string) string {
		if from == p || strings.HasSuffix(from, "/") && strings.HasPrefix(p, from) || path.Dir(p) == from {
			return string(b)
		}
		return ""
	}) && holds(string(b))
}

// doubts gives a line for each ID that is not there and of which nobody knows whether it was deleted.
func (t *checkRun) doubts() []string {
	t.ever.mu.Lock()
	defer t.ever.mu.Unlock()
	var out []string
	for _, id := range slices.Sorted(maps.Keys(t.ever.cut)) {
		out = append(out, id+": "+t.ever.cut[id])
	}
	return out
}
