package release

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/files/filerules"
	"se/internal/io/vcs"
)

// kept looks at a place that holds things of a person and no mark of SE: the release stops, names one of them, and every file stays.
// Then the person gives a folder of its own.
func kept(t *testing.T, at, own sio.Files, held string) {
	t.Helper()
	before := content(t, at)
	if err := Publish(&Folder{"~/", at}, sample("v0.2.0")); err == nil || !strings.Contains(err.Error(), "it holds "+held+", and no mark of SE") || !strings.Contains(err.Error(), MarkFile) {
		t.Errorf("published into the folder of a person: %v", err)
	}
	if _, err := at.Read(MarkFile); err == nil || content(t, at) != before {
		t.Errorf("the place has %s; want %s", content(t, at), before)
	}
	if err := Publish(&Folder{"~/down", own}, sample("v0.2.0")); err != nil || content(t, own) != whole {
		t.Errorf("a folder of its own: %v, %s", err, content(t, own))
	}
}

// Nothing of a person is ever deleted at a place, or written over (F15.f): a folder dev/ in the home folder stops the release, and stays.
func TestAPersonsFolderStays(t *testing.T) {
	at := fakeFolder()
	_ = at.Seed("dev/thesis/chapter.md", []byte("years of work"))
	kept(t, at, fakeFolder(), "dev")
}

// SE_REAL=1: the same on the disk, with a link in the folder of the person, and with a link that they put into the folder of SE: what lies
// behind it stays.
func TestRealAPersonsFolderStays(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real files: SE_REAL=1")
	}
	home := t.TempDir()
	work := filepath.Join(home, "dev", "thesis")
	if err := errors.Join(os.MkdirAll(work, 0o700), os.WriteFile(filepath.Join(work, "chapter.md"), []byte("years of work"), 0o600)); err != nil {
		t.Fatal(err)
	}
	port := func(dir string) sio.Files {
		return files.Real{Root: dir, Rules: filerules.Rules{Owners: filerules.Owners{filerules.Root: Owner}}, Clock: clock.Real{}}
	}
	down := filepath.Join(t.TempDir(), "down")
	kept(t, port(home), port(down), "dev")
	if err := os.Symlink(filepath.Join(home, "dev"), filepath.Join(down, DevPages, "mine")); err != nil {
		t.Skip("this machine makes no link: " + err.Error())
	}
	if err := Publish(&Folder{"~/down", port(down)}, sample("v0.3.0")); err != nil {
		t.Error(err)
	}
	if b, err := os.ReadFile(filepath.Join(work, "chapter.md")); err != nil || string(b) != "years of work" {
		t.Errorf("behind the link: %q %v", b, err)
	}
	if _, err := os.Lstat(filepath.Join(down, DevPages, "mine")); err == nil {
		t.Error("the link stays among the pages")
	}
}

// F15.f: in a place of SE a release makes its folders anew. It says before which of them somebody changed. A person gives a folder with
// something in it to SE with an empty mark.
func TestAChangedPageIsToldBeforeItGoes(t *testing.T) {
	at := fakeFolder()
	f := &Folder{"../down", at}
	_ = at.Seed("CNAME", []byte("pages.example.com"))
	_ = at.Seed(MarkFile, nil)
	first := sample("v0.1.0")
	first.Dev = Files{"index.html": []byte("dev"), "gone/a.html": []byte("a")}
	if err := Publish(f, first); err != nil {
		t.Fatal(err)
	}
	if changed, err := f.Takes(sample("v0.2.0")); err != nil || len(changed) > 0 {
		t.Errorf("nobody changed a page: %v %v", changed, err)
	}
	_ = at.Seed("dev/index.html", []byte("dev, and a note"))
	if changed, err := f.Takes(sample("v0.2.0")); err != nil || !slices.Equal(changed, []string{"dev/"}) {
		t.Errorf("a changed page: %v %v", changed, err)
	}
	if err := Publish(f, sample("v0.2.0")); err != nil {
		t.Fatal(err)
	}
	got := content(t, at)
	for p, want := range map[string]bool{"CNAME=pages": true, "dev/index.html=dev v": true, "dev/gone/": false, "v0.1.0/index.html=": true} {
		if strings.Contains(got, p) != want {
			t.Errorf("%s: %v; the folder has %s", p, !want, got)
		}
	}
	_ = at.Seed(MarkFile, []byte("my own notes"))
	if err := Publish(f, sample("v0.3.0")); err == nil || !strings.Contains(err.Error(), MarkFile) || content(t, at) != got {
		t.Errorf("a mark that does not read: %v", err)
	}
}

