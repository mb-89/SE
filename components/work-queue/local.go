// se:template se/go-package 1.0.0

package workqueue

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"kern/v4/git"
)

// The local queue's folders of a worktree (work_tickets.py DIRECTORIES).
const workDir = ".se/work"

var disposition = regexp.MustCompile(`(?im)^\s*Disposition:\s*(\S.*?)\s*$`)

// Worktrees answers this machine's worktrees of the checkout at dir, read through kern's git door,
// the checkout's own first; a test replaces it.
var Worktrees = func(dir string) ([]string, error) {
	out, err := git.Run(context.Background(), dir, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, line := range strings.Split(out, "\n") {
		if p, ok := strings.CutPrefix(line, "worktree "); ok {
			paths = append(paths, strings.TrimSpace(p))
		}
	}
	return paths, nil
}

// ReadLocal reads the local work of each worktree of the checkout at dir: the held and todo
// tickets and the notes of its .se/work. The worktree that holds dir comes first. It reads files
// and writes none.
func ReadLocal(dir string) ([]Worktree, error) {
	paths, err := Worktrees(dir)
	if err != nil {
		return nil, err
	}
	own, _ := filepath.Abs(dir)
	sort.SliceStable(paths, func(a, b int) bool { return within(own, paths[a]) && !within(own, paths[b]) })
	out := make([]Worktree, 0, len(paths))
	for _, p := range paths {
		w := Worktree{Path: filepath.ToSlash(p), Tickets: []Ticket{}, Notes: []Note{}}
		for _, st := range []string{"held", "todo"} {
			for _, f := range files(filepath.Join(p, workDir, st)) {
				w.Tickets = append(w.Tickets, Ticket{Name: filepath.Base(f.path), Title: f.title, State: st, Created: f.mod})
			}
		}
		for _, f := range files(filepath.Join(p, workDir, "notes")) {
			w.Notes = append(w.Notes, Note{Name: filepath.Base(f.path), Title: f.title, Resolved: f.resolved, Created: f.mod})
		}
		out = append(out, w)
	}
	return out, nil
}

func within(dir, root string) bool {
	rel, err := filepath.Rel(root, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

type file struct {
	path, title string
	resolved    bool
	mod         time.Time
}

// files are the Markdown files of a folder, each with its first heading as its title and
// whether a Disposition line resolves it (work_tickets.py note_is_resolved).
func files(dir string) []file {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []file
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := string(data)
		title := strings.TrimSuffix(e.Name(), ".md")
		for _, line := range strings.Split(text, "\n") {
			if h, ok := strings.CutPrefix(line, "# "); ok {
				title = strings.TrimSpace(h)
				break
			}
		}
		info, _ := e.Info()
		f := file{path: path, title: title, resolved: disposition.MatchString(text)}
		if info != nil {
			f.mod = info.ModTime().UTC()
		}
		out = append(out, f)
	}
	return out
}
