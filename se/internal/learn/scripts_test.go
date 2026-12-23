package learn

import (
	"errors"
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
	if left := scratchFiles(tree, scratchDir); len(left) != 0 {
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
	if after, _ := x.VCS.Head("HEAD"); r.Index != "" || after.ID != before.ID || r.Line() != "no scripts in .se/scratch/" {
		t.Errorf("%+v %q", r, r.Line())
	}
}

// F54.d, F54.e: private data is removed from a script, its output and the names in the list.
func TestScriptScrubbed(t *testing.T) {
	x, tree := scripted(t, map[string]string{"a.py": "who = 'zebra corp'\nhome = '/home/pat/x'\n", "a.txt": "zebra corp\n", "zebra corp.txt": "x\n"})
	x.Home = "/home/pat"
	x.Files = homed{tree}
	r := recorded(t, x)
	for _, p := range []string{"a.py", "a.txt", "scripts.md"} {
		b, err := tree.Read("docs/scripts/work-LN-9/" + p)
		if err != nil || strings.Contains(string(b), "zebra") || strings.Contains(string(b), "/home/pat") {
			t.Errorf("%s: %q %v", p, b, err)
		}
	}
	if len(r.Held) != 1 || strings.Contains(r.Line(), "zebra") {
		t.Errorf("a file with a private name: %+v", r)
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
	if want := []Held{{"a.log", "1.4 MB, over 1 MB"}, {"a.png", "binary"}}; !slices.Equal(r.Held, want) {
		t.Errorf("held: %+v", r.Held)
	}
	list, _ := tree.Read(r.Index)
	if !strings.Contains(string(list), "- `a.png`, not committed: binary\n") {
		t.Errorf("the list:\n%s", list)
	}
	if left := scratchFiles(tree, scratchDir); !slices.Equal(left, []string{"a.log", "a.png"}) {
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
	if r := recorded(t, x); r.Commit != "" || r.Scripts[0].Name != "a-2.py" || len(scratchFiles(tree, scratchDir)) != 0 {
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
	if left := scratchFiles(tree, scratchDir); !slices.Equal(left, []string{"a.py", "a.txt"}) {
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