// F15.f: a page can take the place of a folder of pages of the release before, and the other way round.
func TestAPageBecomesAFolder(t *testing.T) {
	at := fakeFolder()
	f := &Folder{"../down", at}
	for _, fs := range []Files{{"guide": []byte("1")}, {"guide/a": []byte("2")}, {"guide": []byte("3")}} {
		r := sample("v0.2.0")
		r.Dev = fs
		if err := Publish(f, r); err != nil {
			t.Fatal(err)
		}
		if got := content(t, at); !strings.Contains(got, " dev/"+listed(fs)+" ") {
			t.Errorf("the folder has %s; want %s", got, listed(fs))
		}
	}
}

// folded is a folder on a disk that takes two spellings of a name for one file.
type folded struct{ sio.Files }

func (f folded) name(p string) string {
	fs, _ := Tree(f.Files, ".")
	for q := range fs {
		if strings.EqualFold(p, q) {
			return q
		}
	}
	return p
}
func (f folded) Read(p string) ([]byte, error)             { return f.Files.Read(f.name(p)) }
func (f folded) Write(p string, b []byte, by string) error { return f.Files.Write(f.name(p), b, by) }
func (f folded) Remove(p, by string) error                 { return f.Files.Remove(f.name(p), by) }

// F15.f: a page whose name changes only in its case arrives, also on a disk that ignores the case.
func TestAPageChangesTheCaseOfItsName(t *testing.T) {
	at := fakeFolder()
	f := &Folder{"../down", folded{at}}
	for _, p := range []string{"Readme.html", "readme.html"} {
		r := sample("v0.2.0")
		r.Dev = Files{p: []byte("page")}
		if err := Publish(f, r); err != nil {
			t.Fatal(err)
		}
		if got := content(t, at); !strings.Contains(got, "dev/"+p+"=page") {
			t.Errorf("%s: the folder has %s", p, got)
		}
	}
}

// SE_REAL=1: a branch whose .gitignore names a file of the release takes no release: SE stops and names the file, and never says
// that it published. The settings of the person's own Git, such as their ignore file, do not count there.
func TestRealAnIgnoredFileStopsTheRelease(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	for name, c := range map[string]struct{ file, text, want string }{
		"a pattern":    {".gitignore", "*.zip\n", "artifacts/v0.2.0/se.zip"},
		"a folder":     {".gitignore", "artifacts/\n", "artifacts/v0.2.0/"},
		"another text": {".gitattributes", "*.html text eol=lf\n", "v0.2.0/index.html"},
		"nothing":      {"README.md", "Pages\n", ""},
	} {
		top := t.TempDir()
		home := filepath.Join(top, "home")
		if err := os.MkdirAll(home, 0o700); err != nil {
			t.Fatal(err)
		}
		for p, s := range map[string]string{"ignore": "*.zip\n*.html\n", ".gitconfig": "[core]\n\tautocrlf = true\n\texcludesFile = " + filepath.ToSlash(filepath.Join(home, "ignore")) + "\n[user]\n\tname = t\n\temail = t@example.com\n"} {
			if err := os.WriteFile(filepath.Join(home, p), []byte(s), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
		url, seed := filepath.Join(top, "far.git"), filepath.Join(top, "seed")
		git := func(dir string, args ...string) string {
			t.Helper()
			cmd := exec.Command("git", args...)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("git %v: %v %s", args, err, out)
			}
			return string(out)
		}
		git(top, "init", "-q", "--bare", url)
		git(top, "init", "-q", "-b", "pages", seed)
		if err := os.WriteFile(filepath.Join(seed, c.file), []byte(c.text), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(seed, MarkFile), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		git(seed, "add", "-A")
		git(seed, "commit", "-qm", "pages")
		git(seed, "push", "-q", url, "pages")
		dir := filepath.Join(top, "work")
		g := vcs.Beside(top, dir)
		b, err := OpenBranch("origin#pages", url, "pages", files.Real{Root: dir, Rules: filerules.Rules{Owners: filerules.Owners{filerules.Root: Owner}}, Clock: clock.Real{}}, g)
		if err != nil {
			t.Fatal(err)
		}
		r := sample("v0.2.0")
		r.Pages["index.html"] = []byte("one\r\ntwo\r\n")
		err = Publish(b, r)
		_ = g.Close()
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v; want it to name %q", name, err, c.want)
		}
		held := git(top, "--git-dir", url, "ls-tree", "-r", "--name-only", "pages")
		if strings.Contains(held, "v0.2.0/") != (c.want == "") {
			t.Errorf("%s: the branch holds\n%s", name, held)
		}
		if c.want == "" && git(top, "--git-dir", url, "show", "pages:v0.2.0/index.html") != "one\r\ntwo\r\n" {
			t.Errorf("%s: the page has other line ends", name)
		}
	}
}
