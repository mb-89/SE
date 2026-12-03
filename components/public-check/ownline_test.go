package publiccheck

import (
	"strings"
	"testing"
)

// foreignLine is a line without the public check whose commit publishes an address, as main's old
// Go line does; the answer is its tip.
func foreignLine(r *fakeRepo) string {
	return r.commit(map[string]string{"main.go": "package main\n"}, "Old line", as("alice <alice"+at+"corp.test>"))
}

// SE's own line, which `se hygiene` checks: the commits whose tree carries the public check, by
// either marker, and none of the foreign line below them.
func TestTheOwnLineLeavesAForeignLineBelowItAlone(t *testing.T) {
	for _, marker := range LineMarkers {
		t.Run(marker, func(t *testing.T) {
			r := newRepo(t)
			base := foreignLine(r)
			r.commit(map[string]string{marker: "# check\n"}, "Switch to se")
			if line, _ := OwnLine(r); line != "HEAD --not "+base {
				t.Fatalf("the own line is %q", line)
			}
			out, code := r.run(Options{})
			expect(t, out, code, 1)
			out, code = r.run(Options{OwnLine: true})
			expect(t, out, code, 0, "1 commits")
		})
	}
}

func TestTheOwnLineStillRefusesAForeignIdentityOnIt(t *testing.T) {
	r := newRepo(t)
	foreignLine(r)
	r.commit(map[string]string{LineMarkers[0]: "# check\n"}, "Switch to se", as("bob <bob"+at+"corp.test>"))
	out, code := r.run(Options{OwnLine: true})
	expect(t, out, code, 1, "author: email-address")
}

// GitHub's merge ref of a pull request into main: first parent the old line's tip, second the
// switch commits; both the merge and the switch commits are SE's line.
func TestTheOwnLineIncludesBothSidesOfAMergeRef(t *testing.T) {
	r := newRepo(t)
	base := foreignLine(r)
	r.switchTo("switch", "")
	r.commit(map[string]string{LineMarkers[1]: "# check\n"}, "Switch to se")
	r.switchTo("main", base)
	r.merge("switch")
	if line, _ := OwnLine(r); line != "HEAD --not "+base {
		t.Fatalf("the own line is %q", line)
	}
	out, code := r.run(Options{OwnLine: true})
	expect(t, out, code, 0, "2 commits")
}

// A commit's tree never changes, so a later run asks git nothing about the commits it has seen and
// answers the same.
func TestTheOwnLineAsksGitOnceForEachCommit(t *testing.T) {
	r := newRepo(t)
	base := foreignLine(r)
	r.commit(map[string]string{LineMarkers[0]: "# check\n"}, "Switch to se")
	first, _ := OwnLine(r)
	asked := r.holds
	second, _ := OwnLine(r)
	if first != "HEAD --not "+base || second != first || r.holds != asked {
		t.Fatalf("the own line is %q, then %q after %d more questions", first, second, r.holds-asked)
	}
	r.commit(map[string]string{"a.md": "a\n"}, "Next")
	if third, _ := OwnLine(r); third != first || r.holds != asked+1 {
		t.Fatalf("the own line is %q after %d questions for one new commit", third, r.holds-asked)
	}
}

func TestTheOwnLineAndAHistoryOrRangeExcludeEachOther(t *testing.T) {
	r := newRepo(t)
	r.commit(map[string]string{LineMarkers[0]: "# check\n"}, "Start")
	out, code := r.run(Options{OwnLine: true, Range: "HEAD"})
	if code != 2 || !strings.Contains(out, "--range and --history exclude each other") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
}
