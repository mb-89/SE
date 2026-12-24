package io_test

import (
	"errors"
	"slices"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// looks counts the looks at the working tree. fails is the error that each gives.
type looks struct {
	sio.VersionControl
	n     int
	fails error
}

func (g *looks) Changed(base string) ([]string, error) {
	g.n++
	if g.fails != nil {
		return nil, g.fails
	}
	return g.VersionControl.Changed(base)
}

// One piece of work looks at the tree once. The next one looks again, and so does the same one when HEAD moved or the look failed.
func TestOneLookAsksOnce(t *testing.T) {
	tree := files.NewFake(files.Rules{})
	_ = tree.Seed("a.md", []byte("one"))
	fake := vcs.NewFake(tree)
	fake.Init("main")
	first, err := fake.CommitAll("start", false)
	if err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("a.md", []byte("two"))
	git := &looks{VersionControl: fake, fails: errors.New("git hangs")}
	v := sio.OneLook(git)
	if _, err := v.Changed("HEAD"); err == nil {
		t.Fatal("the error of Git is lost")
	}
	git.n, git.fails = 0, nil
	want := func(v sio.VersionControl, base string, n int, ps ...string) {
		t.Helper()
		got, err := v.Changed(base)
		if err != nil || !slices.Equal(got, ps) || git.n != n {
			t.Errorf("%s: %v, %v after %d looks; want %v after %d", base, got, err, git.n, ps, n)
		}
		if len(got) > 0 {
			got[0] = "X" // the answer is the caller's
		}
	}
	want(v, "HEAD", 1, "a.md")
	_ = tree.Seed("b.md", []byte("new"))
	want(v, "HEAD", 1, "a.md")
	want(v, first, 1, "a.md")
	want(sio.OneLook(v), "HEAD", 2, "a.md", "b.md")
	second, err := fake.CommitAll("next", false)
	if err != nil {
		t.Fatal(err)
	}
	want(v, "HEAD", 3)
	want(v, first, 4, "a.md", "b.md") // another commit is another question
	want(v, first+".."+second, 5, "a.md", "b.md")
}
