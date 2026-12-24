package vcs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"se/internal/io/files"
)

// AgentVar is the variable that Claude Code sets in the shell of the agent. A hook of SE judges only where it is set.
const AgentVar = "CLAUDECODE"

// ours says whether the hook was is one of SE: its second line is that of script.
func ours(was, script string) bool {
	line := func(s string) string {
		_, rest, _ := strings.Cut(s, "\n")
		l, _, _ := strings.Cut(rest, "\n")
		return strings.TrimSpace(l)
	}
	return line(was) == line(script)
}

// SetHook: see sio.VersionControl. Without a folder of hooks in the settings, Git runs those of the folder that all
// working trees share. The file is replaced in one step: a Git of the same moment runs the old or the new one.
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
		return dir, nil
	}
	at := filepath.Join(h.common, "hooks", name)
	was, err := files.ReadWhole(at)
	switch {
	case err == nil && string(was) == script:
		return "", nil
	case err == nil && !ours(string(was), script):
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
	}
	return "", err
}

// SetHook: see sio.VersionControl. The hooks stand in the settings of the double as hook.<name>.
func (f *Fake) SetHook(name, script string) (string, error) {
	defer f.lock()()
	if !f.repo {
		return "", ErrNoRepo
	}
	if dir := f.config["core.hooksPath"]; dir != "" {
		return dir, nil
	}
	if was := f.config["hook."+name]; was != "" && !ours(was, script) {
		return ".git/hooks/" + name, nil
	}
	f.config["hook."+name] = script
	return "", nil
}

// SetConfig: see sio.VersionControl.
func (r *Real) SetConfig(key, value string) error { return r.run("", "config", "--local", key, value) }
