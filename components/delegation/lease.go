package delegation

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

// The part leases: a box owns a part while it holds the part's lease, the git ref
// `refs/claims/part/<name>` on the issues' repository, created through GitHub's create-reference
// API, which refuses a ref that exists, so of two boxes taking one part exactly one holds it (as a
// Kubernetes lease is taken). The ref points at a commit made for it whose message names the box,
// its one branch, and whose committer time is the lease's last renewal. Every pull renews the box's
// leases by moving the ref to a fresh commit (the Kafka heartbeat), the box's end deletes them, and
// the sweep deletes a lease whose box ended or whose renewal is older than the limit, so the part is
// free for the next box. The leases are the one record of which parts a box owns.

// leasePrefix is where the part leases live among the repository's refs.
const leasePrefix = "claims/part/"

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

func leaseRefPath(part string) string { return "git/refs/" + leasePrefix + url.PathEscape(part) }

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
	// No trailing slash: GitHub refuses `matching-refs/claims/part/` (HTTP 400, its path not
	// canonical), and the prefix check below keeps only the refs below claims/part/.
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

// leaseCommit makes the commit a lease of part for box points at: the integration branch's tree,
// on its tip, with the message naming the box; its committer time is now.
func leaseCommit(ctx context.Context, env Env, g gitHub, part, box string) (string, error) {
	base, err := integrationBranch(env.Root)
	if err != nil {
		return "", err
	}
	ref, err := g.obj("git/ref/heads/" + base)
	if err != nil {
		return "", err
	}
	object, _ := ref.Get("object").(*Obj)
	if object == nil {
		return "", refuse("the integration branch %s names no commit", base)
	}
	tip := Str(object.Get("sha"))
	commit, err := g.obj("git/commits/" + tip)
	if err != nil {
		return "", err
	}
	tree, _ := commit.Get("tree").(*Obj)
	if tree == nil {
		return "", refuse("the integration branch's commit %s names no tree", tip)
	}
	made, err := g.write("POST", "git/commits", O("message", leaseMessage(part, box), "tree", Str(tree.Get("sha")), "parents", []any{tip}))
	if err != nil {
		return "", err
	}
	o, _ := made.(*Obj)
	if o == nil || Str(o.Get("sha")) == "" {
		return "", refuse("GitHub made no commit for the lease of part %s", part)
	}
	return Str(o.Get("sha")), nil
}

// takeLease takes part's lease for box: true where box holds it now (taken, or held already), else
// false and the box that holds it. The create-reference API refuses a ref that exists, so the take
// is atomic.
func takeLease(ctx context.Context, env Env, g gitHub, part, box string) (bool, string, error) {
	if held, err := readLease(g, part); err != nil {
		return false, "", err
	} else if held != nil {
		return held.box == box, held.box, nil
	}
	sha, err := leaseCommit(ctx, env, g, part, box)
	if err != nil {
		return false, "", err
	}
	_, err = g.write("POST", "git/refs", O("ref", "refs/"+leasePrefix+part, "sha", sha))
	if httpStatus(err) == 422 {
		held, err := readLease(g, part)
		if err != nil {
			return false, "", err
		}
		if held == nil {
			return false, "", refuse("the lease of part %s was refused, yet none stands; take it again", part)
		}
		return held.box == box, held.box, nil
	}
	if err != nil {
		return false, "", err
	}
	return true, box, nil
}

// renewLease moves box's lease of part to a fresh commit; refused where another box holds it now
// or none stands, as a box whose lease was swept owns that part no more.
func renewLease(ctx context.Context, env Env, g gitHub, part, box string) error {
	held, err := readLease(g, part)
	if err != nil {
		return err
	}
	if held == nil || held.box != box {
		holder := "no box"
		if held != nil {
			holder = "box " + held.box
		}
		return refuse("box %s holds the lease of part %s no more (%s holds it); its claims stand, and it takes no further work on that part", box, part, holder)
	}
	sha, err := leaseCommit(ctx, env, g, part, box)
	if err != nil {
		return err
	}
	_, err = g.write("PATCH", leaseRefPath(part), O("sha", sha, "force", true))
	return err
}

// releaseLease deletes part's lease; a lease already gone is no error.
func releaseLease(g gitHub, part string) error {
	_, err := g.write("DELETE", leaseRefPath(part), nil)
	if httpStatus(err) == 422 || httpStatus(err) == 404 {
		return nil
	}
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
		if err := releaseLease(g, part); err != nil {
			return nil, err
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
