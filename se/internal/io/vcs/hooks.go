package vcs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Hooks: see sio.VersionControl.
func (r *Real) Hooks() (folder string, active bool, err error) {
	out, err := r.git("", "config", "--default", "", "--get", "core.hooksPath")
	if err != nil {
		return "", false, err
	}
	folder = strings.TrimSpace(out)
	out, err = r.git("", "rev-parse", "--git-path", "hooks/pre-push")
	if err != nil {
		return "", false, err
	}
	p := strings.TrimSpace(out)
	if !filepath.IsAbs(p) {
		p = filepath.Join(r.Dir, p)
	}
	st, err := os.Stat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return folder, false, nil
	}
	return folder, err == nil && (runtime.GOOS == "windows" || st.Mode()&0o111 != 0), err
}

// SetHooks: see sio.VersionControl. Git skips a hook that nobody may run, on Windows the mode in the index.
func (r *Real) SetHooks(folder string) error {
	names, err := os.ReadDir(filepath.Join(r.Dir, filepath.FromSlash(folder)))
	if err != nil {
		return err
	}
	for _, n := range names {
		if err := os.Chmod(filepath.Join(r.Dir, filepath.FromSlash(folder), n.Name()), 0o755); err != nil {
			return err
		}
		if err := r.run("", "add", "--chmod=+x", "--", folder+"/"+n.Name()); err != nil {
			return err
		}
	}
	return r.run("", "config", "--local", "core.hooksPath", folder)
}
