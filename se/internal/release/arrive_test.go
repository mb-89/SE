package release

import (
	"errors"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/testkit/faults"
	"se/internal/testkit/hubkit"
)

// Whatever call fails on the way to a place that has a release already, Publish says it, and the place does not say that it has the new one. A
// second try brings all of it: the page that went out of the release goes, and what a person put there stays.
//
// serves: F15.f
func TestAPlaceWithAFault(t *testing.T) {
	const url = "/far.git"
	t.Setenv("SE_REAL", "1") // each call, not the last of each kind alone: a run takes a millisecond here
	want := strings.Replace(strings.Replace(whole, "artifacts/v0.2.0/notes", "artifacts/v0.1.0/notes.md=# v0.1.0 artifacts/v0.1.0/se.zip=zip v0.1.0 artifacts/v0.2.0/notes", 1),
		" v0.2.0/a", " mine.txt=mine v0.1.0/a/b.html=b v0.1.0/index.html=pages v0.1.0 v0.2.0/a", 1)
	first := sample("v0.1.0")
	first.Dev = Files{"index.html": []byte("the dev before"), "gone/a.html": []byte("a")}
	for _, branch := range []bool{false, true} {
		faults.Each(t, func(t *testing.T, d *faults.Doors) {
			at := fakeFolder()
			g, bare := far(t, url)
			open := func(wrap func(doorset.IO) doorset.IO) (Target, error) {
				if !branch {
					return &Folder{Place: "../down", At: wrap(doorset.IO{Files: at, VCS: g}).Files}, nil
				}
				tree := fakeFolder()
				x := wrap(doorset.IO{Files: tree, VCS: g.Beside(tree)})
				return OpenBranch("origin#pages", url, "pages", x.Files, x.VCS)
			}
			plain := func(x doorset.IO) doorset.IO { return x }
			holds := func() string {
				if !branch {
					return content(t, at)
				}
				return reads(t, g, url)
			}
			try := func(wrap func(doorset.IO) doorset.IO, r Release) error {
				p, err := open(wrap)
				if err != nil {
					return err
				}
				return Publish(p, r)
			}
			if err := try(plain, first); err != nil {
				t.Fatal(err)
			}
			if branch { // a person's file on the branch
				mustDo(t, g.Fetch("origin", "pages"), g.Checkout(bare.Refs["pages"]))
				_ = g.Tree.Seed("mine.txt", []byte("mine"))
				id, err := g.Commit("mine", nil, []string{"mine.txt"})
				mustDo(t, err, g.Push("origin", id+":refs/heads/pages"))
			} else {
				_ = at.Seed("mine.txt", []byte("mine"))
			}
			err := try(d.Wrap, sample("v0.2.0"))
			if err != nil && !strings.Contains(err.Error(), faults.Err.Error()) {
				t.Errorf("branch %v, %s fails, and the error does not say it: %v", branch, d.Last, err)
			}
			if got := holds(); err == nil && got != want {
				t.Errorf("branch %v, %s fails, and Publish does not say it; the place has\n%s\nwant\n%s", branch, d.Last, got, want)
			}
			p, no := open(plain)
			mustDo(t, no)
			if there, no := p.Has("v0.2.0"); no != nil || there != (holds() == want) { // the notes come last: a place that has them has all
				t.Errorf("branch %v, after %s: has %v %v, and it holds %s", branch, d.Last, there, no, holds())
			}
			if err := try(plain, sample("v0.2.0")); err != nil || holds() != want {
				t.Errorf("branch %v, the try after %s: %v; the place has\n%s\nwant\n%s", branch, d.Last, err, holds(), want)
			}
		})
	}
}

func mustDo(t *testing.T, errs ...error) {
	t.Helper()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
}

// strange is the Git of a branch that changes a text, or of a remote whose answer is lost.
type strange struct {
	*vcs.Fake
	changes string
	lost    bool
	refuses string // what the remote says
	unread  *int   // the read of the remote branch that fails: 1 for the next one
}

func (s strange) Show(ref, p string) ([]byte, error) {
	b, err := s.Fake.Show(ref, p)
	if p == s.changes {
		b = append(b, '\n')
	}
	return b, err
}

func (s strange) Tip(ref string) (string, error) {
	if s.unread != nil && strings.HasPrefix(ref, "refs/remotes/") {
		if *s.unread--; *s.unread == 0 {
			return "", errors.New("the disk is gone")
		}
	}
	return s.Fake.Tip(ref)
}

