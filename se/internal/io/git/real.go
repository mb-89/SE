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
	"slices"
	"sort"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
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

// Top gives the top folder of the work tree that holds the folder dir, or dir when none does (C13: foreign).
func Top(dir string) string {
	out, err := Real{Dir: dir}.git("", "rev-parse", "--show-toplevel")
	if top := strings.TrimSpace(out); err == nil && top != "" {
		return filepath.FromSlash(top)
	}
	return dir
}

// Line is the line of git's message that says what happened, as SE answers in one line (C43): for a refused push
// the remote's reason (C37), its first "remote:" line or else its "! [rejected]" line; for anything else the first
// line that is not blank, a hint, a warning or the "To <url>" line of a push. The module's errors keep git's text.
func Line(err error) string {
	ls := lines(err.Error())
	for _, prefix := range []string{"remote: ", "! ["} {
		for _, l := range ls {
			if strings.HasPrefix(l, prefix) {
				return l
			}
		}
	}
	for _, l := range ls {
		if !strings.HasPrefix(l, "hint:") && !strings.HasPrefix(l, "warning:") && !strings.HasPrefix(l, "To ") {
			return l
		}
	}
	if len(ls) > 0 {
		return ls[0]
	}
	return ""
}

// Message joins a message and its trailers, in their order, the way both modules write them.
func Message(message string, trailers sio.Trailers) string {
	msg := strings.TrimSpace(message)
	if len(trailers) == 0 {
		return msg
	}
	var b strings.Builder
	b.WriteString(msg + "\n")
	for _, t := range trailers {
		fmt.Fprintf(&b, "\n%s: %s", t.Key, t.Value)
	}
	return b.String()
}

// all is the pathspec of the whole working tree but the local paths (C41).
func all() []string { return pathspec([]string{"."}) }

// pathspec is the pathspec of the paths but the local paths (C41), after "--". A local path is excluded only when
// a folder of the paths holds it: with any exclude, git adds no file of a new folder that is named by itself.
func pathspec(paths []string) []string {
	out := []string{"--"}
	for _, p := range paths {
		if !files.IsLocal(p) {
			out = append(out, p)
		}
	}
	if len(out) == 1 {
		return nil
	}
	for _, l := range files.Local() {
		if slices.ContainsFunc(out[1:], func(p string) bool {
			d := strings.TrimSuffix(path.Clean(p), "/") + "/"
			return p == "." || strings.HasPrefix(l, d)
		}) {
			out = append(out, ":(exclude)"+l)
		}
	}
	return out
}

// Commit adds the named paths (new, changed and deleted files) and commits them alone ("git commit --only"):
// what else is staged stays staged and uncommitted.
func (r Real) Commit(message string, trailers sio.Trailers, paths []string) (string, error) {
	spec := pathspec(paths)
	st := ""
	if spec != nil {
		var err error
		if st, err = r.git("", append([]string{"status", "--porcelain"}, spec...)...); err != nil {
			return "", err
		}
	}
	if strings.TrimSpace(st) == "" {
		return "", errors.New("nothing to commit, working tree clean")
	}
	if _, err := r.git("", append([]string{"add", "-A"}, spec...)...); err != nil {
		return "", err
	}
	if _, err := r.git(Message(message, trailers), append([]string{"commit", "-q", "-F", "-"}, spec...)...); err != nil {
		return "", err
	}
	id, err := r.git("", "rev-parse", "HEAD")
	return strings.TrimSpace(id), err
}

// CommitEmpty commits nothing but the message ("git commit --allow-empty --only" with no paths).
func (r Real) CommitEmpty(message string, trailers sio.Trailers) (string, error) {
	if _, err := r.git(Message(message, trailers), "commit", "-q", "--allow-empty", "--only", "-F", "-"); err != nil {
		return "", err
	}
	id, err := r.git("", "rev-parse", "HEAD")
	return strings.TrimSpace(id), err
}

func (r Real) Log(ref string) ([]sio.Commit, error) {
	if ref == "" {
		ref = "HEAD"
	}
	out, err := r.git("", "log", "--format=%x1e%H%x1f%aI%x1f%an <%ae>%x1f%B%x1f%(trailers:only,unfold)%x1f", "--name-only",
		"--no-renames", "-z", ref, "--")
	if err != nil {
		return nil, err
	}
	var cs []sio.Commit
	for _, part := range strings.Split(out, "\x1e") {
		f := strings.Split(part, "\x1f")
		if len(f) < 6 {
			continue
		}
		date, err := time.Parse(time.RFC3339, f[1])
		if err != nil {
			return nil, err
		}
		c := sio.Commit{ID: f[0], Date: date, Author: f[2], Message: strings.TrimSpace(f[3]), Trailers: trailers(f[4])}
		for _, n := range names(f[5]) {
			c.Files = append(c.Files, strings.TrimPrefix(n, "\n")) // a line break comes before the first name
		}
		sort.Strings(c.Files)
		cs = append(cs, c)
	}
	return cs, nil
}

