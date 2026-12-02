// se:template se/go-package 1.0.0

package delivery_test

import (
	"testing"
	"time"

	"se/components/delivery"
)

// leaseCommit is a lease ref's commit as `git cat-file commit` prints it, as godmode.py writes it.
func leaseCommit(tree, leased string) string {
	return "tree " + tree + "\nparent 0123\nauthor mb <mb> 1 +0000\ncommitter mb <mb> 1 +0000\n\n" +
		"godmode lease\n\n" + `{"commit": "0123", "expires": "2026-12-02T18:00:00Z", "granted_by": "owner", "reason": "push this now", "tree": "` + leased + `"}` + "\n"
}

func TestALeaseHoldsForExactlyItsTreeUntilItExpires(t *testing.T) {
	tree := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	before := time.Date(2026, 12, 2, 17, 59, 0, 0, time.UTC)
	want := "godmode lease aaaaaaaaaaaa (push this now, expires 2026-12-02T18:00:00Z)"
	if got := delivery.ParseLease(leaseCommit(tree, tree), tree, before); got != want {
		t.Fatalf("valid lease: got %q, want %q", got, want)
	}
	if got := delivery.ParseLease(leaseCommit(tree, tree), tree, before.Add(time.Minute)); got != "" {
		t.Fatalf("an expired lease holds: %q", got)
	}
	other := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	if got := delivery.ParseLease(leaseCommit(other, tree), tree, before); got != "" {
		t.Fatalf("a lease commit of another tree holds: %q", got)
	}
	if got := delivery.ParseLease(leaseCommit(tree, other), tree, before); got != "" {
		t.Fatalf("a lease naming another tree holds: %q", got)
	}
}
