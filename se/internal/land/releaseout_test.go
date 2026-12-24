package land

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/testkit/faults"
)

// What a release sends and where to, and what it leaves when it stops: a release cannot be taken back.

// holding is a repository in which another working tree holds the branch.
type holding struct {
	*vcs.Fake
	branch string
}

func (h holding) FastForward(branch, id string) error {
	if branch == h.branch {
		return &sio.Refused{Msg: branch + " is checked out in /w2, with changes"}
	}
	return h.Fake.FastForward(branch, id)
}

// A release that stops leaves no tag, here or at the remote, and the release branch of the remote as it was. The branch of the call is
// checked out, and the answer names the way on.
//
// serves: F15.e, F16.a
func TestAReleaseThatStopsLeavesNothing(t *testing.T) {
	const url = "https://github.com/o/r.git"
	for name, c := range map[string]struct {
		does         func(t *testing.T, x *sio.IO, tree *files.Fake, g *vcs.Fake)
		says, remedy string
	}{
		"no branch is checked out": {func(t *testing.T, _ *sio.IO, _ *files.Fake, g *vcs.Fake) {
			mustDo(t, g.Checkout(mustLog(t, g, "main")))
		},
			"fatal: ref HEAD is not a symbolic ref", "check out a branch, then se release"},
		"two release branches": {func(t *testing.T, _ *sio.IO, tree *files.Fake, g *vcs.Fake) {
			elsewhere(t, tree, g, "release", "e.txt")
			mustDo(t, g.Checkout("release"))
			put(t, tree, g, "f.txt", "f\n")
			mustDo(t, g.Checkout("main"))
		}, "release and origin/release each have commits that the other lacks", "git checkout release, git merge origin/release, git checkout main, then se release"},
		"a remote that is away": {func(t *testing.T, x *sio.IO, _ *files.Fake, g *vcs.Fake) { x.VCS = away{g} },
			"cannot read release of origin (", "make it answer, then se release"},
		"a release branch that moves meanwhile": {func(t *testing.T, x *sio.IO, tree *files.Fake, g *vcs.Fake) {
			b := g.Bare(url)
			was := b.Refs["release"]
			elsewhere(t, tree, g, "release", "e.txt")
			now := b.Refs["release"]
			b.Refs["release"] = was
			x.VCS = late{Fake: g, before: func() error { b.Refs["release"] = now; return nil }}
		}, "no tag: release not pushed: release of origin moved on meanwhile", "se release"},
		"an untracked file in the way": {func(t *testing.T, _ *sio.IO, tree *files.Fake, g *vcs.Fake) {
			elsewhere(t, tree, g, "release", "e.txt")
			_ = tree.Seed("e.txt", []byte("mine\n"))
		}, "cannot check out release (", "move the untracked files that release also holds out of the way, then se release"},
		"a release branch that another folder holds": {func(_ *testing.T, x *sio.IO, _ *files.Fake, g *vcs.Fake) { x.VCS = holding{g, "release"} },
			"release is checked out in /w2, with changes", "commit or stash the changes there (git stash -u takes the untracked files too), then se release"},
		"two commits that are not on main": {func(t *testing.T, _ *sio.IO, tree *files.Fake, g *vcs.Fake) {
			mustDo(t, g.CheckoutNew("work"))
			put(t, tree, g, "e.txt", "e\n")
			put(t, tree, g, "f.txt", "f\n")
		}, "2 commits of work are not on main, so the release would lack them", "to release without them: git checkout main, then se release"},
		// the remote has the commit already, so only the message of the tag brings it out again
		"something private in the message of the tag": {func(t *testing.T, _ *sio.IO, tree *files.Fake, g *vcs.Fake) {
			put(t, tree, g, "se.yaml", "rule.chk-035.level: {value: warning, why: as Jane Roe said, by: person}\n")
			mustDo(t, g.Push("origin", "main"))
			_ = tree.Seed(".se/private.local", []byte("Jane Roe\n"))
		}, "the private check finds something private in ", "then se release"},
		"a register of risks that does not read": {func(t *testing.T, _ *sio.IO, tree *files.Fake, g *vcs.Fake) {
			put(t, tree, g, "docs/raid.md", "---\nformat: raid/99\n---\n")
		}, "", ""},
	} {
		x, tree, g, _ := releaseWorld(t)
		b := g.InitBare(url)
		mustDo(t, g.AddRemote("origin", url), g.Push("origin", "main"), g.Push("origin", "release"))
		commit(t, tree, g, "notes/a.txt", "feat: a")
		c.does(t, &x, tree, g)
		was, on := b.Refs["release"], fmt.Sprint(g.Branch())
		a, _ := release(x, "y\n")
		if a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, c.says) || !strings.HasSuffix(a.Note.Remedy, c.remedy) || strings.Contains(a.Note.Cause, "Roe") {
			t.Errorf("%s: %+v", name, a)
		}
		if name == "a release branch that moves meanwhile" {
			was = b.Refs["release"]
		}
		_, half, _ := state.ReadUnderWay(x.Files)
		if tags, _ := g.Tags(); len(tags)+len(b.Tags) > 0 || b.Refs["release"] != was || fmt.Sprint(g.Branch()) != on || half {
			t.Errorf("%s: tags %v and %v, the remote's release at %s; want none, and %s; on %s; a record %v", name, tags, b.Tags, b.Refs["release"], was, fmt.Sprint(g.Branch()), half)
		}
	}
}

