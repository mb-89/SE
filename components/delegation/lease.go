package delegation

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

// The part leases: a box owns a part while it holds the part's lease, the branch
// `claims/part/<name>` on the issues' repository, a branch as a cloud session's proxy refuses a
// push to any ref outside refs/heads/ (HTTP 403). Every write of it is a git push through SE's git
// door under a lease on the ref (`--force-with-lease`):
// a take expects no ref, and git refuses it where one stands, so of two boxes taking one part
// exactly one holds it (as a Kubernetes lease is taken); a renewal or an end expects the commit it
// read, so it moves or deletes only the lease as it was read. The ref points at a parentless commit
// made for it in a scratch repository, whose message names the box, its one branch, and whose
// committer time is the lease's last renewal. Every pull renews the box's leases by moving the ref
// to a fresh commit (the Kafka heartbeat), the box's end deletes them, and the sweep deletes a lease
// whose box ended or whose renewal is older than the limit, so the part is free for the next box.
// The leases are read through GitHub's API, and are the one record of which parts a box owns.

// leasePrefix is where the part leases live among the repository's refs, below refs/; the branch
// sweep (branch-cleanup.yml PREFIXES) and the leftover report (work_tickets.py
// LEASE_BRANCH_PREFIX) leave the branches below it alone.
const leasePrefix = "heads/" + leaseBranch

// leaseBranch is the lease branches' prefix: part <name>'s lease is the branch leaseBranch<name>.
const leaseBranch = "claims/part/"

// leaseGrace is how long a lease stands after its renewal before the sweep may judge its box ended:
// a box's start takes its leases before it pushes its branch.
const leaseGrace = 10 * time.Minute

// lease is one part's lease as its ref and commit read.
type lease struct {
	part    string
	box     string
	sha     string
	renewed time.Time
}

var leaseBox = regexp.MustCompile(`(?m)^box: (\S+)$`)

// leaseMessage is the commit message of a lease the box holds.
func leaseMessage(part, box string) string {
	return "se box lease: part " + part + "\n\nbox: " + box + "\n"
}

// leaseOf reads the commit sha of a part's lease; nil where the commit is not read.
func leaseOf(g gitHub, part, sha string) (*lease, error) {
	commit, err := g.obj("git/commits/" + sha)
	if err != nil {
		return nil, err
	}
	l := &lease{part: part, sha: sha}
	if m := leaseBox.FindStringSubmatch(Str(commit.Get("message"))); m != nil {
		l.box = m[1]
	}
	if committer, ok := commit.Get("committer").(*Obj); ok {
		if at, err := time.Parse(time.RFC3339, Str(committer.Get("date"))); err == nil {
			l.renewed = at
		}
	}
	return l, nil
}

// readLease is part's lease, nil where none stands.
func readLease(g gitHub, part string) (*lease, error) {
	ref, err := g.obj("git/ref/" + leasePrefix + url.PathEscape(part))
	if httpStatus(err) == 404 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	object, _ := ref.Get("object").(*Obj)
	if object == nil {
		return nil, refuse("the lease of part %s names no commit", part)
	}
	return leaseOf(g, part, Str(object.Get("sha")))
}

// allLeases are the part leases standing, by part.
func allLeases(g gitHub) (map[string]*lease, error) {
	// No trailing slash: GitHub refuses `matching-refs/heads/claims/part/` (HTTP 400, its path not
	// canonical), and the prefix check below keeps only the refs below it.
	listed, err := g.get("git/matching-refs/" + strings.TrimSuffix(leasePrefix, "/"))
	if err != nil {
		return nil, err
	}
	refs, _ := listed.([]any)
	found := map[string]*lease{}
	for _, item := range refs {
		ref, ok := item.(*Obj)
		if !ok {
			continue
		}
		part, ok := strings.CutPrefix(Str(ref.Get("ref")), "refs/"+leasePrefix)
		object, _ := ref.Get("object").(*Obj)
		if !ok || part == "" || object == nil {
			continue
		}
		l, err := leaseOf(g, part, Str(object.Get("sha")))
		if err != nil {
			return nil, err
		}
		found[part] = l
	}
	return found, nil
}

