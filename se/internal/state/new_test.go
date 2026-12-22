package state

import (
	"errors"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// identityUnknown is git as it is on a host whose Git has no identity: a commit fails with git's own text.
type identityUnknown struct{ *vcs.Fake }

const identityText = "Author identity unknown\n\n*** Please tell me who you are.\n\nRun\n\n" +
	"  git config --global user.email \"you@example.com\"\n  git config --global user.name \"Your Name\"\n\n" +
	"to set your account's default identity.\nOmit --global to set the identity only in this repository.\n\n" +
	"fatal: unable to auto-detect email address (root@host.(none))"

func (g identityUnknown) New(dir string) (sio.VersionControl, error) {
	n, err := g.Fake.New(dir)
	if err != nil {
		return nil, err
	}
	return identityUnknown{n.(*vcs.Fake)}, nil
}

func (identityUnknown) Commit(string, sio.Trailers, []string) (string, error) {
	return "", errors.New(identityText)
}

// CR-13 #845: on a host whose Git has no identity, se new fails at its first commit with a whole line: the cause
// closes its parenthesis and the remedy is complete. Asking for the identity is CR-13 #844, not built here.
func TestNewWithNoGitIdentity(t *testing.T) {
	fs := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	x := sio.IO{Files: fs, VCS: identityUnknown{vcs.NewFake(fs)}}
	a := New(x, []string{"p"})
	var out, errs strings.Builder
	a.Write("se new p", &out, &errs)
	want := "se: critical: cannot commit in p (Author identity unknown); remedy: " + cli.IdentityRemedy + "; then commit se.yaml, .gitignore in p\n"
	if a.Kind != cli.Critical || errs.String() != want {
		t.Fatalf("%q\nwant %q", errs.String(), want)
	}
}

// se new in a repository makes a repository inside it: the answer says that this one does not hold its files.
func TestNewInsideARepository(t *testing.T) {
	x, _, _ := project(t, "work")
	if a := New(x, []string{"demo"}); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "demo is a repository inside this one") {
		t.Errorf("%+v", a)
	}
}

// se new in a repository with commits notes the last one: the files that it holds are older than SE. A new project, and a
// repository with no commit, has none.
func TestNewNotesTheCommitBeforeSE(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("runme:\n  x: 1\n"))
	head, err := g.Head("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	a := New(x, nil)
	b, _ := tree.Read("se.yaml")
	if a.Kind != cli.Done || !strings.Contains(a.Result, BeforeKey) || !strings.Contains(string(b), "before: "+head.ID+"\n") {
		t.Errorf("%+v, se.yaml:\n%s\nwant the commit %s", a, b, head.ID)
	}
	if a := New(x, nil); strings.Contains(a.Result, BeforeKey) {
		t.Errorf("a second se new: %+v; want nothing about the commit", a)
	}
	fs := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	n := vcs.NewFake(fs)
	n.Init("main")
	a = New(sio.IO{Files: fs, VCS: n}, nil)
	if b, _ := fs.Read("se.yaml"); a.Kind != cli.Done || strings.Contains(string(b), "before") {
		t.Errorf("no commit yet: %+v, se.yaml:\n%s", a, b)
	}
}

// A .gitignore with Windows line ends has the lines of SE too: a second se new adds nothing.
func TestNewReadsWindowsLineEnds(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = New(x, nil)
	b, _ := tree.Read(".gitignore")
	_ = tree.Seed(".gitignore", []byte(strings.ReplaceAll(string(b), "\n", "\r\n")))
	if a := New(x, nil); strings.Contains(a.Result, "wrote") {
		t.Errorf("%+v; want nothing written", a)
	}
}

// se state in a project of no SE says so, as se next does: it has no steps to tell.
func TestStateInAForeignProject(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("runme:\n  x: 1\n"))
	if a := State(x, nil, nil); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "foreign project: ") {
		t.Errorf("%+v", a)
	}
}