// away is a repository whose remote does not answer.
type away struct{ *vcs.Fake }

func (away) Fetch(string, string) error { return errors.New("fatal: unable to access the remote") }

// The remote gets one commit on the release branch and the tag on it, which hold the main of here and what the release branch of the
// remote had from another machine. main at the remote stays. The record and the message of the tag say what the person read, and who said yes.
//
// serves: F15.e
func TestWhatTheRemoteGetsOfARelease(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	result := "PASSED"
	x = pyWorld(t, x, func(p, s string) { put(t, tree, g, p, s) }, &result)
	put(t, tree, g, "docs/raid.md", "---\nformat: raid/1\n---\n\n| id | type | entry | probability | impact | tripwire | fallback | source |\n|---|---|---|---|---|---|---|---|\n| R7 | risk | It rains | 2 | 5 | wet | f | me |\n")
	b := far(t, g)
	mustDo(t, g.Push("origin", "release"))
	elsewhere(t, tree, g, "release", "hotfix.txt")
	hotfix, main := b.Refs["release"], b.Refs["main"]
	commit(t, tree, g, "notes/a.txt", "feat: a")
	m := &messages{Fake: g}
	x.VCS = m
	a, out := release(x, "y\n")
	tip := b.Refs["release"]
	if a.Kind != cli.Done || len(a.Warnings) > 0 || a.Result != "pushed release "+tip[:6]+"; tagged v0.1.0 on release" {
		t.Fatalf("%+v\n%s", a, out)
	}
	if b.Tags["v0.1.0"] != tip || b.Refs["main"] != main || len(b.Refs) != 2 || len(b.Tags) != 1 || mustLog(t, g, "release") != tip {
		t.Errorf("the remote has %v and %v; release here is at %s", b.Refs, b.Tags, mustLog(t, g, "release"))
	}
	for _, p := range []string{"hotfix.txt", "notes/a.txt"} {
		if _, err := g.Show(tip, p); err != nil {
			t.Errorf("the release lacks %s: %v", p, err)
		}
	}
	if in, err := holds(g, tip, hotfix); !in || err != nil {
		t.Errorf("the release branch of the other machine is not in it: %v", err)
	}
	log, _ := g.Log(hotfix + ".." + tip)
	if len(log) == 0 || log[0].Message != "release 0.1.0" || !slices.Equal(log[0].Files, []string{".se/releases/0.1.0.yaml"}) {
		t.Errorf("the last commit is %+v; want the record alone", log)
	}
	rec, err := g.Show(tip, ".se/releases/0.1.0.yaml")
	for _, want := range []string{"tests: 1 run, 0 reused (passed on the same files)", "high risks: R7 It rains (P2 I5; tripwire: wet)", "yes: a person in a terminal"} {
		if err != nil || !strings.Contains(string(rec), want) || !strings.Contains(m.tags[0], want+"\n") {
			t.Errorf("no %q in the record or the tag: %v\n%s\n%s", want, err, rec, m.tags[0])
		}
	}
	if !strings.Contains(string(rec), "version: 0.1.0\nbranch: release\n") {
		t.Errorf("the record:\n%s", rec)
	}
}

// noTags is a remote that takes the branches and refuses each tag, or whose tags do not read.
type noTags struct {
	*vcs.Fake
	reads error
}

func (n noTags) Push(remote, ref string) error {
	if strings.HasPrefix(ref, "v") {
		return errors.New("remote: no tags here")
	}
	return n.Fake.Push(remote, ref)
}

