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
	dir = From(top, to)
	if trees := filepath.Dir(dir); filepath.Base(trees) == "worktrees" {
		return filepath.Dir(trees), true
	}
	return dir, false // a submodule
}

// From gives the path that a file of Git names in the folder dir.
func From(dir, p string) string {
	p = filepath.FromSlash(strings.TrimSpace(p))
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(dir, p)
}
