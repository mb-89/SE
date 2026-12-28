package state

import (
	"errors"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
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
func TestNewAsksForTheIdentityFirst(t *testing.T) {
	fs := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	x := sio.IO{Files: fs, VCS: vcs.NewFake(fs), Identity: nobody{}}
	a := New(x, []string{"p"})
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "git config --global user.name") {
		t.Fatalf("%+v; want a refusal with the commands that set the identity", a)
	}
	if len(fs.Snapshot()) != 0 || InRepo(x.VCS) {
		t.Errorf("a refused se new wrote %v", fs.Snapshot())
	}
}

// nobody is a Git with no identity.
type nobody struct{}

func (nobody) Identity() (string, string, error) { return "", "", nil }
func (nobody) SetIdentity(string, string) error  { return nil }

func TestNewWithNoGitIdentity(t *testing.T) {
	fs := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	x := sio.IO{Files: fs, VCS: identityUnknown{vcs.NewFake(fs)}}
	a := New(x, []string{"p"})
	var out, errs strings.Builder
	a.Write("se new p", &out, &errs)
	want := "se: critical: vc-007: cannot commit the files of p (Author identity unknown); remedy: " + cli.IdentityRemedy + "; then commit se.yaml, .gitignore\n"
	if a.Kind != cli.Critical || errs.String() != want {
		t.Fatalf("%q\nwant %q", errs.String(), want)
	}
}

// se new in a repository makes a repository inside it: the answer says that this one does not hold its files.
func TestNewInsideARepository(t *testing.T) {
	x, tree, _ := project(t, "work")
	tree.Delete("se.yaml") // a repository that is no SE project
	if a := New(x, []string{"demo"}); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "demo is a repository inside this one") {
		t.Errorf("%+v", a)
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

// In a repository of somebody else se state names no next step: it would steer the agent away from the project's own
// rules (F13). An empty folder is a place for a new project: there the first step shows.
func TestStateInSomebodyElsesProject(t *testing.T) {
	x, tree, _ := project(t, "work")
	tree.Delete("se.yaml")
	if a := State(x, nil, nil); a.Kind != cli.Done || !strings.HasPrefix(a.Result, msg.NoMarker) || strings.Contains(a.Result, "next: ") {
		t.Errorf("%+v", a)
	}
	empty := files.NewFake(files.Rules{})
	g := vcs.NewFake(empty)
	g.Init("main")
	if a := State(sio.IO{Files: empty, VCS: g}, nil, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "next: 1.0 ") {
		t.Errorf("an empty folder: %+v", a)
	}
}

// A clone can stand in a folder of any name: the project has the name of its repository on the remote, whatever form the address has.
func TestNewTakesTheNameOfTheRemote(t *testing.T) {
	for url, want := range map[string]string{
		"https://github.com/kim/pump.git": "pump", "git@github.com:kim/pump.git": "pump", "git@host:pump": "pump", "https://host/kim/pump/": "pump",
		`C:\repos\pump.git`: "pump", "/srv/git/late.fees.git": "late.fees", "": "c", "/srv/.git": "c",
	} {
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
		g := vcs.NewFake(tree)
		_ = g.Init("main")
		if url != "" {
			_ = g.AddRemote("mine", "/other/name.git")
			_ = g.AddRemote("origin", url)
		}
		if a := New(sio.IO{Files: tree, VCS: g, Dir: "/w/c", Env: map[string]string{}}, nil); a.Kind != cli.Done {
			t.Errorf("%q: %+v", url, a)
		}
		if b, _ := tree.Read("se.yaml"); !strings.Contains(string(b), "  name: "+want+"\n") {
			t.Errorf("%q: %s; want the name %s", url, b, want)
		}
	}
}
