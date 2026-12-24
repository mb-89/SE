package state

import (
	"errors"
	"slices"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// ignoring is the rig whose Git ignores tests/__pycache__/ and build/, with a step t that owns tests/ and a step u that
// reads t. The fake knows no .gitignore: a local path stands for an ignored one.
func ignoring(t *testing.T) *rig {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners),
		Local: append(slices.Clone(resolve.BuiltinTable().Local), "tests/__pycache__/", "build/")})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("tests/test_a.py", []byte("def test_a(): pass\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	return &rig{t, tree, g, []Step{
		{ID: "t", Owns: []string{"tests/"}, DefHash: "d-t"},
		{ID: "b", Owns: []string{"build/"}, DefHash: "d-b"},
		{ID: "u", Inputs: []string{"t", "b"}, Owns: []string{"u.md"}, DefHash: "d-u"},
	}}
}

// The case of the night: a finished step went "out of date" after a test run, which wrote tests/__pycache__/. A file that
// Git ignores is no input. A new file that Git does not ignore, committed or not, is one.
func TestIgnoredFileIsNoInput(t *testing.T) {
	r := ignoring(t)
	hash := func() string {
		t.Helper()
		_, h, err := InputHash(r.steps, r.step("u"), InGit(r.g, r.tree))
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	_ = r.tree.Seed("u.md", []byte("u\n"))
	tr := sio.Trailers{{Key: "SE-Step", Value: "u"}, {Key: "SE-Inputs", Value: hash()}}
	if _, err := r.g.Commit("step u", tr, []string{"u.md"}); err != nil {
		t.Fatal(err)
	}
	of := func() string {
		t.Helper()
		st, err := Read(r.steps, r.g, r.tree)
		if err != nil {
			t.Fatal(err)
		}
		return st.Inputs["u"] + " " + map[bool]string{true: "out of date"}[slices.Contains(st.OutOfDate, "u")]
	}
	before, sum := of(), hash()
	_ = r.tree.Seed("tests/__pycache__/test_a.pyc", []byte("x"))
	_ = r.tree.Seed("build/out.o", []byte("x")) // the whole folder is ignored: as if it were not there
	if of() != before || hash() != sum {
		t.Errorf("after a test run: %q; want %q", of(), before)
	}
	_ = r.tree.Seed("tests/test_b.py", []byte("def test_b(): pass\n"))
	if hash() == sum {
		t.Error("a new test file did not change the inputs")
	}
}

// Without a commit there is no list of Git: every file counts, as before.
func TestInGitWithNoCommit(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{})
	_ = tree.Seed("a/x.md", []byte("x"))
	g := vcs.NewFake(tree)
	f := InGit(g, tree)
	if got, err := f.List("a"); err != nil || !slices.Equal(got, []string{"x.md"}) {
		t.Errorf("%v %v", got, err)
	}
	if _, err := f.Read("b"); !errors.Is(err, sio.ErrNotFound) {
		t.Error(err)
	}
}
