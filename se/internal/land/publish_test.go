package land

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/programs"
	"se/internal/io/vcport"
	"se/internal/io/vcs"
	pub "se/internal/release"
	"se/internal/resolve"
)

// shop is a project that releases files and pages: its build writes them from src.txt. Its places are the folder ../down,
// and the branch pages of the remote origin.
type shop struct {
	x        doorset.IO
	tree     *fakefiles.Fake
	git      *vcs.Fake
	bare     *vcs.Bare
	programs *programs.Fake
	down     *fakefiles.Fake // the folder ../down
	builds   int
	broken   bool // the build ends with 1
	litter   bool // the build writes a file that Git takes
}

const shopURL = "git@github.com:o/r.git"

const shopSettings = "components: {se: {config: {sentinel: {release.build: npm run build, release.artifacts: dist, release.pages: site, release.places: "

func newShop(t *testing.T, places string) *shop {
	t.Helper()
	x, tree, g, p := releaseWorld(t)
	s := &shop{x: x, tree: tree, git: g, programs: p, down: fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: pub.Owner}})}
	tree.Rules.Local, tree.Rules.Temp = append(slices.Clone(tree.Rules.Local), "dist/", "site/", ".se/private.local"), "/tmp" // .gitignore names them
	s.x.Dir, s.x.Temp = "/w/proj", "/tmp"
	s.x.Folder = func(dir string) sio.Files {
		if d := filepath.ToSlash(dir); d == "/w/down" || d == "/w" {
			return s.down
		}
		return s.work(dir)
	}
	s.x.Repository = func(dir string) vcport.VersionControl { return g.Beside(s.work(dir)) }
	p.TeachProgram("sh", func(args []string, _ string) sio.Result {
		if !strings.HasSuffix(args[len(args)-1], "\nnpm run build") {
			t.Errorf("the build ran %q", args)
		}
		s.builds++
		if s.broken {
			return sio.Result{Exit: 1, Stderr: "no such module\n"}
		}
		src, _ := tree.Read("src.txt")
		_ = tree.Seed("dist/se.zip", append([]byte("zip of "), src...))
		_ = tree.Seed("site/index.html", append([]byte("page of "), src...))
		if s.litter {
			_ = tree.Seed("made.txt", []byte("x"))
		}
		return sio.Result{}
	})
	s.bare = g.InitBare(shopURL)
	if err := g.AddRemote("origin", shopURL); err != nil {
		t.Fatal(err)
	}
	for _, b := range []string{"main", "release"} {
		if err := g.Push("origin", b); err != nil {
			t.Fatal(err)
		}
	}
	if places != "" {
		places = shopSettings + `"` + places + "\"}}}}\n"
	}
	s.commit(t, "se.yaml", "rule.chk-035.level: warning\n"+places, "settings")
	s.commit(t, "src.txt", "one", "feat: one")
	return s
}

var folders = map[string]*fakefiles.Fake{}

// work gives the fake folder of a repository of a place, empty at each release.
func (s *shop) work(dir string) *fakefiles.Fake {
	if folders[dir] == nil {
		folders[dir] = fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: pub.Owner}, Local: resolve.BuiltinTable().Local})
	}
	return folders[dir]
}

func (s *shop) commit(t *testing.T, p, text, message string) {
	t.Helper()
	_ = s.tree.Seed(p, []byte(text))
	if _, err := s.git.Commit(message, nil, []string{p}); err != nil {
		t.Fatal(err)
	}
}

func (s *shop) release(answer string) (cli.Answer, string) {
	clear(folders)
	return release(s.x, answer)
}

// at gives a file of the folder ../down, "" for none.
func (s *shop) at(p string) string {
	b, _ := s.down.Read(p)
	return string(b)
}

