package vcs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"se/internal/io/files/wholefile"
	"se/internal/io/vcs/gitwords"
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

// SetHooks: see vcport.VersionControl. Without a folder of hooks in the settings, Git runs those of the folder that all
// working trees share.
func (r *Real) SetHooks(script string, names ...string) (map[string]string, error) {
	h, err := r.where()
	if err != nil {
		return nil, err
	}
	c, err := r.config()
	if err != nil {
		return nil, err
	}
	others := map[string]string{}
	for _, n := range names {
		other := c.get("core.hookspath")
		if other == "" {
			if other, err = r.setHook(filepath.Join(h.common, "hooks", n), script); err != nil {
				return others, err
			}
		}
		if other != "" {
			others[n] = other
		}
	}
	return others, nil
}

// setHook makes script the hook at the path at. The file is replaced in one step: a Git of the same moment runs the old or the new one. A
// hook that stands as r left it is not opened again.
func (r *Real) setHook(at, script string) (other string, err error) {
	is, err := os.Lstat(at)
	if err == nil && !is.Mode().IsRegular() { // a link is the hand of somebody else, also one that leads nowhere
		return filepath.ToSlash(at), nil
	}
	r.hooks.Lock()
	defer r.hooks.Unlock()
	if k := r.hooks.set[at]; err == nil && k.script == script && k.info.ModTime().Equal(is.ModTime()) && k.info.Size() == is.Size() && k.info.Mode() == is.Mode() {
		return "", nil
	}
	keep := func() {
		if i, err := os.Lstat(at); err == nil {
			if r.hooks.set == nil {
				r.hooks.set = map[string]hook{}
			}
			r.hooks.set[at] = hook{script, i}
		}
	}
	was, err := wholefile.ReadWhole(at)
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

// hook is a hook as r left it.
type hook struct {
	script string
	info   os.FileInfo
}

// SetHooks: see vcport.VersionControl. The hooks stand in the settings of the double as hook.<name>.
func (f *Fake) SetHooks(script string, names ...string) (map[string]string, error) {
	defer f.lock()()
	if !f.repo {
		return nil, gitwords.ErrNoRepo
	}
	others := map[string]string{}
	for _, n := range names {
		switch was := f.config["hook."+n]; {
		case f.config["core.hooksPath"] != "":
			others[n] = f.config["core.hooksPath"]
		case was != "" && !ours(was):
			others[n] = ".git/hooks/" + n
		default:
			f.config["hook."+n] = script
		}
	}
	return others, nil
}

// SetConfig: see vcport.VersionControl.
func (r *Real) SetConfig(key, value string) error {
	if value == "" {
		return r.run("", "config", "--local", "--unset", key)
	}
	return r.run("", "config", "--local", key, value)
}
