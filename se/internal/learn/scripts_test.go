package learn

import (
	"errors"
	"path"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// scripted gives a project on the branch work/LN-9 with the files of the scratch folder.
func scripted(t *testing.T, scratch map[string]string) (sio.IO, *files.Fake) {
	t.Helper()
	x, tree := project()
	_ = tree.Seed("a.md", []byte("a\n"))
	if _, err := x.VCS.Commit("start", nil, []string{"a.md"}); err != nil {
		t.Fatal(err)
	}
	if err := x.VCS.CheckoutNew("work/LN-9"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, scratch)
	return x, tree
}

func put(t *testing.T, tree *files.Fake, scratch map[string]string) {
	t.Helper()
	for p, s := range scratch {
		if err := tree.Seed(".se/scratch/"+p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
}

func recorded(t *testing.T, x sio.IO) Record {
	t.Helper()
	r, err := RecordScripts(x)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// F54.e: a script is committed with its output and the list in one commit, and leaves the scratch folder. No other work is
// in that commit.
func TestScriptCommittedAndNamed(t *testing.T) {
	x, tree := scripted(t, map[string]string{"count.py": "print(1)\n", "count.txt": "1\n", "count.more.py": "print(2)\n",
		"count.more.json": "2\n", "notes.txt": "n\n", "sub/run.sh": "ls\n", "__pycache__/count.pyc": "x", ".venv/a.py": "x",
		"clone/.git/HEAD": "x", "clone/b.py": "x"})
	_ = tree.Seed("open.md", []byte("open work\n"))
	r := recorded(t, x)
	want := []Script{{"count.more.py", []string{"count.more.json"}}, {"count.py", []string{"count.txt"}}, {"sub/run.sh", nil}}
	if !slices.EqualFunc(r.Scripts, want, func(a, b Script) bool { return a.Name == b.Name && slices.Equal(a.Outputs, b.Outputs) }) ||
		!slices.Equal(r.Other, []string{"notes.txt"}) || len(r.Held) != 0 {
		t.Errorf("%+v", r)
	}
	const dir = "docs/scripts/work-LN-9/"
	c, _ := x.VCS.Head("HEAD")
	all, _ := x.VCS.Files("HEAD")
	if want := []string{"a.md", dir + "count.more.json", dir + "count.more.py", dir + "count.py", dir + "count.txt", dir + "notes.txt",
		dir + "scripts.md", dir + "sub/run.sh"}; !slices.Equal(all, want) || c.ID != r.Commit {
		t.Errorf("committed: %v", all)
	}
	list, _ := tree.Read(r.Index)
	for _, want := range []string{"---\nformat: scripts/1\n---\n", "- `count.py`, output: `count.txt`\n", "- `sub/run.sh`\n", "- `notes.txt`, no script\n"} {
		if !strings.Contains(string(list), want) {
			t.Errorf("no %q in the list:\n%s", want, list)
		}
	}
	if left, _ := scratchFiles(tree, scratchDir); len(left) != 0 {
		t.Errorf("left in the scratch folder: %v", left)
	}
	if _, err := tree.Read(".se/scratch/clone/b.py"); err != nil { // another repository keeps its own files
		t.Error("a file of a repository in the scratch folder is gone")
	}
}

// With no file in the scratch folder nothing is written.
func TestNoScratchNoRecord(t *testing.T) {
	x, _ := scripted(t, nil)
	before, _ := x.VCS.Head("HEAD")
	r := recorded(t, x)
	if after, _ := x.VCS.Head("HEAD"); r.Index != "" || after.ID != before.ID || r.Line() != "" {
		t.Errorf("%+v %q", r, r.Line())
	}
}

// F54.d, F54.e: a file with a secret or other private data, in each form that the private check knows, is not committed; no
// commit and no list names it, and neither does its output. The other files are.
func TestPrivateScriptStays(t *testing.T) {
	forms := map[string]string{
		"token": "t = '" + "ghp_" + "a1B2c3D4e5F6g7H8i9J0k1L2m3N4o5P6q7R8" + "'\n",
		"flag":  "run --password " + "Tr0ub4dor" + "\n",
		"login": "curl https://pat:" + "Tr0ub4dor" + "@example.org\n",
		"key":   "-----BEGIN " + "PRIVATE KEY-----\nabc\n",
		"mail":  "to = 'pat.smith" + "@corp-mail.com'\n",
		"home":  "open('/home/" + "pat/data.csv')\n",
		"term":  "who = 'zebra corp'\n",
	}
	scratch := map[string]string{"fine.py": "print(1)\n", "zebra corp.txt": "x\n"}
	for n, s := range forms {
		scratch[n+".py"], scratch[n+".txt"] = "import os\n"+s, "output of "+n+"\n"
	}
	x, tree := scripted(t, scratch)
	x.Home, x.Files = "/home/pat", homed{tree}
	r := recorded(t, x)
	all, _ := x.VCS.Files("HEAD")
	if want := []string{"a.md", "docs/scripts/work-LN-9/fine.py", "docs/scripts/work-LN-9/scripts.md"}; !slices.Equal(all, want) {
		t.Errorf("committed: %v", all)
	}
	list, _ := tree.Read(r.Index)
	c, _ := x.VCS.Head("HEAD")
	for n := range forms {
		i := slices.IndexFunc(r.Held, func(h Held) bool { return h.File == n+".py" })
		if i < 0 || !r.Held[i].Private || !strings.HasPrefix(r.Held[i].Why, "line 2 holds a ") {
			t.Errorf("%s: %+v", n, r.Held)
		}
		if strings.Contains(string(list)+c.Message, n+".") {
			t.Errorf("%s is named in public:\n%s", n, list)
		}
	}
	if left, _ := scratchFiles(tree, scratchDir); len(left) != 2*len(forms)+1 {
		t.Errorf("left: %v", left)
	}
	put(t, tree, map[string]string{"term.py": "who = 'somebody'\n"}) // repaired: the next push takes it, with its output
	if r := recorded(t, x); len(r.Scripts) != 1 || !slices.Equal(r.Scripts[0].Outputs, []string{"term.txt"}) {
		t.Errorf("repaired: %+v", r)
	}
}

// With private files alone nothing is written into the project.
func TestOnlyPrivateScripts(t *testing.T) {
	x, tree := scripted(t, map[string]string{"a.py": "open('/home/" + "pat/data.csv')\n"})
	if r := recorded(t, x); r.Commit != "" || r.Line() != "" || len(r.Held) != 1 {
		t.Errorf("%+v", r)
	}
	if _, err := tree.List("docs/scripts"); err == nil {
		t.Error("a list of nothing")
	}
}

// homed gives the private list of the person, which lies outside the repository.
type homed struct{ *files.Fake }

func (h homed) Read(p string) ([]byte, error) {
	if p == "/home/pat/.se/private.local" {
		return []byte("zebra corp\n"), nil
	}
	return h.Fake.Read(p)
}

// A binary file and a file over 1 MB stay on the machine. The list names them once, however often the record is made.
func TestHeldFiles(t *testing.T) {
	x, tree := scripted(t, map[string]string{"a.py": "a\n", "a.png": "\x89PNG\x00", "a.log": strings.Repeat("x", 1<<20+400<<10)})
	r := recorded(t, x)
	if want := []Held{{File: "a.log", Why: "1.4 MB, over 1 MB"}, {File: "a.png", Why: "binary"}}; !slices.Equal(r.Held, want) {
		t.Errorf("held: %+v", r.Held)
	}
	list, _ := tree.Read(r.Index)
	if !strings.Contains(string(list), "- `a.png`, not committed: binary\n") {
		t.Errorf("the list:\n%s", list)
	}
	if left, _ := scratchFiles(tree, scratchDir); !slices.Equal(left, []string{"a.log", "a.png"}) {
		t.Errorf("left: %v", left)
	}
	again := recorded(t, x)
	if same, _ := tree.Read(r.Index); again.Commit != "" || string(same) != string(list) {
		t.Errorf("again: %+v\n%s", again, same)
	}
}

// A name that is taken by other bytes gets a number, and the output goes with its script. The same bytes add nothing.
func TestRecordAgainKeepsBoth(t *testing.T) {
	x, tree := scripted(t, map[string]string{"a.py": "1\n", "a.txt": "one\n"})
	recorded(t, x)
	put(t, tree, map[string]string{"a.py": "2\n", "a.txt": "two\n"})
	if r := recorded(t, x); len(r.Scripts) != 1 || r.Scripts[0].Name != "a-2.py" || !slices.Equal(r.Scripts[0].Outputs, []string{"a-2.txt"}) {
		t.Errorf("%+v", r)
	}
	for p, want := range map[string]string{"a.py": "1\n", "a.txt": "one\n", "a-2.py": "2\n", "a-2.txt": "two\n"} {
		if b, _ := tree.Read("docs/scripts/work-LN-9/" + p); string(b) != want {
			t.Errorf("%s: %q", p, b)
		}
	}
	put(t, tree, map[string]string{"a.py": "2\n", "a.txt": "two\n"})
	if r := recorded(t, x); r.Commit != "" || r.Scripts[0].Name != "a-2.py" {
		t.Errorf("the same again: %+v", r)
	}
}

// noCommit is a Git that commits nothing.
type noCommit struct{ *vcs.Fake }

func (noCommit) Commit(string, sio.Trailers, []string) (string, error) {
	return "", errors.New("no identity")
}

// F54.e: a commit that fails leaves every file in the scratch folder.
func TestFailedCommitKeepsScratch(t *testing.T) {
	x, tree := scripted(t, map[string]string{"a.py": "1\n", "a.txt": "one\n"})
	g := x.VCS.(*vcs.Fake)
	x.VCS = noCommit{g}
	if _, err := RecordScripts(x); err == nil {
		t.Fatal("no error")
	}
	if left, _ := scratchFiles(tree, scratchDir); !slices.Equal(left, []string{"a.py", "a.txt"}) {
		t.Errorf("left: %v", left)
	}
	x.VCS = g // the next one goes on where it stopped
	if r := recorded(t, x); r.Commit == "" || r.Scripts[0].Name != "a.py" {
		t.Errorf("then: %+v", r)
	}
}

// F54.e: the answer holds the line for the field report. On the default branch the owner is the day.
func TestAnswerGivesTheReportLine(t *testing.T) {
	x, tree := scripted(t, map[string]string{"a.py": "1\n", "b.sh": "ls\n", "b.bin": "\x00"})
	if got, want := recorded(t, x).Line(), "Scripts: `docs/scripts/work-LN-9/scripts.md` (2 scripts, 1 file stays on this machine)"; got != want {
		t.Errorf("%q; want %q", got, want)
	}
	if err := x.VCS.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, map[string]string{"c.py": "1\n"})
	if r := recorded(t, x); r.Index != "docs/scripts/2026-12-09/scripts.md" {
		t.Errorf("on the default branch: %s", r.Index)
	}
}

// linked is a disk with links from a path to another one, which List, Read and Remove follow, as a disk does.
type linked struct {
	*files.Fake
	to map[string]string
}

func (l linked) Linked(p string) bool { return l.to[p] != "" }

func (l linked) real(p string) string {
	for from, to := range l.to {
		if rest, ok := strings.CutPrefix(p, from); ok && (rest == "" || rest[0] == '/') {
			return to + rest
		}
	}
	return p
}

func (l linked) List(dir string) ([]string, error) {
	names, err := l.Fake.List(l.real(dir))
	for from := range l.to {
		if path.Dir(from) == path.Clean(dir) {
			names = append(names, path.Base(from))
		}
	}
	return names, err
}

func (l linked) Read(p string) ([]byte, error) { return l.Fake.Read(l.real(p)) }

func (l linked) Remove(p, by string) error {
	if q := l.real(p); q != p {
		l.Fake.Delete(q)
		return nil
	}
	return l.Fake.Remove(p, by)
}

// F54.e: what lies behind a link in the scratch folder is not of it: SE commits none of it and removes none of it.
func TestScratchFollowsNoLink(t *testing.T) {
	x, tree := scripted(t, map[string]string{"a.py": "1\n"})
	for p, s := range map[string]string{"data/m.txt": "measured\n", "notes.txt": "mine\n"} {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	x.Files = linked{tree, map[string]string{".se/scratch/in": "data", ".se/scratch/notes.txt": "notes.txt"}}
	r := recorded(t, x)
	if len(r.Scripts) != 1 || len(r.Other) != 0 || len(r.Held) != 2 || !r.Held[0].Link || r.Held[0].File != "in" || r.Held[1].File != "notes.txt" {
		t.Errorf("%+v", r)
	}
	if b, _ := tree.Read(r.Index); strings.Contains(string(b), "notes.txt") {
		t.Errorf("the committed list names a link of this machine: %s", b)
	}
	for p, s := range map[string]string{"data/m.txt": "measured\n", "notes.txt": "mine\n"} {
		if b, err := tree.Read(p); err != nil || string(b) != s {
			t.Errorf("%s: %q %v", p, b, err)
		}
	}
}

// ignoring is a repository whose .gitignore names what ends so.
type ignoring struct {
	*vcs.Fake
	ends string
}

func (g ignoring) Uncommitted() ([]string, []string, error) {
	untracked, changed, err := g.Fake.Uncommitted()
	return slices.DeleteFunc(untracked, func(p string) bool { return strings.HasSuffix(p, g.ends) }), changed, err
}

// F54.e: a file that Git ignores is in no commit, so it stays in the scratch folder, and the list says that it is not committed.
func TestIgnoredFileStays(t *testing.T) {
	x, tree := scripted(t, map[string]string{"count.py": "1\n", "count.log": "one\n"})
	x.VCS = ignoring{x.VCS.(*vcs.Fake), ".log"}
	for range 2 {
		r := recorded(t, x)
		if left, _ := scratchFiles(tree, scratchDir); !slices.Equal(left, []string{"count.log"}) || len(r.Held) != 1 || r.Held[0].Why != "Git ignores it" {
			t.Errorf("left %v of %+v", left, r)
		}
	}
	b, _ := tree.Read("docs/scripts/work-LN-9/scripts.md")
	if s := string(b); strings.Contains(s, ", output:") || strings.Count(s, "- `count.log`, not committed: Git ignores it\n") != 1 || !strings.Contains(s, "- `count.py`\n") {
		t.Errorf("the list: %s", s)
	}
	if _, err := tree.Read("docs/scripts/work-LN-9/count.log"); err == nil {
		t.Error("a copy that no commit has is left")
	}
}

// The list of the scripts is a page that a person can write in: a new entry stands on a line of its own, and all else stays.
func TestTheListKeepsTheTextOfAPerson(t *testing.T) {
	const index = "docs/scripts/work-LN-9/scripts.md"
	for old, want := range map[string]string{
		"# Mine\n\nNo end of line":   "# Mine\n\nNo end of line\n- `a.sh`\n",
		"# Mine\r\n\r\n- `b.sh`\r\n": "# Mine\r\n\r\n- `b.sh`\r\n- `a.sh`\r\n",
		"- `a.sh`\r\nMine.\r\n":      "- `a.sh`\r\nMine.\r\n",
	} {
		x, tree := scripted(t, map[string]string{"a.sh": "ls\n"})
		_ = tree.Seed(index, []byte(old))
		recorded(t, x)
		if b, _ := tree.Read(index); string(b) != want {
			t.Errorf("%q gives %q; want %q", old, b, want)
		}
	}
}

// F54.e: the scratch folder, or the folder that holds it, can itself be a link; then nothing in it is of this project.
func TestScratchThatIsALink(t *testing.T) {
	for _, link := range []string{".se/scratch", ".se"} {
		x, tree := scripted(t, nil)
		for _, p := range []string{"data/a.py", "data/scratch/a.py"} {
			if err := tree.Seed(p, []byte("1\n")); err != nil {
				t.Fatal(err)
			}
		}
		x.Files = linked{tree, map[string]string{link: "data"}}
		if r := recorded(t, x); r.Commit != "" || len(r.Held) != 1 || !r.Held[0].Link {
			t.Errorf("%s: %+v", link, r)
		}
		for _, p := range []string{"data/a.py", "data/scratch/a.py"} {
			if _, err := tree.Read(p); err != nil {
				t.Errorf("%s: %s is gone", link, p)
			}
		}
	}
}

// meanwhile is a repository where something happens at the commit; other is what Git keeps of each file, "" for its bytes.
type meanwhile struct {
	*vcs.Fake
	at    func()
	other string
}

func (g meanwhile) Commit(message string, ts sio.Trailers, paths []string) (string, error) {
	id, err := g.Fake.Commit(message, ts, paths)
	g.at()
	return id, err
}

func (g meanwhile) Show(ref, p string) ([]byte, error) {
	if g.other != "" {
		return []byte(g.other), nil
	}
	return g.Fake.Show(ref, p)
}

// F54.e: a file leaves the scratch folder only when a commit holds the bytes that it has now.
func TestOnlyWhatACommitHoldsLeavesTheScratch(t *testing.T) {
	x, tree := scripted(t, map[string]string{"a.py": "1\n", "b.py": "2\n"})
	git := x.VCS.(*vcs.Fake)
	x.VCS = meanwhile{Fake: git, at: func() { put(t, tree, map[string]string{"a.py": "3\n"}) }}
	r := recorded(t, x)
	left, _ := scratchFiles(tree, scratchDir)
	if b, _ := tree.Read(".se/scratch/a.py"); string(b) != "3\n" || !slices.Equal(left, []string{"a.py"}) || len(r.Held) != 1 || r.Held[0].File != "a.py" {
		t.Errorf("a file that changed at the commit: left %v, %q, %+v", left, b, r)
	}
	x.VCS = meanwhile{Fake: git, at: func() {}, other: "else"}
	recorded(t, x)
	if _, err := tree.Read(".se/scratch/a.py"); err != nil {
		t.Error("a file is gone, and the commit has other bytes")
	}
	x.VCS = git
	recorded(t, x)
	if left, _ := scratchFiles(tree, scratchDir); len(left) != 0 {
		t.Errorf("left %v", left)
	}
	for p, s := range map[string]string{"a.py": "1\n", "a-2.py": "3\n", "b.py": "2\n"} {
		if b, err := git.Show("HEAD", "docs/scripts/work-LN-9/"+p); err != nil || string(b) != s {
			t.Errorf("%s: %q %v", p, b, err)
		}
	}
}