// leaseRef is the ref of part's lease.
func leaseRef(part string) string { return "refs/" + leasePrefix + part }

// leaseRemote is where the lease pushes go: the URL of the issues' remote where the checkout names
// it, else the remote as issueRemote answers it.
func (env Env) leaseRemote(ctx context.Context, repo Repo) string {
	remote := env.issueRemote(ctx, repo)
	if named := env.git(ctx, env.Root, "remote", "get-url", remote); named.code == 0 && strings.TrimSpace(named.out) != "" {
		return strings.TrimSpace(named.out)
	}
	return remote
}

// leaseIdentity is the checkout's commit identity as the variables a lease commit is made with,
// author and committer alike, at now.
func (env Env) leaseIdentity(ctx context.Context, now time.Time) ([]string, error) {
	at := now.UTC().Format(time.RFC3339)
	vars := []string{"GIT_AUTHOR_DATE=" + at, "GIT_COMMITTER_DATE=" + at}
	for _, key := range []string{"name", "email"} {
		read := env.git(ctx, env.Root, "config", "user."+key)
		value := strings.TrimSpace(read.out)
		if read.code != 0 || value == "" {
			return nil, refuse("a part lease is committed as the checkout's identity, and %s sets no user.%s; set it with work_tickets.py identity", env.Root, key)
		}
		vars = append(vars, "GIT_AUTHOR_"+strings.ToUpper(key)+"="+value, "GIT_COMMITTER_"+strings.ToUpper(key)+"="+value)
	}
	return vars, nil
}

// pushLease writes part's lease on remote by git push through the git door, under a lease on the
// ref (`--force-with-lease`) that holds only while the ref is expect, absent for "": for box, a
// lease commit made now in a scratch repository, parentless with the empty tree and its message
// naming the box; for "", the ref's deletion. The commit pushed ("" for a deletion) and the push,
// whose exit code says whether it held; an error where the commit could not be made.
func (env Env) pushLease(ctx context.Context, remote, part, box, expect string) (string, ran, error) {
	scratch, err := os.MkdirTemp("", "se-lease-")
	if err != nil {
		return "", ran{}, err
	}
	defer os.RemoveAll(scratch)
	if _, err := env.checkedGit(ctx, scratch, "init", "-q", "-b", "lease"); err != nil {
		return "", ran{}, err
	}
	spec, sha := ":"+leaseRef(part), ""
	if box != "" {
		vars, err := env.leaseIdentity(ctx, env.Now())
		if err != nil {
			return "", ran{}, err
		}
		if made := env.gitIn(ctx, scratch, vars, "commit", "-q", "--allow-empty", "-m", leaseMessage(part, box)); made.code != 0 {
			return "", ran{}, refuse("the lease commit of part %s could not be made: %s", part, made.detail())
		}
		head, err := env.checkedGit(ctx, scratch, "rev-parse", "HEAD")
		if err != nil {
			return "", ran{}, err
		}
		sha = strings.TrimSpace(head)
		spec = sha + spec
	}
	pushed := env.git(ctx, scratch, "push", "--porcelain", "--force-with-lease="+leaseRef(part)+":"+expect, remote, spec)
	return sha, pushed, nil
}

// takeLease takes part's lease for box: true where box holds it now (taken, or held already), else
// false and the box that holds it. The push expects no lease, and git refuses it where one stands,
// so of two boxes taking one part at once exactly one holds it.
func takeLease(ctx context.Context, env Env, g gitHub, part, box string) (bool, string, error) {
	if held, err := readLease(g, part); err != nil {
		return false, "", err
	} else if held != nil {
		return held.box == box, held.box, nil
	}
	_, pushed, err := env.pushLease(ctx, env.leaseRemote(ctx, g.repo), part, box, "")
	if err != nil {
		return false, "", err
	}
	if pushed.code == 0 {
		return true, box, nil
	}
	held, err := readLease(g, part)
	if err != nil {
		return false, "", err
	}
	if held == nil {
		return false, "", fmt.Errorf("the lease of part %s could not be taken, yet none stands: %s", part, pushed.detail())
	}
	return held.box == box, held.box, nil
}

