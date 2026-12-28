package checks

import (
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/items"
	wstate "se/internal/work/state"
)

// This file asks the history whether an ID once was (F37.d). An ID that was deleted leaves behind what served it. One that never was is a slip of
// the pen, or a requirement of another branch: what names it only lacks its link.

// ever is what the history said, kept with the project.
type ever struct {
	mu    sync.Mutex
	yes   map[string]string // the ID -> the commit that defined it, or took it away
	seen  map[string]string // the ID -> the head from which that commit was seen last
	no    map[string]string // the ID -> the head at which nothing was found
	why   map[string]string // the ID -> why nobody knows it
	spent time.Duration
}

func newEver() *ever {
	return &ever{yes: map[string]string{}, seen: map[string]string{}, no: map[string]string{}, why: map[string]string{}}
}

// doubt notes why nobody knows whether the ID was deleted.
func (e *ever) doubt(id, why string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.why[id] = why
}

// askMost is how long one project asks its history at most between two starts of SE. A slow answer must not hold back the checks of the files.
const askMost = 10 * time.Second

// everWas says whether a page of the history defined the item id. When Git does not tell, it is no yes, and doubts says why.
func (t *checkRun) everWas(id string) bool {
	e := t.ever
	e.mu.Lock()
	defer e.mu.Unlock()
	head, err := t.x.VCS.Tip("HEAD")
	if err != nil { // no commit yet: nothing was deleted
		return false
	}
	delete(e.why, id)
	if at := e.yes[id]; at != "" {
		if e.seen[id] == head {
			return true
		}
		if back, err := t.x.VCS.Log(head + ".." + at); err == nil && len(back) == 0 { // the commit is still in the history of here
			e.seen[id] = head
			return true
		}
		delete(e.yes, id) // another branch
	}
	ref := head
	if at := e.no[id]; at == head {
		return false
	} else if at != "" {
		ref = at + ".." + head
	}
	if e.spent > askMost {
		e.why[id] = "Git answers slowly, so SE did not ask it whether it was deleted; git log -S " + id + " tells"
		return false
	}
	began := t.x.Clock.Now()
	defer func() { e.spent += t.x.Clock.Now().Sub(began) }()
	at, err := t.definedIn(ref, id)
	if err != nil && ref != head { // the commit is gone, as after a rebase
		at, err = t.definedIn(head, id)
	}
	switch {
	case at != "":
		e.yes[id], e.seen[id] = at, head
		return true
	case err != nil:
		e.why[id] = "Git does not tell whether it was deleted (" + err.Error() + ")"
		return false
	}
	if cut, err := t.x.VCS.Cut(); err != nil || cut != "" { // asked again each time: a fetch can bring the rest
		e.why[id] = "the history here is cut; git fetch --unshallow tells whether it was deleted"
		return false
	}
	e.no[id] = head
	return false
}

// definedIn looks for a page that defined id in the commits of ref, each at the commit and before it, and gives the commit; "" for none.
func (t *checkRun) definedIn(ref, id string) (string, error) {
	whole := id
	if m := facetOf.FindStringSubmatch(id); m != nil {
		whole = m[1]
	}
	cs, err := t.x.VCS.Naming(ref, whole)
	if err != nil {
		return "", err
	}
	for _, c := range cs { // unbatched: few commits bring an ID or take it away, and the first page that defines it ends the search
		for _, p := range c.Files {
			for _, at := range []string{c.ID, c.ID + "~1"} {
				if b, err := t.x.VCS.Show(at, p); err == nil && t.defines(p, b, id, whole) {
					return c.ID, nil
				}
			}
		}
	}
	return "", nil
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

// doubts gives a line for each ID that the graph names, that is not there, and of which nobody knows whether it was deleted. The graph can come from
// the owner of the findings, which keeps its doubts, so this run asks for itself.
func (t *checkRun) doubts(g *graph) []string {
	var ids []string
	for _, n := range g.nodes {
		if canGo(n.Kind) {
			for _, id := range n.names() {
				if _, _, there := g.find(id); !there && !slices.Contains(n.Gone, id) && !slices.Contains(ids, id) {
					ids = append(ids, id)
				}
			}
		}
	}
	t.gone(ids)
	t.ever.mu.Lock()
	defer t.ever.mu.Unlock()
	var out []string
	for _, id := range slices.Sorted(maps.Keys(t.ever.why)) {
		out = append(out, id+": "+t.ever.why[id])
	}
	return out
}