// F15.f: se release with a yes sends to the places that the settings name; with a no, or for an agent, it sends nothing.
func TestReleasePublishes(t *testing.T) {
	s := newShop(t, "origin#pages, ../down")
	var out bytes.Buffer
	if a := Release(s.x, schema(), cli.Term{Out: &out}); a.Kind != cli.Done || s.builds > 0 {
		t.Fatalf("an agent: %+v, %d builds", a, s.builds)
	}
	a, said := s.release("n\n")
	if a.Kind != cli.Done || a.Result != "no push, no tag" || !strings.HasSuffix(said, "\npublishes: 1 file, pages v0.1.0 and dev, to origin#pages, ../down\nPush and tag? [y/N] ") {
		t.Fatalf("a no: %+v %q", a, said)
	}
	if s.at("dev/index.html") != "" || s.bare.Refs["pages"] != "" {
		t.Fatal("a no sent something")
	}
	a, _ = s.release("y\n")
	if a.Kind != cli.Done || len(a.Warnings) > 0 || !strings.HasSuffix(a.Result, "; tagged v0.1.0 on release; its notes: https://github.com/o/r/releases/tag/v0.1.0; published to origin#pages, ../down; "+
		"for a page of the release on GitHub a person runs gh release create v0.1.0 dist/* --verify-tag --notes-from-tag") {
		t.Fatalf("a yes: %+v", a)
	}
	for p, want := range map[string]string{"artifacts/v0.1.0/se.zip": "zip of one", "v0.1.0/index.html": "page of one", "dev/index.html": "page of one"} {
		if s.at(p) != want {
			t.Errorf("%s has %q; want %q", p, s.at(p), want)
		}
	}
	if s.bare.Refs["pages"] == "" || s.bare.Tags["v0.1.0"] == "" {
		t.Error("the remote lacks the pages or the tag")
	}
	if b, _ := s.git.Branch(); b != "main" {
		t.Errorf("the branch %s is checked out", b)
	}
}

// F15.f: the question names the folder at a place that somebody changed, before the release writes over it.
func TestTheQuestionNamesAChangedPage(t *testing.T) {
	s := newShop(t, "../down")
	if a, _ := s.release("y\n"); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	s.commit(t, "src.txt", "two", "feat: two")
	_ = s.down.Seed("dev/index.html", []byte("a note"))
	if a, said := s.release("n\n"); a.Kind != cli.Done || !strings.Contains(said, "the release writes over it: dev/ of ../down\n") || s.at("dev/index.html") != "a note" {
		t.Errorf("a no: %+v %q", a, said)
	}
	if a, _ := s.release("y\n"); a.Kind != cli.Done || s.at("dev/index.html") != "page of two" {
		t.Errorf("a yes: %+v, dev %q", a, s.at("dev/index.html"))
	}
}

// Q9.a: the notes at the place name each setting of the project that differs from its default, as the question does.
func TestNotesListTheSettings(t *testing.T) {
	s := newShop(t, "../down")
	if a, out := s.release("y\n"); a.Kind != cli.Done || !strings.Contains(out, "rule.chk-035.level = warning") {
		t.Fatalf("%+v %q", a, out)
	}
	if n := s.at("artifacts/v0.1.0/notes.md"); !strings.HasPrefix(n, "# v0.1.0\n\n") || !strings.Contains(n, "\n- project settings off default: ") || !strings.Contains(n, "; rule.chk-035.level = warning (default error)\n") {
		t.Errorf("the notes %q", n)
	}
}

// F15.f: the pages of the version in work come from the default branch, also when the release branch has something of its own;
// the files of the release are what stays in the folder of the build.
func TestTheDevPagesAreOfTheDefaultBranch(t *testing.T) {
	s := newShop(t, "../down")
	if err := s.git.Checkout("release"); err != nil {
		t.Fatal(err)
	}
	s.commit(t, "only.txt", "x", "a commit of the release branch")
	if err := s.git.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	if err := s.git.Push("origin", "release"); err != nil {
		t.Fatal(err)
	}
	if a, _ := s.release("y\n"); a.Kind != cli.Done || s.builds != 2 || s.at("dev/index.html") != "page of one" {
		t.Errorf("%+v, %d builds, dev %q", a, s.builds, s.at("dev/index.html"))
	}
}