func (n noTags) RemoteTags(url string) ([]sio.Tag, error) {
	ts, err := n.Fake.RemoteTags(url)
	return ts, errors.Join(err, n.reads)
}

// The branch is out and its tag is not: the answer says so, with the one command that a person runs. The next release makes no second one, and
// publishes nothing under a tag that nobody else has.
//
// serves: F15.e
func TestATagThatTheRemoteRefuses(t *testing.T) {
	for places, then := range map[string]string{"": "", "../down": ", then se release"} {
		s := newShop(t, places)
		s.x.VCS = noTags{Fake: s.git}
		a, _ := s.release("y\n")
		const by = "a person runs git push origin v0.1.0"
		if a.Kind != cli.Done || len(a.Warnings) != 1 || a.Warnings[0].Cause != "tagged v0.1.0; tag not pushed: remote: no tags here" || a.Warnings[0].Remedy != by+then || s.at("dev/index.html") != "" {
			t.Errorf("%q: %+v", places, a)
		}
		tip := s.bare.Refs["release"]
		if a, _ = s.release("y\n"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, by) || s.bare.Refs["release"] != tip || s.at("dev/index.html") != "" {
			t.Errorf("%q, again: %+v", places, a)
		}
		if places == "" {
			continue
		}
		s.x.VCS = noTags{s.git, errors.New("fatal: no route")}
		if a, _ = s.release("y\n"); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "cannot read the tags of origin (") || a.Note.Remedy != "make it answer, then se release" {
			t.Errorf("the tags do not read: %+v", a)
		}
	}
}

// Whatever call fails while a release goes to its places, there or here: nothing goes out before the yes and the tag, an answer with no
// warning means that each place has all of it, and the next release brings the places what they lack.
//
// serves: F15.f
func TestPublishWithAFault(t *testing.T) {
	faults.Each(t, func(d *faults.Doors) {
		s := newShop(t, "origin#pages, ../down")
		own := map[string]*files.Fake{} // each run has its own folders: some run at once
		work := func(dir string) *files.Fake {
			if own[dir] == nil {
				own[dir] = files.NewFake(s.down.Rules)
			}
			return own[dir]
		}
		plain := s.x
		plain.Folder = func(dir string) sio.Files {
			if filepath.ToSlash(dir) == "/w/down" {
				return s.down
			}
			return work(dir)
		}
		plain.Repository = func(dir string) sio.VersionControl { return s.git.Beside(work(dir)) }
		bad := d.Wrap(plain)
		bad.Folder = func(dir string) sio.Files { return d.Wrap(sio.IO{Files: plain.Folder(dir), VCS: s.git}).Files }
		bad.Repository = func(dir string) sio.VersionControl {
			return d.Wrap(sio.IO{Files: s.down, VCS: plain.Repository(dir)}).VCS
		}
		all := func() string {
			pages := s.bare.Refs["pages"]
			for _, p := range []string{"artifacts/v0.1.0/se.zip", "artifacts/v0.1.0/notes.md", "v0.1.0/index.html", "dev/index.html"} {
				if _, err := s.git.Show(pages, p); err != nil || s.at(p) == "" {
					return p
				}
			}
			return ""
		}
		a, said := release(bad, "y\n")
		if out := s.at("dev/index.html") != "" || s.bare.Refs["pages"] != ""; out && s.bare.Tags["v0.1.0"] == "" {
			t.Errorf("%s fails: something went out with no tag: %+v", d.Last, a)
		}
		if a.Kind == cli.Done && len(a.Warnings) == 0 && all() != "" {
			t.Errorf("%s fails, a place lacks %s, and the answer does not say it: %+v", d.Last, all(), a)
		}
		if a.Kind != cli.Done && !strings.Contains(a.Note.Cause, faults.Err.Error()) {
			t.Errorf("%s fails, and the answer does not say why: %+v\n%s", d.Last, a, said)
		}
		clear(own)
		if a, _ = release(plain, "y\n"); a.Kind != cli.Done && strings.Contains(a.Note.Remedy, "git push origin v0.1.0") { // the remote lacks the tag
			mustDo(t, s.git.Push("origin", "v0.1.0"))
			clear(own)
			a, _ = release(plain, "y\n")
		}
		if lacks := all(); lacks != "" || s.bare.Tags["v0.1.0"] == "" || len(s.bare.Tags) != 1 {
			t.Errorf("%s failed: after the next release a place lacks %q, the remote has the tags %v: %+v", d.Last, lacks, s.bare.Tags, a)
		}
	})
}
