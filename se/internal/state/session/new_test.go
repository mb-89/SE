package session

import (
	"errors"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/state"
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
	if len(fs.Snapshot()) != 0 || state.InRepo(x.VCS) {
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

// F4: a sentence after se new says what the person wants, and is no name. In an empty folder the project has the name of the folder, and
// the sentence is kept as its goal; elsewhere SE asks for a short name and keeps nothing.
//
// serves: F4
func TestASentenceIsTheGoalAndNoName(t *testing.T) {
	const goal = "I want a small tool that prints how long my tea needs"
	fs := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/tide"})
	g := vcs.NewFake(fs)
	x := sio.IO{Files: fs, VCS: g, Dir: "/w/tide"}
	a := New(x, []string{goal})
	if b, _ := fs.Read("se.yaml"); a.Kind != cli.Done || !strings.Contains(string(b), "name: tide") || !strings.Contains(a.Result, "The goal: "+goal) {
		t.Errorf("%+v\n%s", a, b)
	}
	if c, err := g.Head("HEAD"); err != nil || !strings.Contains(c.Message, goal) {
		t.Errorf("the first commit does not keep the goal: %+v %v", c, err)
	}
	y, tree, _ := project(t, "work")
	tree.Delete("se.yaml")
	before := len(tree.Snapshot())
	if a := New(y, []string{goal}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "short name") || len(tree.Snapshot()) != before {
		t.Errorf("a sentence as the name of a folder: %+v", a)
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
	if a := State(sio.IO{Files: empty, VCS: g}, nil, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "next: need") {
		t.Errorf("an empty folder: %+v", a)
	}
}

// F4.d: a new project names the SE that made it.
func TestANewProjectNamesItsSE(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: owner, "se.yaml": "settings", ".gitignore": owner}})
	x := sio.IO{Files: tree, VCS: vcs.NewFake(tree), Env: map[string]string{}}
	if a := New(x, []string{"p"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if b, _ := tree.Read("se.yaml"); string(b) != "project:\n  name: p\n  se: "+releases.This()+"\n" {
		t.Errorf("se.yaml %q", b)
	}
}

// The .gitignore of a person keeps its lines and gets those that it lacks, once; a fresh project ignores what a test run makes too.
func TestTheGitignoreGetsWhatItLacks(t *testing.T) {
	const own = "# files SE keeps on this machine only; do not commit them\n"
	for _, c := range []struct {
		old   string
		fresh bool
		want  string
	}{
		{"", false, own + "a\nb\n"},
		{"mine", false, "mine\n" + own + "a\nb\n"},
		{"a\r\nmine\r\n", false, "a\r\nmine\r\n" + own + "b\n"},
		{"b\na\n", true, "b\na\n"},
	} {
		if got := ignoring(c.old, []string{"a", "b"}, c.fresh); got != c.want {
			t.Errorf("%q: %q, want %q", c.old, got, c.want)
		}
	}
	if got := ignoring("", []string{"a"}, true); !strings.HasPrefix(got, own+"a\n# files that a build or a test run makes\n") || !strings.HasSuffix(got, "/\n") {
		t.Errorf("fresh: %q", got)
	}
}
