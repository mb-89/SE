package io_test

import (
	"errors"
	"fmt"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
)

// asked counts the asks of a files port.
type asked struct {
	sio.Files
	n int
}

func (a *asked) Read(p string) ([]byte, error)   { a.n++; return a.Files.Read(p) }
func (a *asked) List(p string) ([]string, error) { a.n++; return a.Files.List(p) }

// One piece of work asks for each file once, a missing one too, and sees what it writes itself. The next piece of work sees
// the files of then.
func TestStillAsksOnce(t *testing.T) {
	disk := &asked{Files: files.NewFake(files.Rules{})}
	if err := disk.Write("a.md", []byte("one"), ""); err != nil {
		t.Fatal(err)
	}
	s := sio.Still(disk)
	for range 3 {
		b, err := s.Read("a.md")
		if err != nil || string(b) != "one" {
			t.Fatalf("a.md: %q, %v", b, err)
		}
		b[0] = 'X' // the bytes are the caller's
		if _, err := s.Read("no.md"); !errors.Is(err, sio.ErrNotFound) {
			t.Fatalf("no.md: %v", err)
		}
		if ls, err := s.List("."); err != nil || len(ls) != 1 {
			t.Fatalf("the folder: %v, %v", ls, err)
		}
	}
	if disk.n != 3 {
		t.Errorf("%d asks; want 3: the file, the missing file and the folder", disk.n)
	}
	if err := disk.Files.Write("a.md", []byte("two"), ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := s.Read("a.md"); string(b) != "one" {
		t.Errorf("the same work reads %q; want the file of its begin", b)
	}
	if b, _ := sio.Still(s).Read("a.md"); string(b) != "two" {
		t.Errorf("the next work reads %q; want the file of now", b)
	}
	if err := s.Write("a.md", []byte("three"), ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := s.Read("a.md"); string(b) != "three" {
		t.Errorf("after its own write the work reads %q", b)
	}
}

// What is worked out from the bytes of a file is worked out once for each use, and again when the file is forgotten; also when that
// comes while it is worked out, for the bytes are then of before.
func TestAStillRemembersWhatIsWorkedOut(t *testing.T) {
	disk := &asked{Files: files.NewFake(files.Rules{})}
	put := func(text string) {
		if err := disk.Files.Write("a.md", []byte(text), ""); err != nil {
			t.Fatal(err)
		}
	}
	put("one")
	n := 0
	during := func() {}
	told := func(f sio.Files, what, p string) string {
		return sio.Told(f, what, p, func(b []byte, err error) string {
			n++
			during()
			return fmt.Sprint(what, " ", string(b), " ", errors.Is(err, sio.ErrNotFound))
		})
	}
	s := sio.Still(disk)
	for _, c := range []struct {
		do      func()
		what, p string
		want    string
		n       int
	}{
		{nil, "hash", "a.md", "hash one false", 1},
		{nil, "hash", "a.md", "hash one false", 1},
		{nil, "size", "a.md", "size one false", 2},
		{nil, "hash", "no.md", "hash  true", 3},
		{func() { put("two") }, "hash", "a.md", "hash one false", 3},
		{func() { sio.Forget(s, "./a.md") }, "hash", "a.md", "hash two false", 4},
		{nil, "size", "a.md", "size two false", 5},
		{func() {
			sio.Forget(s, "a.md")
			during = func() { put("three"); sio.Forget(s, "a.md"); during = func() {} }
		}, "hash", "a.md", "hash two false", 6},
		{nil, "hash", "a.md", "hash three false", 7},
	} {
		if c.do != nil {
			c.do()
		}
		if got := told(s, c.what, c.p); got != c.want || n != c.n {
			t.Errorf("%s of %s: %q, worked out %d times; want %q and %d", c.what, c.p, got, n, c.want, c.n)
		}
	}
	if disk.n != 5 {
		t.Errorf("%d reads; want one for each time that a file was forgotten: 5", disk.n)
	}
	if got := told(disk, "hash", "a.md") + told(disk, "hash", "a.md"); got != "hash three falsehash three false" || n != 9 {
		t.Errorf("files that remember nothing give %q, worked out %d times; want 9", got, n)
	}
}