func (s strange) Push(remote, ref string) error {
	if err := s.Fake.Push(remote, ref); err != nil || !s.lost {
		return err
	}
	return errors.New("the remote end hung up unexpectedly")
}

// A branch that leaves out a file of the release, or changes its text, gets nothing: Takes says it before the person is asked, and names the file. A push
// whose answer is lost is a push, and one that the remote refuses is told in its words.
//
// serves: F15.f
func TestABranchThatDoesNotKeepTheFiles(t *testing.T) {
	const url, zip = "/far.git", "artifacts/v0.2.0/se.zip"
	for want, c := range map[string]struct {
		local []string
		git   strange
	}{
		"Git leaves out or changes " + zip + "; take the line that does it out of .gitignore":    {[]string{zip}, strange{}},
		"Git leaves out or changes dev/index.html; take the line that does it out of .gitignore": {nil, strange{changes: "dev/index.html"}},
		"":                                {nil, strange{lost: true}},
		"remote: the branch is protected": {nil, strange{refuses: "the branch is protected"}},
	} {
		g, bare := far(t, url, "a.html", MarkFile)
		was := bare.Refs["pages"]
		tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: Owner}, Local: c.local})
		c.git.Fake = g.Beside(tree)
		b, err := OpenBranch("origin#pages", url, "pages", tree, c.git)
		mustDo(t, err)
		if _, err := b.Takes(sample("v0.2.0")); (err == nil) != (want == "" || c.git.refuses != "") || err != nil && !strings.HasPrefix(err.Error(), want) {
			t.Errorf("before the question: %v; want %q", err, want)
		}
		if bare.Refs["pages"] != was {
			t.Errorf("%q: the look at the branch pushed something", want)
		}
		if c.git.refuses != "" {
			bare.Refuse(c.git.refuses)
		}
		if err := Publish(b, sample("v0.2.0")); (err == nil) != (want == "") || err != nil && !strings.HasPrefix(err.Error(), want) || (bare.Refs["pages"] == was) != (want != "") {
			t.Errorf("%q: %v; the branch moved: %v", want, err, bare.Refs["pages"] != was)
		}
	}
}

// A merge that cannot be made says why, to the caller and in release/status, and the release branch stays.
//
// serves: F15.a
func TestAMergeThatFailsSaysWhy(t *testing.T) {
	for want, c := range map[errid.ID]struct {
		does  func(g *vcs.Fake) error
		cause string
	}{
		errid.VcDefaultNone:      {func(g *vcs.Fake) error { g.DropRef("main"); return nil }, "no default branch: "},
		errid.ReleaseMergeFailed: {func(g *vcs.Fake) error { return g.CheckoutNew("release") }, "the merge of main into release failed: fatal: release is checked out"},
	} {
		g, _ := repo(t)
		h := hubkit.New(t, Instance)
		mustDo(t, c.does(g))
		var r *msg.Refusal
		if err := Run(h.Port(), g); !errors.As(err, &r) || r.ID != want || !strings.HasPrefix(r.Cause, c.cause) || !strings.Contains(r.Remedy, "se release") {
			t.Errorf("%s: %+v", want, r)
		}
		v := status(t, h)
		if fails, _ := v["fails"].([]any); len(fails) != 1 || !strings.HasPrefix(fails[0].(string), c.cause) || v["phase"] != nil {
			t.Errorf("%s: release/status %v", want, v)
		}
	}
}

// The branch is read before a push and after one that was refused. A read that fails is told as itself: it is no branch that is not there.
//
// serves: F15.f
func TestABranchThatCannotBeRead(t *testing.T) {
	const url = "/far.git"
	for _, at := range []int{1, 2} {
		g, bare := far(t, url, "a.html", MarkFile)
		tree, unread := fakeFolder(), 0
		b, err := OpenBranch("origin#pages", url, "pages", tree, strange{Fake: g.Beside(tree), unread: &unread})
		mustDo(t, err)
		bare.Refuse("the branch is protected")
		unread = at
		if err := b.Send(sample("v0.2.0")); err == nil || !strings.Contains(err.Error(), "the disk is gone") {
			t.Errorf("the read %d fails: %v", at, err)
		}
	}
}