// trailers reads "Key: value" lines, in their order.
func trailers(s string) sio.Trailers {
	var out sio.Trailers
	for _, l := range strings.Split(s, "\n") {
		if k, v, ok := strings.Cut(l, ": "); ok && k != "" && !strings.ContainsAny(k, " \t") {
			out = append(out, sio.Trailer{Key: k, Value: strings.TrimSpace(v)})
		}
	}
	return out
}

func (r Real) Show(ref, p string) ([]byte, error) {
	if _, err := r.git("", "cat-file", "-e", ref+":"+p); err != nil {
		if errors.Is(err, ErrNoRepo) {
			return nil, err
		}
		return nil, sio.ErrNotFound
	}
	out, err := r.git("", "cat-file", "blob", ref+":"+p)
	return []byte(out), err
}

func (r Real) Changed(base string) ([]string, error) {
	d, err := r.git("", append([]string{"diff", "--name-only", "--no-renames", "-z", base}, all()...)...)
	if err != nil {
		return nil, err
	}
	u, err := r.Untracked()
	if err != nil {
		return nil, err
	}
	out := append(names(d), u...)
	sort.Strings(out)
	return slices.Compact(out), nil
}

func (r Real) Files(ref string) ([]string, error) {
	out, err := r.git("", "ls-tree", "-r", "-z", "--name-only", "--full-tree", ref)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(names(out), files.IsLocal), nil
}

// Tags: an annotated tag names the commit it points to (%(*objectname)), a lightweight one its own object.
func (r Real) Tags() ([]sio.Tag, error) {
	out, err := r.git("", "for-each-ref", "refs/tags", "--format=%(refname:short)%09%(*objectname)%09%(objectname)")
	if err != nil {
		return nil, err
	}
	var tags []sio.Tag
	for _, l := range lines(out) {
		f := strings.Split(l, "\t")
		if len(f) != 3 {
			continue
		}
		id := f[1]
		if id == "" {
			id = f[2]
		}
		tags = append(tags, sio.Tag{Name: f[0], ID: id})
	}
	return tags, nil
}

func (r Real) Tag(name, message string) error {
	_, err := r.git(message, "tag", "-a", "-F", "-", name)
	return err
}

func (r Real) Untracked() ([]string, error) {
	u, err := r.git("", append([]string{"ls-files", "-z", "--others", "--exclude-standard"}, all()...)...)
	return names(u), err
}

// names are the paths of git's -z output: NUL after each, no quotes, every byte as it is (C37 porcelain).
func names(s string) []string {
	var out []string
	for _, n := range strings.Split(s, "\x00") {
		if n != "" && n != "\n" {
			out = append(out, n)
		}
	}
	return out
}

// lines are the lines of s that are not empty.
func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (r Real) Branch() (string, error) {
	b, err := r.git("", "symbolic-ref", "--short", "HEAD")
	return strings.TrimSpace(b), err
}

// DefaultBranch: see sio.Git.
func (r Real) DefaultBranch() (string, string, error) {
	if _, err := r.Branch(); errors.Is(err, ErrNoRepo) {
		return "", "", err
	}
	exists := func(b string) bool {
		_, err := r.git("", "rev-parse", "--verify", "-q", "refs/heads/"+b)
		return b != "" && err == nil
	}
	branch := ""
	if h, err := r.git("", "symbolic-ref", "-q", "--short", "refs/remotes/origin/HEAD"); err == nil {
		branch = strings.TrimPrefix(strings.TrimSpace(h), "origin/")
	} else if c, _ := r.git("", "config", "--get", "init.defaultBranch"); exists(strings.TrimSpace(c)) {
		branch = strings.TrimSpace(c)
	} else if i := slices.IndexFunc([]string{"main", "master"}, exists); i >= 0 {
		branch = []string{"main", "master"}[i]
	} else {
		return "", "", errors.New("no default branch: no origin/HEAD, no init.defaultBranch, no main or master")
	}
	remote, _ := r.git("", "config", "--get", "branch."+branch+".remote")
	if remote = strings.TrimSpace(remote); remote == "" {
		rs, err := r.Remotes()
		if err != nil {
			return "", "", err
		}
		if len(rs) == 1 {
			remote = rs[0]
		}
	}
	return branch, remote, nil
}

// New: see sio.Git.
func (r Real) New(dir string) (sio.Git, error) {
	if err := folder(dir); err != nil {
		return nil, err
	}
	branch, err := r.git("", "config", "--get", "init.defaultBranch")
	if branch = strings.TrimSpace(branch); err != nil || branch == "" {
		branch = "main"
	}
	if _, err := r.git("", "init", "-q", "-b", branch, dir); err != nil {
		return nil, err
	}
	return Real{Dir: filepath.Join(r.Dir, filepath.FromSlash(dir)), Env: r.Env}, nil
}