// F15.f: what cannot go out stops the release before the question: there is no tag, and nothing is sent.
func TestReleaseStopsBeforeTheQuestion(t *testing.T) {
	for name, c := range map[string]struct {
		places, want string
		change       func(s *shop)
	}{
		"the build fails":             {"../down", "npm run build: it ended with exit 1: no such module", func(s *shop) { s.broken = true }},
		"the build leaves a file":     {"../down", "changed files that Git takes: made.txt", func(s *shop) { s.litter = true }},
		"a place in the project":      {"down", "the place down: the folder is in the project", nil},
		"a parent of the project":     {"..", "the place ..: the folder holds the project itself", func(s *shop) { s.down.Rules.Repo = "/w" }},
		"a folder dev/ of a person":   {"../down", "the place ../down: it holds dev, and no mark of SE", func(s *shop) { _ = s.down.Seed("dev/thesis.md", []byte("x")) }},
		"a remote that is not there":  {"far#pages", "the project has no such remote", nil},
		"the default branch":          {"origin#main", "the branch main holds the work of the project", nil},
		"the release branch":          {"../down, origin#release", "the branch release holds the work of the project", nil},
		"a branch with no name":       {"origin#", "the place names no branch", nil},
		"something private in a page": {"origin#pages", "the private check finds something private in 3 places", func(s *shop) { _ = s.tree.Seed(".se/private.local", []byte("of one\n")) }},
	} {
		s := newShop(t, c.places)
		s.tree.Rules.Repo = "/w/proj"
		if c.change != nil {
			c.change(s)
		}
		a, out := s.release("y\n")
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.want) || !strings.HasSuffix(a.Note.Remedy, "se release") || strings.Contains(out, "Push and tag?") {
			t.Errorf("%s: %+v %q; want %q", name, a, out, c.want)
		}
		if tags, _ := s.git.Tags(); len(tags) > 0 || s.bare.Refs["pages"] != "" || s.at("artifacts/v0.1.0/notes.md") != "" {
			t.Errorf("%s: tags %v, or something was sent", name, tags)
		}
	}
}

// F15.f: a project with no places releases as before: it builds nothing and says nothing of places.
func TestReleaseWithoutPlaces(t *testing.T) {
	s := newShop(t, "")
	a, out := s.release("y\n")
	if a.Kind != cli.Done || s.builds > 0 || strings.Contains(a.Result+out, "publish") || !strings.HasSuffix(a.Result, "; tagged v0.1.0 on release; its notes: https://github.com/o/r/releases/tag/v0.1.0") {
		t.Errorf("%+v %q, %d builds", a, out, s.builds)
	}
}

// F15.f: a place that did not take the release leaves the tag and a warning. se release again sends that version, after a yes;
// once the place has it, there is nothing to release.
func TestReleasePublishesTheLastTagAgain(t *testing.T) {
	s := newShop(t, "origin#pages, ../down")
	s.down.Rules.Owners = filerules.Owners{} // nobody can write there
	a, _ := s.release("y\n")
	if a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.HasPrefix(a.Warnings[0].Cause, "v0.1.0 is tagged; publish ../down: ") || a.Warnings[0].Remedy != "se release again" ||
		!strings.Contains(a.Result, "; published to origin#pages") {
		t.Fatalf("%+v", a)
	}
	s.down.Rules.Owners = filerules.Owners{filerules.Root: pub.Owner}
	pages := s.bare.Refs["pages"]
	if a, _ := byAgent(s.x); a.Kind != cli.Refusal || a.Note.Cause != "v0.1.0 is released, but not published to ../down" || a.Note.Remedy != "a person runs se release in a terminal" {
		t.Errorf("an agent: %+v", a)
	}
	tag := s.bare.Tags["v0.1.0"]
	delete(s.bare.Tags, "v0.1.0") // as after a push of the tag that failed
	if a, _ := s.release("y\n"); a.Kind != cli.Refusal || a.Note.Cause != "nothing published: origin does not have the tag v0.1.0" || !strings.Contains(a.Note.Remedy, "git push origin v0.1.0") || s.at("dev/index.html") != "" {
		t.Errorf("no tag at the remote: %+v", a)
	}
	s.bare.Tags["v0.1.0"] = tag
	a, out := s.release("n\n")
	if a.Kind != cli.Done || a.Result != "nothing published" || !strings.Contains(out, "v0.1.0 is released; publishes: 1 file, pages v0.1.0 and dev, to ../down\nPublish it? ") || s.at("dev/index.html") != "" {
		t.Fatalf("a no: %+v %q", a, out)
	}
	if a, _ = s.release("y\n"); a.Kind != cli.Done || a.Result != "v0.1.0 stands; published to ../down" {
		t.Fatalf("a yes: %+v", a)
	}
	if n := s.at("artifacts/v0.1.0/notes.md"); !strings.Contains(n, "\n- 0.1.0 (first release) on release") || s.at("artifacts/v0.1.0/se.zip") != "zip of one" {
		t.Errorf("the notes %q", n)
	}
	if s.bare.Refs["pages"] != pages {
		t.Error("the place that has the release got a commit")
	}
	if a, _ = s.release("y\n"); a.Kind != cli.Refusal || a.Note.Cause != "nothing to release: no commit since v0.1.0" {
		t.Errorf("at the end: %+v", a)
	}
}
