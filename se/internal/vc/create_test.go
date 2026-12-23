package vc

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	gf "se/internal/io/forge"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
)

// gh is GitHub in memory: it holds the repositories made, and fails with err when set.
type gh struct {
	owner string
	made  []string
	err   error
}

func (g *gh) CreateRepo(name string) (gf.Repo, error) {
	if g.err != nil {
		return gf.Repo{}, g.err
	}
	g.made = append(g.made, name)
	return gf.Repo{FullName: g.owner + "/" + name, CloneURL: "https://github.com/" + g.owner + "/" + name + ".git"}, nil
}

// recorder wraps the Git fake: it counts the pushes and fails Init when initErr is set.
type recorder struct {
	*vcs.Fake
	pushes  int
	initErr error
}

func (r *recorder) Init(b string) error {
	if r.initErr != nil {
		return r.initErr
	}
	return r.Fake.Init(b)
}
func (r *recorder) Push(remote, ref string) error { r.pushes++; return r.Fake.Push(remote, ref) }
func (r *recorder) PushWithLease(remote, branch, expect string) error {
	r.pushes++
	return r.Fake.PushWithLease(remote, branch, expect)
}

// empty is the Git fake of an empty folder: no repository.
func empty() *recorder {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	return &recorder{Fake: vcs.NewFake(tree)}
}

func initAsk(t *testing.T, name string) []byte {
	return ask(t, "vc/write", map[string]any{"op": "init", "name": name}, "person", "s-1")
}

func refusal(t *testing.T, err error, id string) *msg.Refusal {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID.String() != id {
		t.Fatalf("want the refusal %s, got %v", id, err)
	}
	if r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
		t.Fatalf("%s lacks cause, expectation or remedy: %+v", id, r)
	}
	return r
}

// N-1: the card.
func TestNewSandboxProjectHasRepositoryAndRemote(t *testing.T) {
	g, f := empty(), &gh{owner: "acme"}
	got, err := ServeWith(g, f, initAsk(t, "rig"))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := got.(*msg.Answer)
	if !ok || a.NeedsPerson || a.Text != "acme/rig at https://github.com/acme/rig.git; branch main; remote origin" {
		t.Fatalf("answer: %#v", got)
	}
	if b, err := g.Branch(); err != nil || b != "main" {
		t.Fatalf("branch: %q, %v", b, err)
	}
	if u, ok := g.RemoteURL("origin"); !ok || u != "https://github.com/acme/rig.git" {
		t.Fatalf("origin: %q, %v", u, ok)
	}
	if len(f.made) != 1 || f.made[0] != "rig" {
		t.Fatalf("GitHub holds %v", f.made)
	}
}

// N-2: the project/new error case. No call to GitHub.
func TestExistingRepositoryRefused(t *testing.T) {
	g, f := empty(), &gh{owner: "acme"}
	g.Init("main")
	_, err := ServeWith(g, f, initAsk(t, "rig"))
	r := refusal(t, err, "vc.create.exists")
	if r.Cause != "a Git repository exists here" || r.Remedy != "run se new in an empty folder" || len(f.made) != 0 {
		t.Fatalf("%+v, calls %v", r, f.made)
	}
}

// N-3: no token, no local change.
func TestNoTokenRefused(t *testing.T) {
	g := empty()
	_, err := ServeWith(g, nil, initAsk(t, "rig"))
	refusal(t, err, "vc.create.no-token")
	if _, err := g.Branch(); err == nil {
		t.Fatal("a repository was made")
	}
	_, err = ServeWith(g, &gh{err: &gf.Error{Status: 401, Message: "Bad credentials"}}, initAsk(t, "rig"))
	refusal(t, err, "vc.create.no-token")
	if _, err := g.Branch(); err == nil {
		t.Fatal("a repository was made")
	}
}

// N-4: 422 from GitHub, no local change.
func TestNameTakenRefused(t *testing.T) {
	g := empty()
	_, err := ServeWith(g, &gh{err: &gf.Error{Status: 422, Message: "name already exists"}}, initAsk(t, "rig"))
	r := refusal(t, err, "vc.create.name-taken")
	if !strings.Contains(r.Cause, "rig") {
		t.Fatalf("the cause names no repository: %q", r.Cause)
	}
	if _, err := g.Branch(); err == nil {
		t.Fatal("a repository was made")
	}
}

// N-5: Init fails after the remote exists: the refusal names the remote.
func TestLocalFailureNamesRemote(t *testing.T) {
	g := empty()
	g.initErr = fmt.Errorf("disk full")
	_, err := ServeWith(g, &gh{owner: "acme"}, initAsk(t, "rig"))
	r := refusal(t, err, "vc.create.local-failed")
	if !strings.Contains(r.Cause, "acme/rig") || !strings.Contains(r.Remedy, "delete it on GitHub") {
		t.Fatalf("%+v", r)
	}
}

// N-6: nothing is pushed at creation.
func TestNothingPushed(t *testing.T) {
	g := empty()
	if _, err := ServeWith(g, &gh{owner: "acme"}, initAsk(t, "rig")); err != nil {
		t.Fatal(err)
	}
	if g.pushes != 0 {
		t.Fatalf("%d pushes", g.pushes)
	}
}

var _ sio.VersionControl = (*recorder)(nil)

// The six element tests of VC1.4 N-1 to N-6 run against the Git fake and a GitHub in memory.
