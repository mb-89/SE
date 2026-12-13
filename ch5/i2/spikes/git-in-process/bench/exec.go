package main

import (
	"errors"
	"strings"
)

// Exec starts one git process per call, as se/internal/io/git Real does today.
type Exec struct{ Dir string }

func (x *Exec) Name() string { return "process per call" }
func (x *Exec) Close() error { return nil }

func (x *Exec) Branch() (string, error) {
	o, err := git(x.Dir, nil, "symbolic-ref", "--short", "HEAD")
	return strings.TrimSpace(o), err
}

func (x *Exec) Head(ref string) (string, error) {
	o, err := git(x.Dir, nil, "rev-parse", "--verify", ref+"^{commit}")
	return strings.TrimSpace(o), err
}

func (x *Exec) Log(ref string) ([]string, error) {
	o, err := git(x.Dir, nil, "log", "--format=%H", ref)
	return lines(o), err
}

func (x *Exec) Show(ref, path string) ([]byte, error) {
	o, err := git(x.Dir, nil, "show", ref+":"+path)
	return []byte(o), err
}

func (x *Exec) Files(ref string) ([]string, error) {
	o, err := git(x.Dir, nil, "ls-tree", "-r", "--name-only", "--full-tree", ref)
	return lines(o), err
}

// Changed gives the paths where the working tree differs from HEAD, untracked files included.
func (x *Exec) Changed() ([]string, error) {
	o, err := git(x.Dir, nil, "status", "--porcelain=v1", "--untracked-files=all", "--no-renames")
	var out []string
	for _, l := range lines(o) {
		out = append(out, l[3:])
	}
	return sorted(out), err
}

func (x *Exec) Branches() ([]string, error) {
	o, err := git(x.Dir, nil, "for-each-ref", "--format=%(refname:short)", "refs/heads")
	return sorted(lines(o)), err
}

// Commit adds the paths and commits them alone, in two processes (today's Real uses three: status, add, commit).
func (x *Exec) Commit(msg string, paths []string) (string, error) {
	if _, err := git(x.Dir, nil, append([]string{"add", "--"}, paths...)...); err != nil {
		return "", err
	}
	if _, err := git(x.Dir, nil, append([]string{"commit", "-q", "-m", msg, "--only", "--"}, paths...)...); err != nil {
		return "", err
	}
	return x.Head("HEAD")
}

func (x *Exec) Checkout(branch string) error {
	_, err := git(x.Dir, nil, "checkout", "-q", branch)
	return err
}

func (x *Exec) FastForward(target string) error {
	_, err := git(x.Dir, nil, "merge", "-q", "--ff-only", target)
	return err
}

func (x *Exec) Merge(other string) error {
	_, err := git(x.Dir, nil, "merge", "-q", "--no-ff", "--no-edit", other)
	return err
}

func (x *Exec) Fetch(remote string) error {
	_, err := git(x.Dir, nil, "fetch", "-q", remote)
	return err
}

// ErrMoved: the remote branch is not where the lease expects it.
var ErrMoved = errors.New("moved")

func (x *Exec) PushWithLease(remote, branch, expected string) error {
	_, err := git(x.Dir, nil, "push", "-q", "--force-with-lease="+branch+":"+expected, remote, branch)
	if err != nil && strings.Contains(err.Error(), "stale info") {
		return ErrMoved
	}
	return err
}
