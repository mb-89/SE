// Package git is the git I/O module (C37). Real drives the git program; it is the only code in SE that runs git.
// Fake keeps commits, refs, trailers and bare remotes in memory, over a files fake as its working tree.
package git

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	sio "se/internal/io"
)

// ErrNoRepo: the folder is not a git repository (C13 decides what that means).
var ErrNoRepo = errors.New("no git repository here")

// WorktreeDir is where both modules put worktrees, relative to the repository.
const WorktreeDir = ".git/se-worktrees"

// Real runs git in Dir. Env is added to the process environment (a test sets the author there).
type Real struct {
	Dir string
	Env []string
}

func (r Real) git(stdin string, args ...string) (string, error) {
	c := exec.Command("git", append([]string{"-C", r.Dir}, args...)...)
	if len(r.Env) > 0 {
		c.Env = append(c.Environ(), r.Env...)
	}
	c.Stdin = strings.NewReader(stdin)
	var o, e bytes.Buffer
	c.Stdout, c.Stderr = &o, &e
	if err := c.Run(); err != nil {
		msg := strings.TrimSpace(e.String())
		if strings.Contains(msg, "not a git repository") {
			return "", ErrNoRepo
		}
		if msg == "" {
			msg = strings.TrimSpace(o.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		return o.String(), errors.New(msg)
	}
	return o.String(), nil
}

// Message joins a message and its trailers the way both modules write them.
func Message(message string, trailers map[string]string) string {
	msg := strings.TrimSpace(message)
	if len(trailers) == 0 {
		return msg
	}
	keys := make([]string, 0, len(trailers))
	for k := range trailers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(msg + "\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "\n%s: %s", k, trailers[k])
	}
	return b.String()
}

func (r Real) Commit(message string, trailers map[string]string) (string, error) {
	if _, err := r.git("", "add", "-A"); err != nil {
		return "", err
	}
	if _, err := r.git(Message(message, trailers), "commit", "-q", "-F", "-"); err != nil {
		return "", err
	}
	id, err := r.git("", "rev-parse", "HEAD")
	return strings.TrimSpace(id), err
}

func (r Real) Log(ref string) ([]sio.Commit, error) {
	if ref == "" {
		ref = "HEAD"
	}
	out, err := r.git("", "log", "--format=%x1e%H%x1f%B%x1f%(trailers:only,unfold)%x1f", "--name-only", ref, "--")
	if err != nil {
		return nil, err
	}
	var cs []sio.Commit
	for _, part := range strings.Split(out, "\x1e") {
		f := strings.Split(part, "\x1f")
		if len(f) < 4 {
			continue
		}
		c := sio.Commit{ID: f[0], Message: strings.TrimSpace(f[1]), Trailers: trailers(f[2])}
		for _, l := range strings.Split(f[3], "\n") {
			if l = strings.TrimSpace(l); l != "" {
				c.Files = append(c.Files, l)
			}
		}
		sort.Strings(c.Files)
		cs = append(cs, c)
	}
	return cs, nil
}

// trailers reads "Key: value" lines.
func trailers(s string) map[string]string {
	m := map[string]string{}
	for _, l := range strings.Split(s, "\n") {
		if k, v, ok := strings.Cut(l, ": "); ok && k != "" && !strings.ContainsAny(k, " \t") {
			m[k] = strings.TrimSpace(v)
		}
	}
	return m
}

func (r Real) Changed(base string) ([]string, error) {
	d, err := r.git("", "diff", "--name-only", base, "--")
	if err != nil {
		return nil, err
	}
	u, err := r.git("", "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, l := range strings.Split(d+"\n"+u, "\n") {
		if l = strings.TrimSpace(l); l != "" && !seen[l] {
			seen[l] = true
			out = append(out, l)
		}
	}
	sort.Strings(out)
	return out, nil
}

func (r Real) Branch() (string, error) {
	b, err := r.git("", "symbolic-ref", "--short", "HEAD")
	return strings.TrimSpace(b), err
}

// WorktreeAdd makes a worktree on a new branch of that name, and answers its path relative to the repository.
func (r Real) WorktreeAdd(name string) (string, error) {
	rel := path.Join(WorktreeDir, name)
	if _, err := r.git("", "worktree", "add", "-q", "-b", name, filepath.Join(r.Dir, filepath.FromSlash(rel))); err != nil {
		return "", err
	}
	return rel, nil
}

// Push answers the remote's reason, unchanged, when the push is refused (C26).
func (r Real) Push(remote, ref string) error {
	_, err := r.git("", "push", "-q", remote, ref)
	return err
}
