package land

import (
	"fmt"
	"path/filepath"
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
// serves: F15.e
func TestAReleaseThatStopsLeavesNothing(t *testing.T) {
	const url, moves = "https://github.com/o/r.git", "a release branch that moves meanwhile"
	for name, c := range map[string]struct {
		does         func(t *testing.T, c *clone)
		says, remedy string
	}{
		"no branch is checked out": {func(t *testing.T, c *clone) { mustDo(t, c.g.Checkout(mustLog(t, c.g, "main"))) },
			"fatal: ref HEAD is not a symbolic ref", "check out a branch, then se release"},
		"two release branches": {func(t *testing.T, c *clone) {
			c.elsewhere(t, "release", "e.txt")
			mustDo(t, c.g.Checkout("release"))
			put(t, c.tree, c.g, "f.txt", "f\n")
			mustDo(t, c.g.Checkout("main"))
		}, "release and origin/release each have commits that the other lacks", "git checkout release, git merge origin/release, git checkout main, then se release"},
		moves: {func(t *testing.T, c *clone) {
			was := c.at.Refs["release"]
			c.elsewhere(t, "release", "e.txt")
			now := c.at.Refs["release"]
			c.at.Refs["release"] = was
			c.x.VCS = late{Fake: c.g, before: func() error { c.at.Refs["release"] = now; return nil }}
		}, "no tag: release not pushed: release of origin moved on meanwhile", "se release"},
		"an untracked file in the way": {func(t *testing.T, c *clone) {
			c.elsewhere(t, "release", "e.txt")
			_ = c.tree.Seed("e.txt", []byte("mine\n"))
		}, "cannot check out release (", "move the untracked files that release also holds out of the way, then se release"},
		"a release branch that another folder holds": {func(_ *testing.T, c *clone) { c.x.VCS = holding{c.g, "release"} },
			"release is checked out in /w2, with changes", "commit or stash the changes there (git stash -u takes the untracked files too), then se release"},
		"two commits that are not on main": {func(t *testing.T, c *clone) {
			mustDo(t, c.g.CheckoutNew("work"))
			put(t, c.tree, c.g, "e.txt", "e\n")
			put(t, c.tree, c.g, "f.txt", "f\n")
		}, "2 commits of work are not on main, so the release would lack them", "to release without them: git checkout main, then se release"},
		// the remote has the commit already, so only the message of the tag brings it out again
		"something private in the message of the tag": {func(t *testing.T, c *clone) {
			put(t, c.tree, c.g, "se.yaml", "rule.chk-035.level: {value: warning, why: as Jane Roe said, by: person}\n")
			mustDo(t, c.g.Push("origin", "main"))
			_ = c.tree.Seed(".se/private.local", []byte("Jane Roe\n"))
		}, "the private check finds something private in ", "then se release"},
		"settings that do not read":              {func(t *testing.T, c *clone) { put(t, c.tree, c.g, "se.yaml", "release: [\n") }, "cannot read the settings of the project (", "then se release"},
		"a register of risks that does not read": {func(t *testing.T, c *clone) { put(t, c.tree, c.g, "raid/R1.md", "# Costs\n") }, "raid/R1.md has no front matter", "then se release"},
	} {
		x, tree, g, _ := releaseWorld(t)
		w := &clone{x, tree, g, g.InitBare(url)}
		mustDo(t, g.AddRemote("origin", url), g.Push("origin", "main"), g.Push("origin", "release"))
		commit(t, tree, g, "notes/a.txt", "feat: a")
		c.does(t, w)
		was, on := w.at.Refs["release"], fmt.Sprint(g.Branch())
		a, _ := release(w.x, "y\n")
		if a.Kind == cli.Done || !strings.HasPrefix(a.Note.Cause, c.says) || !strings.HasSuffix(a.Note.Remedy, c.remedy) || strings.Contains(a.Note.Cause, "Roe") {
			t.Errorf("%s: %+v", name, a)
		}
		_, half, _ := state.ReadUnderWay(tree)
		if tags, _ := g.Tags(); len(tags)+len(w.at.Tags) > 0 || (w.at.Refs["release"] != was) != (name == moves) || fmt.Sprint(g.Branch()) != on || half {
			t.Errorf("%s: tags %v and %v, the remote's release at %s; want none, and %s; on %s; a record %v", name, tags, w.at.Tags, w.at.Refs["release"], was, fmt.Sprint(g.Branch()), half)
		}
	}
}

// Whatever call fails while a release goes to its places, there or here: nothing goes out before the yes and the tag, an answer with no
// warning means that each place has all of it, and the next release brings the places what they lack. So it is with a release that brings one
// place what it did not take before.
//
// serves: F15.f
func TestPublishWithAFault(t *testing.T) {
	for _, later := range []bool{false, true} {
		faults.Each(t, func(t *testing.T, d *faults.Doors) {
			s := newShop(t, "origin#pages, ../down")
			rules, own := s.down.Rules, map[string]*files.Fake{} // each run has its own folders: some run at once
			work := func(dir string) *files.Fake {
				if own[dir] == nil {
					own[dir] = files.NewFake(rules)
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
			if later {
				s.down.Rules.Owners = nil // nobody can write there
				release(plain, "y\n")
				s.down.Rules = rules
				clear(own)
			}
			a, said := release(bad, "y\n")
			if out := s.at("dev/index.html") != "" || s.bare.Refs["pages"] != ""; out && s.bare.Tags["v0.1.0"] == "" {
				t.Errorf("%s fails: something went out with no tag: %+v", d.Last, a)
			}
			if a.Kind == cli.Done && s.bare.Tags["v0.1.0"] == "" {
				t.Errorf("%s fails, the remote has no tag, and the release ends as done: %+v", d.Last, a)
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
		}, inLand)
	}
}

// tagless is a remote that takes the branch and refuses the tag.
type tagless struct{ *vcs.Fake }

func (g tagless) Push(remote, ref string) error {
	if strings.HasPrefix(ref, "v") {
		return &sio.Refused{Msg: "remote: no tags here"}
	}
	return g.Fake.Push(remote, ref)
}

// A release whose tag the remote does not take did not go out: it does not end as done, and says how the tag gets there.
//
// serves: F15.e
func TestAReleaseWithNoTagAtTheRemoteIsNotDone(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	g.InitBare("https://github.com/o/r.git")
	mustDo(t, g.AddRemote("origin", "https://github.com/o/r.git"), g.Push("origin", "main"), g.Push("origin", "release"))
	commit(t, tree, g, "notes/a.txt", "feat: a")
	x.VCS = tagless{g}
	a, _ := release(x, "y\n")
	if a.Kind != cli.Refusal || a.Note.Cause != "the release is not out: release is pushed, and its tag v0.1.0 is only here: remote: no tags here" || a.Note.Remedy != "a person runs git push origin v0.1.0" {
		t.Errorf("%+v", a)
	}
}
