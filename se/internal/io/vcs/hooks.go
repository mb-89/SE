package vcs

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"se/internal/io/files"
)

// AgentVar is the variable that Claude Code sets in the shell of the agent. A hook of SE judges only where it is set.
const AgentVar = "CLAUDECODE"

// mark begins the second line of each hook that SE writes.
const mark = "# This hook is SE's"

// ours says whether the text of a hook is one of SE.
func ours(hook string) bool {
	_, rest, _ := strings.Cut(hook, "\n")
	return strings.HasPrefix(rest, mark)
}

// SetHook: see sio.VersionControl. Without a folder of hooks in the settings, Git runs those of the folder that all
// working trees share. The file is replaced in one step: a Git of the same moment runs the old or the new one. A hook that stands
// as r left it is not opened again.
func (r *Real) SetHook(name, script string) (string, error) {
	h, err := r.where()
	if err != nil {
		return "", err
	}
	c, err := r.config()
	if err != nil {
		return "", err
	}
	if dir := c.get("core.hookspath"); dir != "" {
		if dir != olderDir || !r.older() || r.run("", "config", "--local", "--unset", "core.hooksPath") != nil {
			return dir, nil
		}
		if err := r.SetConfig("se.pre-push", "true"); err != nil {
			return "", err
		}
	}
	at := filepath.Join(h.common, "hooks", name)
	is, err := os.Lstat(at)
	if err == nil && !is.Mode().IsRegular() { // a link is the hand of somebody else, also one that leads nowhere
		return filepath.ToSlash(at), nil
	}
	r.hooks.Lock()
	defer r.hooks.Unlock()
	if k := r.hooks.set[name]; err == nil && k.script == script && k.info.ModTime().Equal(is.ModTime()) && k.info.Size() == is.Size() && k.info.Mode() == is.Mode() {
		return "", nil
	}
	keep := func() {
		if i, err := os.Lstat(at); err == nil {
			if r.hooks.set == nil {
				r.hooks.set = map[string]hook{}
			}
			r.hooks.set[name] = hook{script, i}
		}
	}
	was, err := files.ReadWhole(at)
	switch {
	case err == nil && string(was) == script && is.Mode()&0o100 != 0:
		keep()
		return "", nil
	case err == nil && !ours(string(was)):
		return filepath.ToSlash(at), nil
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(filepath.Dir(at), "se-*.tmp")
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(script)
	err = errors.Join(err, f.Close())
	if err == nil {
		err = os.Chmod(f.Name(), 0o755)
	}
	if err == nil {
		err = os.Rename(f.Name(), at)
	}
	if err != nil {
		_ = os.Remove(f.Name())
	} else {
		keep()
	}
	return "", err
}

// olderDir is the folder of hooks that se pre-push --on of an older SE set, for its one hook.
const olderDir = ".githooks"

// older says whether that folder holds no hook but the one of the older SE, or is gone.
func (r *Real) older() bool {
	es, err := os.ReadDir(filepath.Join(r.Dir, olderDir))
	return errors.Is(err, os.ErrNotExist) || err == nil && !slices.ContainsFunc(es, func(e os.DirEntry) bool {
		b, err := files.ReadWhole(filepath.Join(r.Dir, olderDir, e.Name()))
		return err != nil || !strings.Contains(string(b), `se pre-push "$1" --refs -`)
	})
}

// hook is a hook as r left it.
type hook struct {
	script string
	info   os.FileInfo
}

// SetHook: see sio.VersionControl. The hooks stand in the settings of the double as hook.<name>.
func (f *Fake) SetHook(name, script string) (string, error) {
	defer f.lock()()
	if !f.repo {
		return "", ErrNoRepo
	}
	if dir := f.config["core.hooksPath"]; dir != "" { // the folder of the older SE: TestRealTheHooksComeBack, for the double has no files of Git
		return dir, nil
	}
	if was := f.config["hook."+name]; was != "" && !ours(was) {
		return ".git/hooks/" + name, nil
	}
	f.config["hook."+name] = script
	return "", nil
}

// SetConfig: see sio.VersionControl.
func (r *Real) SetConfig(key, value string) error { return r.run("", "config", "--local", key, value) }
