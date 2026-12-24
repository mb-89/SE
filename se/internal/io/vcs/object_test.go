package vcs

import (
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

// The kept process and git log say the same of a commit, or it says that only git knows. The commits are of other zones, and
// their messages have last lines that are trailers, nearly trailers, or none. SE_COMMITS=<repository> compares those of that one too.
func TestRealACommitIsAsGitSays(t *testing.T) {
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
	same(t, r, "refs/heads/end")
	if dir := os.Getenv("SE_COMMITS"); dir != "" {
		same(t, real(t, &Real{Dir: dir}), "HEAD")
	}
}

// same compares each commit that git log gives for ref with what the kept process says of it.
func same(t *testing.T, r *Real, ref string) {
	t.Helper()
	want, err := r.commits(ref, "log", "--format=%x1e"+format, "-z")
	if err != nil {
		t.Fatal(err)
	}
	sure := 0
	for _, w := range want {
		o, err := r.object(w.ID)
		if err != nil {
			t.Fatal(err)
		}
		if o.ID != w.ID || o.Author != w.Author || o.Message != w.Message || !o.Date.Equal(w.Date) || o.Date.String() != w.Date.String() {
			t.Fatalf("%+v\ngit log says\n%+v", o.Commit, w)
		}
		if !o.sure {
			continue
		}
		sure++
		if len(o.Trailers) != len(w.Trailers) || len(w.Trailers) > 0 && !reflect.DeepEqual(o.Trailers, w.Trailers) {
			t.Errorf("the trailers of %q: %v; git log says %v", o.Message, o.Trailers, w.Trailers)
		}
	}
	if sure == 0 {
		t.Errorf("%s: the trailers of no commit are sure; want some", ref)
	}
	t.Logf("%s: %d commits, the trailers of %d are sure", ref, len(want), sure)
}
