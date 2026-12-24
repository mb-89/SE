package vcs

import (
	"fmt"
	"sync"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
)

// A part of SE reads the history in the background while another one commits, pushes and makes branches: the fake takes
// calls at the same time, as git does, also from a clone, which has the same commits. The race detector sees each call
// that does not (go test -race).
func TestFakeTakesCallsAtTheSameTime(t *testing.T) {
	const url = "https://example.invalid/far"
	tree := fakefiles.NewFake(filerules.Rules{})
	f := NewFake(tree)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Error(err)
		}
	}
	must(f.Init("main"))
	must(tree.Seed("a.md", []byte("a")))
	first, err := f.CommitAll("first", false)
	must(err)
	f.InitBare(url)
	must(f.AddRemote("origin", url))
	must(f.Push("origin", "main"))
	other, err := f.Clone(url, fakefiles.NewFake(filerules.Rules{}))
	must(err)
	must(other.CheckoutNew("side")) // a lease push of main could win, and the push of main would be refused
	if t.Failed() {
		t.FailNow()
	}
	calls := map[string]func(i int){
		"commit": func(i int) { _, err := f.CommitEmpty(fmt.Sprint("c", i), nil); must(err) },
		"file": func(i int) {
			must(tree.Seed("b.md", fmt.Append(nil, i)))
			_, err := f.Commit("b", nil, []string{"b.md"})
			must(err)
		},
		"clone": func(i int) {
			_, err := other.CommitEmpty(fmt.Sprint("o", i), nil)
			must(err)
			must(other.Fetch("origin", "main"))
		},
		"branch": func(i int) {
			b := fmt.Sprint("b", i)
			must(f.FastForward(b, first))
			_, _, err := f.MergeInto("main", b, "m", nil)
			must(err)
			must(f.BranchDelete(b))
		},
		"tag":  func(i int) { must(f.Tag(fmt.Sprint("t", i), "")) },
		"push": func(int) { must(f.Push("origin", "main")) },
		"lease": func(int) {
			_, err := other.RemoteTags(url)
			must(err)
			_ = other.PushWithLease("origin", "side", first)
		},
		"worktree": func(i int) {
			d := fmt.Sprint("/w", i)
			must(f.AddWorktree(d, "x"+fmt.Sprint(i), "main"))
			f.Worktree(d)
		},
		"new": func(i int) { _, err := f.New(fmt.Sprint("p", i)); must(err) },
		"log": func(int) { _, err := f.Log("HEAD"); must(err); _, _, err = f.Trailed("HEAD", "K"); must(err) },
		"heads": func(int) {
			_, err := f.Tips()
			must(err)
			_, err = f.Tip("")
			must(err)
			f.Refs()
			_, _, err = f.DefaultBranch()
			must(err)
		},
		"changes": func(int) { _, _, err := f.Uncommitted(); must(err); _, err = f.Tracked("a.md"); must(err) },
		"unpushed": func(int) {
			_, err := f.Unpushed("origin/main", "main")
			must(err)
			_, err = f.Remotes()
			must(err)
			_, err = f.SameContent("main", "main")
			must(err)
		},
		"show": func(int) {
			_, err := f.Show("HEAD", "a.md")
			must(err)
			_, err = f.Files("HEAD")
			must(err)
			_, err = f.Tags()
			must(err)
		},
		"identity": func(int) { must(f.SetIdentity("a", "b")); _, _, err := f.Identity(); must(err) },
	}
	var wg sync.WaitGroup
	for _, call := range calls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 20 {
				call(i)
			}
		}()
	}
	wg.Wait()
	if l, err := f.Log("HEAD"); err != nil || len(l) != 41 { // the first, and 20 of each of the two that commit: none is lost
		t.Errorf("%d commits, %v; want 41", len(l), err)
	}
}
