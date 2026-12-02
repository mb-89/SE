// se:template se/go-package 1.0.0

package delivery

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"time"

	"kern/v4/git"
)

// Godmode (scripts/godmode.py, docs/fleet.md "Godmode"): the owner's exact-tree, time-limited lease
// past SE's landing gates. A lease is the ref refs/godmode/<tree>, a commit whose tree is the leased
// tree and whose message, after its title line, holds the lease as JSON. Acceptance takes a valid
// lease in place of the suite's verdict; the public check never takes one.

const (
	leaseRefPrefix = "refs/godmode/"
	leaseTitle     = "godmode lease"
)

var (
	// leaseClock is the time a lease's expiry is judged at; a test replaces it.
	leaseClock = time.Now
	// leaseLog is where a gate that takes a lease says so; a test replaces it.
	leaseLog io.Writer = os.Stderr
)

// leaseLine is the line of the valid lease on commit's tree, as godmode.py's Lease.line writes it,
// or "" where the tree holds none, it is no lease of exactly that tree or it expired.
func leaseLine(ctx context.Context, root, commit string) string {
	tree, err := treeOf(ctx, root, commit)
	if err != nil {
		return ""
	}
	raw, err := git.Run(ctx, root, "cat-file", "commit", leaseRefPrefix+tree)
	if err != nil {
		return ""
	}
	return parseLease(raw, tree, leaseClock())
}

// parseLease is the line of the lease a `git cat-file commit` of a lease ref reads, "" where it is
// not a lease of exactly tree (its commit's tree and its message both name it) or expired at now.
func parseLease(raw, tree string, now time.Time) string {
	header, message, _ := strings.Cut(strings.ReplaceAll(raw, "\r\n", "\n"), "\n\n")
	named := false
	for _, line := range strings.Split(header, "\n") {
		named = named || line == "tree "+tree
	}
	title, body, _ := strings.Cut(message, "\n\n")
	if !named || strings.TrimSpace(title) != leaseTitle {
		return ""
	}
	var lease struct {
		Tree, Reason, Expires string
	}
	if json.Unmarshal([]byte(body), &lease) != nil || lease.Tree != tree || strings.TrimSpace(lease.Reason) == "" {
		return ""
	}
	expires, err := time.Parse(time.RFC3339, lease.Expires)
	if err != nil || !now.Before(expires) {
		return ""
	}
	return "godmode lease " + short(tree) + " (" + lease.Reason + ", expires " + expires.UTC().Format("2006-01-02T15:04:05Z") + ")"
}
