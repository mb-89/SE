package vcs

import (
	"fmt"
	"strings"

	sio "se/internal/io"
	"se/internal/io/port"
	"se/internal/io/vcs/gitwords"
)

// Push pushes ref; a refused push answers the remote's reason, unchanged (C26).
func (r *Real) Push(remote, ref string) error {
	return r.run("", "push", "-q", remote, ref)
}

// PushWithLease: see sio.VersionControl (VC1.2).
//
// A lease push is a force push (SP10): with a lease that matches, git overwrites the remote's commit even when the
// local branch does not hold it. So the push starts only when expect is in the local branch (ErrNotMerged
// otherwise). The lease then guards the remote against a push by another worker between the check and the update.
// Git gives no typed refusal; the --porcelain lines tell a stale lease from a hook's refusal.
func (r *Real) PushWithLease(remote, branch, expect string) error {
	if expect != "" {
		if _, err := r.git("", "merge-base", "--is-ancestor", expect, "refs/heads/"+branch); err != nil {
			if err == gitwords.ErrNoRepo {
				return err
			}
			return fmt.Errorf("push %s to %s: %s is not in %s: %w", branch, remote, expect, branch, port.ErrNotMerged)
		}
	}
	ref := "refs/heads/" + branch
	out, err := r.git("", "push", "--porcelain", "--force-with-lease="+ref+":"+expect, remote, ref+":"+ref)
	if err == nil {
		return nil
	}
	if !stale(out, ref) {
		return err
	}
	now, lerr := r.git("", "ls-remote", remote, ref)
	if lerr != nil {
		return fmt.Errorf("%w; ls-remote: %v", &sio.Moved{Remote: remote, Branch: branch}, lerr)
	}
	id, _, _ := strings.Cut(strings.TrimSpace(now), "\t")
	return &sio.Moved{Remote: remote, Branch: branch, Now: id}
}

// stale tells from git push --porcelain output whether git refused ref because the remote's branch is not where
// the caller expected: a line "!\t<src>:<ref>\t[rejected] (<reason>)". A hook's refusal is "[remote rejected]".
func stale(porcelain, ref string) bool {
	for _, l := range gitwords.Lines(porcelain) {
		f := strings.SplitN(l, "\t", 3)
		if len(f) == 3 && f[0] == "!" && strings.HasSuffix(f[1], ":"+ref) && strings.HasPrefix(f[2], "[rejected]") {
			return true
		}
	}
	return false
}
