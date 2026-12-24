package release

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// Nothing that SE did not write is ever deleted at a place, or written over (F15.f): a person's folder dev/ in the home folder
// stops the release, and stays.
func TestAPersonsFolderStays(t *testing.T) {
	at := fakeFolder()
	_ = at.Seed("dev/thesis/chapter.md", []byte("years of work"))
	f, err := OpenFolder("~/", at)
	if err != nil {
		t.Fatal(err)
	}
	if err := Publish(f, sample("v0.2.0")); err == nil || !strings.Contains(err.Error(), "dev/") {
		t.Errorf("published into the folder of a person: %v", err)
	}
	if got := content(t, at); got != "dev/thesis/chapter.md=years of work" {
		t.Errorf("the place has %s", got)
	}
}

// F15.f: in a folder dev/ of SE, a file that a person put there stays, and so does a page of SE that they changed; a page that they
// did not change goes when the new release does not have it. A new page never goes over a file of theirs.
func TestAForeignFileStaysInAFolderOfSE(t *testing.T) {
	at := fakeFolder()
	f, err := OpenFolder("../down", at)
	if err != nil {
		t.Fatal(err)
	}
	first := sample("v0.1.0")
	first.Dev = Files{"index.html": []byte("dev"), "gone/a.html": []byte("a"), "edited.html": []byte("b")}
	if err := Publish(f, first); err != nil {
		t.Fatal(err)
	}
	_ = at.Seed("dev/mine.txt", []byte("mine"))
	_ = at.Seed("dev/edited.html", []byte("b, and a note"))
	if err := Publish(f, sample("v0.2.0")); err != nil {
		t.Fatal(err)
	}
	got := content(t, at)
	for p, want := range map[string]bool{"dev/mine.txt=mine": true, "dev/edited.html=b, and a note": true, "dev/gone/": false, "dev/index.html=dev ": true} {
		if strings.Contains(got, p) != want {
			t.Errorf("%s: %v; the folder has %s", p, !want, got)
		}
	}
	r := sample("v0.3.0")
	r.Dev = Files{"mine.txt": []byte("a page")}
	if err := Publish(f, r); err == nil || !strings.Contains(err.Error(), "dev/mine.txt") || content(t, at) != got {
		t.Errorf("over a file of a person: %v; the folder has %s", err, content(t, at))
	}
	_ = at.Seed(ListFile, []byte("format: published/1\n")) // a list of SE with no file: nothing there is SE's
	if err := Publish(f, r); err == nil || !strings.Contains(err.Error(), "the folder ") {
		t.Errorf("with a list that names no file: %v", err)
	}
	_ = at.Seed(ListFile, []byte("my own notes"))
	if err := Publish(f, sample("v0.3.0")); err == nil || !strings.Contains(err.Error(), ListFile) {
		t.Errorf("a list that SE did not write: %v", err)
	}
}

// F15.f: a page can take the place of a folder of pages of the release before, and the other way round.
func TestAPageBecomesAFolder(t *testing.T) {
	at := fakeFolder()
	f, err := OpenFolder("../down", at)
	if err != nil {
		t.Fatal(err)
	}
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
	f, err := OpenFolder("../down", folded{at})
	if err != nil {
		t.Fatal(err)
	}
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
		git(seed, "add", "-A")
		git(seed, "commit", "-qm", "pages")
		git(seed, "push", "-q", url, "pages")
		dir := filepath.Join(top, "work")
		g := vcs.Beside(top, dir)
		b, err := OpenBranch("origin#pages", url, "pages", files.Real{Root: dir, Rules: files.Rules{Owners: files.Owners{files.Root: Owner}}, Clock: clock.Real{}}, g)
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
