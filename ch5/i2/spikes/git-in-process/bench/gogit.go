package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	gg "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// GoGit runs every call it can in SE's own process with go-git.
type GoGit struct {
	Dir string
	r   *gg.Repository
}

// OpenGoGit opens the repository.
func OpenGoGit(dir string) (*GoGit, error) {
	r, err := gg.PlainOpen(dir)
	return &GoGit{Dir: dir, r: r}, err
}

func (g *GoGit) Name() string { return "go-git" }
func (g *GoGit) Close() error { return nil }

func (g *GoGit) Branch() (string, error) {
	h, err := g.r.Head()
	if err != nil {
		return "", err
	}
	return h.Name().Short(), nil
}

func (g *GoGit) Head(ref string) (string, error) {
	h, err := g.r.ResolveRevision(plumbing.Revision(ref))
	if err != nil {
		return "", err
	}
	return h.String(), nil
}

func (g *GoGit) commit(ref string) (*object.Commit, error) {
	h, err := g.r.ResolveRevision(plumbing.Revision(ref))
	if err != nil {
		return nil, err
	}
	return g.r.CommitObject(*h)
}

func (g *GoGit) Log(ref string) ([]string, error) {
	h, err := g.r.ResolveRevision(plumbing.Revision(ref))
	if err != nil {
		return nil, err
	}
	it, err := g.r.Log(&gg.LogOptions{From: *h, Order: gg.LogOrderCommitterTime})
	if err != nil {
		return nil, err
	}
	var out []string
	err = it.ForEach(func(c *object.Commit) error { out = append(out, c.Hash.String()); return nil })
	return out, err
}

func (g *GoGit) Show(ref, path string) ([]byte, error) {
	c, err := g.commit(ref)
	if err != nil {
		return nil, err
	}
	f, err := c.File(path)
	if err != nil {
		return nil, err
	}
	rd, err := f.Reader()
	if err != nil {
		return nil, err
	}
	defer rd.Close()
	return io.ReadAll(rd)
}

func (g *GoGit) Files(ref string) ([]string, error) {
	c, err := g.commit(ref)
	if err != nil {
		return nil, err
	}
	t, err := c.Tree()
	if err != nil {
		return nil, err
	}
	var out []string
	err = t.Files().ForEach(func(f *object.File) error { out = append(out, f.Name); return nil })
	return sorted(out), err
}

func (g *GoGit) Changed() ([]string, error) {
	w, err := g.r.Worktree()
	if err != nil {
		return nil, err
	}
	st, err := w.Status()
	if err != nil {
		return nil, err
	}
	var out []string
	for p, s := range st {
		if s.Worktree != gg.Unmodified || s.Staging != gg.Unmodified {
			out = append(out, p)
		}
	}
	return sorted(out), nil
}

func (g *GoGit) Branches() ([]string, error) {
	it, err := g.r.Branches()
	if err != nil {
		return nil, err
	}
	var out []string
	err = it.ForEach(func(r *plumbing.Reference) error { out = append(out, r.Name().Short()); return nil })
	return sorted(out), err
}

// Commit adds the paths and commits the whole index: go-git has no "commit --only".
func (g *GoGit) Commit(msg string, paths []string) (string, error) {
	w, err := g.r.Worktree()
	if err != nil {
		return "", err
	}
	for _, p := range paths {
		if _, err := w.Add(p); err != nil {
			return "", err
		}
	}
	sig := &object.Signature{Name: "Bench", Email: "bench@example.invalid", When: time.Now()}
	h, err := w.Commit(msg, &gg.CommitOptions{Author: sig, Committer: sig})
	return h.String(), err
}

func (g *GoGit) Checkout(branch string) error {
	w, err := g.r.Worktree()
	if err != nil {
		return err
	}
	return w.Checkout(&gg.CheckoutOptions{Branch: plumbing.NewBranchReferenceName(branch)})
}

// FastForward moves the branch with go-git's merge, which moves the ref only; a reset brings the working tree along.
func (g *GoGit) FastForward(target string) error {
	h, err := g.r.ResolveRevision(plumbing.Revision(target))
	if err != nil {
		return err
	}
	if err := g.r.Merge(*plumbing.NewHashReference("x", *h), gg.MergeOptions{Strategy: gg.FastForwardMerge}); err != nil {
		return err
	}
	w, err := g.r.Worktree()
	if err != nil {
		return err
	}
	return w.Reset(&gg.ResetOptions{Commit: *h, Mode: gg.MergeReset})
}

// Merge: go-git v5 has no three-way merge.
func (g *GoGit) Merge(other string) error {
	h, err := g.r.ResolveRevision(plumbing.Revision(other))
	if err != nil {
		return err
	}
	return g.r.Merge(*plumbing.NewHashReference("x", *h), gg.MergeOptions{Strategy: 1})
}

func (g *GoGit) Fetch(remote string) error {
	err := g.r.Fetch(&gg.FetchOptions{RemoteName: remote})
	if errors.Is(err, gg.NoErrAlreadyUpToDate) {
		return nil
	}
	return err
}

func (g *GoGit) PushWithLease(remote, branch, expected string) error {
	ref := plumbing.NewBranchReferenceName(branch)
	err := g.r.Push(&gg.PushOptions{
		RemoteName:     remote,
		RefSpecs:       []config.RefSpec{config.RefSpec(fmt.Sprintf("%s:%s", ref, ref))},
		ForceWithLease: &gg.ForceWithLease{RefName: ref, Hash: plumbing.NewHash(expected)},
	})
	if errors.Is(err, gg.NoErrAlreadyUpToDate) {
		return nil
	}
	if err != nil && strings.Contains(err.Error(), "non-fast-forward") {
		return ErrMoved
	}
	return err
}
