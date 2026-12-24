package vcs

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// packages is the folder of the JavaScript packages: npm fills it, and the lock file that is committed says with what.
const packages = "node_modules"

// copies begins the name of the folder of a copy, in the temp folder of the system.
const copies = "se-release-"

// ours begins the name of the folder of a copy of this repository: another one can release at the same time.
func (r *Real) ours() string {
	sum := sha256.Sum256([]byte(r.Dir))
	return copies + hex.EncodeToString(sum[:4]) + "-"
}

// clear takes the copies of this repository away, also one that a release left before Git knew it. What it cannot take away stays: it costs only
// disk.
func (r *Real) clear() {
	temp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return
	}
	out, _ := r.git("", "worktree", "list", "--porcelain")
	for _, l := range strings.Split(out, "\n") {
		dir, is := strings.CutPrefix(l, "worktree ")
		if above := filepath.Dir(filepath.FromSlash(dir)); is && filepath.Dir(above) == temp && strings.HasPrefix(filepath.Base(above), r.ours()) { // no folder of the person
			_ = os.Remove(filepath.Join(above, filepath.Base(dir), packages))
			_, _ = r.git("", "worktree", "remove", "--force", dir)
			_ = os.RemoveAll(above)
		}
	}
	names, _ := filepath.Glob(filepath.Join(temp, r.ours()+"*"))
	for _, above := range names {
		_ = os.Remove(filepath.Join(above, filepath.Base(r.Dir), packages)) // only the link
		_ = os.RemoveAll(above)
	}
	_, _ = r.git("", "worktree", "prune")
}

// Apart checks the commit id out in a folder of its own outside this one, with nothing beside it but a link to node_modules: a JavaScript
// project has no test tool without. end takes the folder away. Those that a killed SE left are taken away first: one release runs at a time here.
func (r *Real) Apart(id string) (dir string, end func() error, err error) {
	r.clear()
	above, err := os.MkdirTemp("", r.ours())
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
	_, err = r.git("", "worktree", "add", "-q", "--detach", dir, id)
	if err != nil {
		return "", nil, errors.Join(err, os.RemoveAll(above))
	}
	if st, no := os.Stat(filepath.Join(r.Dir, packages)); no == nil && st.IsDir() {
		_ = os.Symlink(filepath.Join(r.Dir, packages), link) // Windows can refuse: then the tests say that their tool is missing
	}
	return dir, end, nil
}
