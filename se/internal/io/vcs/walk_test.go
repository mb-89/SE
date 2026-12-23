package vcs

import (
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
)

// The walk through the kept process and git log say the same of a history, or the walk says that only git knows. The history
// has branches that join, commits of one second, clocks that go back, other zones, and messages whose last lines are
// trailers, nearly trailers, or none. SE_WALK=<repository> compares them in that one too.
func TestRealTheWalkSaysWhatGitSays(t *testing.T) {
	r := keptRepo(t)
	rnd := rand.New(rand.NewPCG(1, 2))
	messages := []string{
		"one line\n", "a title: with a colon\n", "title\n\nA text.\n", "title\n\nSE-Step: need\n", "title\n\nA text.\n\nSE-Step: shape\nSE-Inputs: a b\n",
		"title\n\nSE-Step: need\nno trailer here\n", "title\n\ntext\nSE-Step: need\n\n", "title\n\nSE-Step:need\n", "title\n\nSE-Step: need\n  goes on\n",
		"title\n\nSee https://example.invalid/x: it says so\n", "SE-Step: need\n", "title\n\nSE-Step: need\n\n# a comment\n", "title\n\nKey : value\n",
		"title\n\n(cherry picked from commit 1234)\n", "title\n\nSigned-off-by: A <a@b>\n(cherry picked from commit 1234)\n", "title\n\nSE-Step: \n",
		"title\n\n---\nSE-Step: need\n", "title\n\n# head\n\n---\n\ntext\n\nSE-Step: need\n", "title\n\n---\n\nSE-Step: need\n", "\n\ntitle\n", "", "title\r\n\r\nSE-Step: need\r\n", "title\n\nünï: ö\n",
	}
	var in strings.Builder
	at := int64(1700000000)
	const many = 160
	for i := 1; i <= many; i++ {
		at += rnd.Int64N(4) - 1
		m := messages[rnd.IntN(len(messages))]
		fmt.Fprintf(&in, "commit refs/heads/b%d\nmark :%d\nauthor A Name <a@example.invalid> %d %s\ncommitter C <c@example.invalid> %d +0000\ndata %d\n%s\n",
			rnd.IntN(5), i, at-rnd.Int64N(9999), []string{"+0000", "+0530", "-0800"}[rnd.IntN(3)], at, len(m), m)
		if i > 1 {
			fmt.Fprintf(&in, "from :%d\n", max(1, i-1-rnd.IntN(4)))
			if other := max(1, i-1-rnd.IntN(9)); rnd.IntN(3) == 0 && i > 6 {
				fmt.Fprintf(&in, "merge :%d\n", other)
			}
		}
	}
	fmt.Fprintf(&in, "reset refs/heads/end\nfrom :%d\n", many)
	if _, err := r.git(in.String(), "fast-import", "--quiet", "--force"); err != nil {
		t.Fatal(err)
	}
	run(t, r.Dir, "update-ref", "refs/remotes/seen/some/branch", "refs/heads/end~60")
	same(t, r, "refs/heads/end", "seen")
	if dir := os.Getenv("SE_WALK"); dir != "" {
		q := real(t, &Real{Dir: dir})
		same(t, q, "HEAD", "origin")
	}
}

// same compares the walk with git log for ref, and for ranges below it. seen is a remote with a branch here.
func same(t *testing.T, r *Real, ref, seen string) {
	t.Helper()
	want, err := r.commits(ref, "log", "--format=%x1e"+format, "-z")
	if err != nil {
		t.Fatal(err)
	}
	id, err := r.id(ref)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.whole(id)
	if err != nil || len(got) != len(want) {
		t.Fatalf("%s: the walk has %d commits, git log %d; %v", ref, len(got), len(want), err)
	}
	sure := 0
	for i, o := range got {
		w := want[i]
		if o.ID != w.ID || o.Author != w.Author || o.Message != w.Message || !o.Date.Equal(w.Date) || o.Date.String() != w.Date.String() {
			t.Fatalf("commit %d:\n%+v\ngit log says\n%+v", i, o.Commit, w)
		}
		if !o.sure {
			continue
		}
		sure++
		if len(o.Trailers) != len(w.Trailers) || len(w.Trailers) > 0 && !reflect.DeepEqual(o.Trailers, w.Trailers) {
			t.Errorf("the trailers of %q: %v; git log says %v", o.Message, o.Trailers, w.Trailers)
		}
	}
	t.Logf("%s: %d commits, the trailers of %d are sure", ref, len(got), sure)
	refs := []string{id}
	for i := 1; i < len(got); i += 1 + len(got)/40 {
		refs = append(refs, got[i].ID, got[i].ID+".."+id)
	}
	said := 0
	for _, x := range refs {
		cs, from, err := r.trailedOf(x, "SE-Step")
		if err != nil {
			continue
		}
		said++
		out, err := r.git("", "log", "--boundary", "--format=%m%H%x1f%P%x1f%aI%x1f%(trailers:only,unfold)%x1e", x, "--")
		if err != nil {
			t.Fatal(err)
		}
		wcs, wfrom, err := trailed(out, x, "SE-Step")
		if fmt.Sprint(ids(cs), from) != fmt.Sprint(ids(wcs), wfrom) || err != nil {
			t.Errorf("%s: the walk says %v from %v; git log %v from %v, %v", x, ids(cs), from, ids(wcs), wfrom, err)
		}
	}
	joined := 0
	for i, x := range refs {
		remote := []string{"", seen, "nobody"}[i%3]
		got, err := r.joinsOf(x, remote)
		if err != nil {
			continue
		}
		joined++
		if joined%7 != 1 && len(got) > 9 { // git starts once for each join
			continue
		}
		want, err := r.joinsAsked(x, remote)
		for _, js := range [][]sio.Join{got, want} {
			for i := range js {
				slices.Sort(js[i].Bases)
				slices.Sort(js[i].Cut)
			}
		}
		if fmt.Sprint(got) != fmt.Sprint(want) || err != nil {
			t.Errorf("%s: the walk finds the joins\n%v\ngit\n%v, %v", x, got, want, err)
		}
	}
	if joined == 0 {
		t.Errorf("%s: the walk answers no question for the joins", ref)
	}
	if sure == 0 || said == 0 {
		t.Errorf("%s: the trailers of %d commits are sure, and the walk answers %d of %d questions; want some", ref, sure, said, len(refs))
	}
	t.Logf("%s: the walk answers %d of %d questions", ref, said, len(refs))
}

func ids(cs []sio.Commit) (out []string) {
	for _, c := range cs {
		out = append(out, c.ID+" "+c.Date.String()+" "+fmt.Sprint(c.Trailers))
	}
	return out
}
