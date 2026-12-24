package vcs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// packages is the folder of the JavaScript packages: npm fills it, and the lock file that is committed says with what.
const packages = "node_modules"

// copies begins the name of the folder of a copy, in the temp folder of the system.
const copies = "se-release-"

// clear takes the copies away that Git still knows. What it cannot take away stays: it costs only disk.
func (r *Real) clear() {
	temp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return
	}
	out, _ := r.git("", "worktree", "list", "--porcelain")
	for _, l := range strings.Split(out, "\n") {
		dir, is := strings.CutPrefix(l, "worktree ")
		if above := filepath.Dir(filepath.FromSlash(dir)); is && filepath.Dir(above) == temp && strings.HasPrefix(filepath.Base(above), copies) { // no folder of the person
			_ = os.Remove(filepath.Join(above, filepath.Base(dir), packages))
			_, _ = r.git("", "worktree", "remove", "--force", dir)
			_ = os.RemoveAll(above)
		}
	}
	_, _ = r.git("", "worktree", "prune")
}

// Apart checks the commit id out in a folder of its own outside this one, with nothing beside it but a link to node_modules: a JavaScript
// project has no test tool without. end takes the folder away. Those that a killed SE left are taken away first: one release runs at a time here.
func (r *Real) Apart(id string) (dir string, end func() error, err error) {
	above, err := os.MkdirTemp("", copies)
	if err != nil {
		return "", nil, err
	}
	dir = filepath.Join(above, filepath.Base(r.Dir)) // a test can look at the name of its folder
	link := filepath.Join(dir, packages)
	end = func() error {
		_ = os.Remove(link) // only a link: git would go through one on Windows
		_, err := r.git("", "worktree", "remove", "--force", dir)
		return errors.Join(err, os.RemoveAll(above))
	}
	r.clear()
	_, err = r.git("", "worktree", "add", "-q", "--detach", dir, id)
	if err != nil {
		return "", nil, errors.Join(err, os.RemoveAll(above))
	}
	if st, no := os.Stat(filepath.Join(r.Dir, packages)); no == nil && st.IsDir() {
		_ = os.Symlink(filepath.Join(r.Dir, packages), link) // Windows can refuse: then the tests say that their tool is missing
	}
	return dir, end, nil
}
