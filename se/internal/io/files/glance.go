package files

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"

	sio "se/internal/io"
)

// glance is what one look at the disk saw: the real path of each path, and the folders that are the top of a repository. A tool call
// can name thousands of files, and its check asks for the place of each more than once.
type glance struct {
	mu    sync.Mutex
	paths map[string]string
	tops  map[string][2]bool
	links func(p string) bool   // whether p itself is a link
	whole func(p string) string // realPath
}

// Glance gives r for one short look, such as the check of one tool call: it asks the disk once for each path and each folder, and
// takes them as they were then.
func (r Real) Glance() sio.Files {
	r.seen = newGlance(isLink, realPath)
	return r
}

// newGlance gives an empty glance at the disk that links and whole ask.
func newGlance(links func(string) bool, whole func(string) string) *glance {
	return &glance{paths: map[string]string{}, tops: map[string][2]bool{}, links: links, whole: whole}
}

func isLink(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.Mode()&os.ModeSymlink != 0
}

// real is realPath.
func (g *glance) real(p string) string {
	g.mu.Lock()
	q, ok := g.paths[p]
	g.mu.Unlock()
	if ok {
		return q
	}
	q = g.look(p)
	g.mu.Lock()
	g.paths[p] = q
	g.mu.Unlock()
	return q
}

// look resolves the folder of p once for all paths in it, and then the last name alone. Windows has short names and names in another
// case, so there each path is resolved as a whole.
func (g *glance) look(p string) string {
	up := filepath.Dir(p)
	if runtime.GOOS == "windows" || up == p || !filepath.IsAbs(p) {
		return g.whole(p)
	}
	at := filepath.Join(g.real(up), filepath.Base(p))
	if g.links(at) {
		return g.whole(at)
	}
	return at // a plain file or folder, or none yet
}

// top is at, asked once for each folder.
func (g *glance) top(dir string, at func(string) (bool, bool)) (repo, se bool) {
	g.mu.Lock()
	t, ok := g.tops[dir]
	g.mu.Unlock()
	if !ok {
		t[0], t[1] = at(dir)
		g.mu.Lock()
		g.tops[dir] = t
		g.mu.Unlock()
	}
	return t[0], t[1]
}
