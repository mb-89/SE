package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
)

// Size is one repository size of the bench.
type Size struct {
	Name           string
	Files, Commits int
}

var (
	Small = Size{"small", 500, 300}
	Large = Size{"large", 50000, 2000}
)

func itemPath(i int) string { return fmt.Sprintf("items/d%03d/item-%05d.md", i/100, i) }

func itemBody(i, rev int) string {
	return fmt.Sprintf("---\nid: I%05d\nrev: %d\nlinks: [I%05d, I%05d]\n---\n# Item %d\n\n%s\n", i, rev, (i*7)%99991, (i*13)%99991, i,
		bytes.Repeat([]byte("Simple technical text of one item. "), 20))
}

// Setup makes dir/repo (main checked out, a branch feature, origin set) and dir/remote.git, with git fast-import.
func Setup(dir string, s Size) (repo, remote string, err error) {
	repo, remote = filepath.Join(dir, "repo"), filepath.Join(dir, "remote.git")
	if err = os.MkdirAll(repo, 0o755); err != nil {
		return
	}
	if _, err = git(repo, nil, "init", "-q", "-b", "main"); err != nil {
		return
	}
	var b bytes.Buffer
	t := int64(1700000000)
	mark := 0
	commit := func(ref, msg string, from int, files map[int]int) int {
		mark++
		t += 60
		fmt.Fprintf(&b, "commit %s\nmark :%d\ncommitter Bench <bench@example.invalid> %d +0000\ndata %d\n%s\n", ref, mark, t, len(msg), msg)
		if from > 0 {
			fmt.Fprintf(&b, "from :%d\n", from)
		}
		for i, rev := range files {
			body := itemBody(i, rev)
			fmt.Fprintf(&b, "M 100644 inline %s\ndata %d\n%s\n", itemPath(i), len(body), body)
		}
		return mark
	}
	rnd := rand.New(rand.NewSource(1))
	all := map[int]int{}
	for i := 0; i < s.Files; i++ {
		all[i] = 0
	}
	last := commit("refs/heads/main", "seed", 0, all)
	for c := 1; c < s.Commits; c++ {
		ch := map[int]int{}
		for k := 0; k < 25; k++ {
			ch[rnd.Intn(s.Files)] = c
		}
		last = commit("refs/heads/main", fmt.Sprintf("change %d", c), last, ch)
	}
	// feature: two commits on a file main does not change after the fork, so a merge has no conflict.
	f := commit("refs/heads/feature", "feature 1", last, map[int]int{s.Files - 1: 9001})
	commit("refs/heads/feature", "feature 2", f, map[int]int{s.Files - 2: 9002})
	if _, err = git(repo, b.Bytes(), "fast-import", "--quiet"); err != nil {
		return
	}
	if _, err = git(repo, nil, "reset", "-q", "--hard", "main"); err != nil {
		return
	}
	if _, err = git(dir, nil, "clone", "-q", "--bare", repo, remote); err != nil {
		return
	}
	if _, err = git(repo, nil, "remote", "add", "origin", remote); err != nil {
		return
	}
	_, err = git(repo, nil, "fetch", "-q", "origin")
	return
}

// Plant changes the working tree: three files changed, one deleted, two new.
func Plant(repo string, s Size) error {
	for _, i := range []int{1, 2, 3} {
		if err := os.WriteFile(filepath.Join(repo, itemPath(i)), []byte("changed\n"), 0o644); err != nil {
			return err
		}
	}
	if err := os.Remove(filepath.Join(repo, itemPath(4))); err != nil {
		return err
	}
	for _, n := range []string{"new-a.md", "items/new/new-b.md"} {
		p := filepath.Join(repo, n)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte("new\n"), 0o644); err != nil {
			return err
		}
	}
	return nil
}