// Identity: see sio.Git. `git var GIT_AUTHOR_IDENT` gives the identity a commit takes, from the settings or the
// variables: "Name <email> <time> <zone>". A Git with none fails with "Author identity unknown" or cannot
// auto-detect an email.
func (r Real) Identity() (string, string, error) {
	out, err := r.git("", "var", "GIT_AUTHOR_IDENT")
	if err != nil {
		if m := err.Error(); strings.Contains(m, "identity unknown") || strings.Contains(m, "auto-detect") ||
			strings.Contains(m, "empty ident") {
			return "", "", nil
		}
		return "", "", err
	}
	name, rest, ok := strings.Cut(strings.TrimSpace(out), " <")
	email, _, ok2 := strings.Cut(rest, ">")
	if !ok || !ok2 {
		return "", "", fmt.Errorf("git var GIT_AUTHOR_IDENT: cannot read %q", out)
	}
	return name, email, nil
}

// SetIdentity: see sio.Git.
func (r Real) SetIdentity(name, email string) error {
	if _, err := r.git("", "config", "--global", "user.name", name); err != nil {
		return err
	}
	_, err := r.git("", "config", "--global", "user.email", email)
	return err
}

// folder checks that dir names a folder below the working folder.
func folder(dir string) error {
	q := path.Clean(strings.ReplaceAll(dir, "\\", "/"))
	if path.IsAbs(q) || q == "." || q == ".." || strings.HasPrefix(q, "../") || filepath.IsAbs(dir) {
		return &sio.Refused{Msg: dir + " is not a folder below the working folder"}
	}
	return nil
}

// Stash: see sio.Git. It compares refs/stash before and after: git stash push makes no entry when there is no
// change.
func (r Real) Stash() (bool, error) {
	before, _ := r.git("", "rev-parse", "-q", "--verify", "refs/stash")
	if _, err := r.git("", append([]string{"stash", "push", "-q", "-m", "se: put aside"}, all()...)...); err != nil {
		return false, err
	}
	after, _ := r.git("", "rev-parse", "-q", "--verify", "refs/stash")
	return after != before, nil
}

// Unstash: see sio.Git. --index gives back what was staged as staged.
func (r Real) Unstash() error {
	_, err := r.git("", "stash", "pop", "-q", "--index")
	return err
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

func (r Real) Remotes() ([]string, error) {
	out, err := r.git("", "remote")
	return lines(out), err
}

func (r Real) Checkout(ref string) error {
	_, err := r.git("", "checkout", "-q", ref)
	return err
}

// Merge answers the conflicting paths of a merge that stops on a conflict, and undoes it.
func (r Real) Merge(ref, message string, trailers sio.Trailers) (string, []string, error) {
	before, err := r.git("", "rev-parse", "HEAD")
	if err != nil {
		return "", nil, err
	}
	if _, err := r.git("", "merge", "-q", "--no-ff", "--no-edit", "-m", Message(message, trailers), ref); err != nil {
		u, _ := r.git("", "diff", "--name-only", "-z", "--diff-filter=U")
		conflicts := names(u)
		if len(conflicts) == 0 {
			return "", nil, err
		}
		if _, err := r.git("", "merge", "--abort"); err != nil {
			return "", nil, err
		}
		return "", conflicts, nil
	}
	id, err := r.git("", "rev-parse", "HEAD")
	if err == nil && id == before {
		err = errors.New("already up to date")
	}
	return strings.TrimSpace(id), nil, err
}

func (r Real) FastForward(branch, id string) error {
	if b, _ := r.Branch(); b == branch {
		return fmt.Errorf("fatal: %s is checked out", branch)
	}
	old, err := r.git("", "rev-parse", "--verify", "-q", "refs/heads/"+branch)
	if err != nil { // a missing branch starts at id
		_, err = r.git("", "update-ref", "refs/heads/"+branch, id, "")
		return err
	}
	if _, err := r.git("", "merge-base", "--is-ancestor", strings.TrimSpace(old), id); err != nil {
		return fmt.Errorf("not a fast-forward: %s is not an ancestor of %s", branch, id)
	}
	_, err = r.git("", "update-ref", "refs/heads/"+branch, id, strings.TrimSpace(old))
	return err
}

// The stand-ins of C37 uses 2, 4 and 15 (7.2): chapter 8 builds them.
func (r Real) WorktreeRemove(name string) error {
	_, err := r.git("", "worktree", "remove", "--force", filepath.Join(r.Dir, filepath.FromSlash(path.Join(WorktreeDir, name))))
	return err
}

func (r Real) BranchDelete(name string) error {
	_, err := r.git("", "branch", "-q", "-D", name)
	return err
}

func (r Real) Branches() ([]string, error) {
	out, err := r.git("", "for-each-ref", "--format=%(refname:short)", "--sort=refname", "refs/heads/")
	return lines(out), err
}

func (r Real) Unpushed(base, branch string) ([]string, error) {
	out, err := r.git("", "cherry", base, branch)
	var ids []string
	for _, l := range lines(out) {
		if id, ok := strings.CutPrefix(l, "+ "); ok {
			ids = append(ids, id)
		}
	}
	return ids, err
}
func (r Real) LogSince(since, trailer string) ([]sio.Commit, error) {
	return nil, fmt.Errorf("git.log since: %w", sio.ErrNotImplemented)
}
func (r Real) TagTarget(name string) ([]string, error) {
	return nil, fmt.Errorf("git.tag_target: %w", sio.ErrNotImplemented)
}
