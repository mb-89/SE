package index

import (
	"errors"
	"path"
	"slices"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
)

// bareFiles are the files that are no Markdown, as a picture. The index holds no entry of them, and a link can name one. Git is asked for them
// only where a link reaches no item, and again only after one of them moved.
type bareFiles struct {
	ask func() ([]string, error) // nil: there are none

	mu    sync.Mutex
	files func(name string) []string // nil: nobody asked since the last move
	asked map[string]bool            // the file names that the links asked for
}

// named is items.Targets.Bare. Where Git gives no list, nobody knows that the file is missing: the link then reaches the name it says.
func (b *bareFiles) named(name string) []string {
	if b.ask == nil || path.Ext(name) == "" { // a link to an item that is not there asks nothing
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.asked == nil {
		b.asked = map[string]bool{}
	}
	b.asked[path.Base(name)] = true
	if b.files == nil {
		ps, err := b.ask()
		if err != nil {
			return []string{name}
		}
		b.files = items.Bare(ps)
	}
	return b.files(name)
}

// moved notes a change of the files at ps, or of files that nobody can name (lost), and says whether a link asked for one of them.
func (b *bareFiles) moved(ps []string, lost bool) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(ps) > 0 || lost {
		b.files = nil
	}
	return lost && len(b.asked) > 0 || slices.ContainsFunc(ps, func(p string) bool { return b.asked[path.Base(p)] })
}

// bareFiles gives the paths of the files that are no Markdown: those at the head commit and those that differ from it, as they are now.
func (c *client) bareFiles() ([]string, error) {
	head, err := c.head()
	var ps, now []string
	if err == nil {
		ps, err = c.list("files", head)
	}
	if err != nil && !refusedWith(err, errid.VcRefUnknown) {
		return nil, err
	}
	moved, err := c.list("changed", "HEAD")
	if err != nil {
		return nil, err
	}
	gone := map[string]bool{}
	for _, p := range moved {
		if markdown(p) {
			continue
		}
		if _, _, err := c.o.Tree.Look(p, 0); errors.Is(err, sio.ErrNotFound) {
			gone[p] = true
		} else {
			now = append(now, p)
		}
	}
	for _, p := range ps {
		if !gone[p] && !markdown(p) {
			now = append(now, p)
		}
	}
	slices.Sort(now)
	return slices.Compact(now), nil
}