// renewLease moves box's lease of part to a fresh commit, expecting the lease it read; refused
// where another box holds it now or none stands, as a box whose lease was swept owns that part no
// more.
func renewLease(ctx context.Context, env Env, g gitHub, part, box string) error {
	held, err := readLease(g, part)
	if err != nil {
		return err
	}
	if held != nil && held.box == box {
		_, pushed, err := env.pushLease(ctx, env.leaseRemote(ctx, g.repo), part, box, held.sha)
		if err != nil || pushed.code == 0 {
			return err
		}
		now, err := readLease(g, part)
		if err != nil {
			return err
		}
		if now != nil && now.sha == held.sha {
			return fmt.Errorf("the lease of part %s could not be renewed: %s", part, pushed.detail())
		}
		held = now
	}
	holder := "no box"
	if held != nil {
		holder = "box " + held.box
	}
	return refuse("box %s holds the lease of part %s no more (%s holds it); its claims stand, and it takes no further work on that part", box, part, holder)
}

// dropLease deletes the lease l, expecting it as read: whether it is gone now, false where it was
// renewed or taken again since, so it stands.
func (env Env) dropLease(ctx context.Context, g gitHub, l *lease) (bool, error) {
	_, pushed, err := env.pushLease(ctx, env.leaseRemote(ctx, g.repo), l.part, "", l.sha)
	if err != nil || pushed.code == 0 {
		return err == nil, err
	}
	now, err := readLease(g, l.part)
	if err != nil {
		return false, err
	}
	switch {
	case now == nil:
		return true, nil
	case now.sha != l.sha:
		return false, nil
	}
	return false, fmt.Errorf("the lease of part %s could not be ended: %s", l.part, pushed.detail())
}

// releaseLease ends box's lease of part; a lease gone already, or another box's, is left as it is.
func (env Env) releaseLease(ctx context.Context, g gitHub, part, box string) error {
	held, err := readLease(g, part)
	if err != nil || held == nil || held.box != box {
		return err
	}
	_, err = env.dropLease(ctx, g, held)
	return err
}

// boxParts are the parts box holds among leases, sorted.
func boxParts(leases map[string]*lease, box string) []string {
	var parts []string
	for part, l := range leases {
		if l.box == box {
			parts = append(parts, part)
		}
	}
	sort.Strings(parts)
	return parts
}

// sweep deletes each lease whose renewal is older than limit, or whose box ended, its branch gone
// from origin past the grace after its renewal; the parts it freed, each with why.
func (env Env) sweep(ctx context.Context, g gitHub, leases map[string]*lease, limit time.Duration) ([]string, error) {
	now := env.Now()
	var freed []string
	for _, part := range sortedLeaseParts(leases) {
		l := leases[part]
		age := now.Sub(l.renewed)
		why := ""
		switch {
		case l.renewed.IsZero() || age > limit:
			why = fmt.Sprintf("its last renewal is %s old, past the %s limit", hoursText(age), hoursText(limit))
		case age > leaseGrace && l.box != "":
			if _, err := g.obj("git/ref/heads/" + url.PathEscape(l.box)); httpStatus(err) == 404 {
				why = "its box " + l.box + " ended: its branch is gone"
			} else if err != nil {
				return nil, err
			}
		}
		if why == "" {
			continue
		}
		dropped, err := env.dropLease(ctx, g, l)
		if err != nil {
			return nil, err
		}
		if !dropped {
			continue
		}
		delete(leases, part)
		freed = append(freed, part+" ("+why+")")
	}
	return freed, nil
}

func sortedLeaseParts(leases map[string]*lease) []string {
	parts := make([]string, 0, len(leases))
	for part := range leases {
		parts = append(parts, part)
	}
	sort.Strings(parts)
	return parts
}
