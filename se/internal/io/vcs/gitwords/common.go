package gitwords

import (
	"path/filepath"
	"strings"
)

// Common gives the Git folder that all work trees of the repository at top share, with its settings, and whether the work
// tree at top is a linked one. read reads the file at a path. It starts no git, and reads nothing outside top: the .git of
// a linked work tree is a file that names <the shared folder>/worktrees/<its name>, as gitrepository-layout(5) has it.
func Common(top string, read func(string) ([]byte, error)) (dir string, linked bool) {
	dir = filepath.Join(top, ".git")
	b, err := read(dir)
	to, isFile := strings.CutPrefix(string(b), "gitdir: ")
	if err != nil || !isFile {
		return dir, false
	}
	if dir = filepath.Clean(filepath.FromSlash(strings.TrimSpace(to))); !filepath.IsAbs(dir) {
		dir = filepath.Join(top, dir)
	}
	if trees := filepath.Dir(dir); filepath.Base(trees) == "worktrees" {
		return filepath.Dir(trees), true
	}
	return dir, false // a submodule
}
