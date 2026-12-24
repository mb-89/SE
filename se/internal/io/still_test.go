package io_test

import (
	"errors"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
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
	disk := &asked{Files: fakefiles.NewFake(filerules.Rules{})}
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
