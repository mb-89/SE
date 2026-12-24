package fakefiles

import (
	"fmt"
	"sync"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files/filerules"
)

// A program of SE writes in the background while another part reads, as on a disk: the fake takes calls at the same time,
// also from the fake of a folder in it. The race detector sees each call that does not (go test -race).
func TestFakeTakesCallsAtTheSameTime(t *testing.T) {
	f := NewFake(filerules.Rules{Temp: "/tmp", Install: "/h/.se"})
	if err := f.Seed("sub/a.md", []byte("a\n")); err != nil {
		t.Fatal(err)
	}
	f.Link("/tmp/link", "/tmp/there")
	sub, err := f.At("sub")
	if err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		if err != nil {
			t.Error(err)
		}
	}
	calls := map[string]func(i int){
		"Write": func(i int) { must(f.Write(fmt.Sprint("w/", i), []byte("w"), "")) },
		"Update": func(int) {
			must(sub.Update("n.md", "", func(old []byte) ([]byte, error) { return append(old, 'n'), nil }))
		},
		"Nested": func(i int) {
			must(f.Update("u.md", "", func([]byte) ([]byte, error) { return []byte("u"), f.Write("in.md", nil, "") }))
		},
		"Append":  func(int) { must(f.Append("log.md", "a line", "")) },
		"Head":    func(i int) { _, err := f.Head(fmt.Sprint("h/", i), "first", ""); must(err) },
		"Remove":  func(i int) { must(f.Remove(fmt.Sprint("gone/", i), "")) },
		"Folders": func(i int) { must(f.Mkdir(fmt.Sprint("d/", i))); must(f.RemoveAll(fmt.Sprint("/tmp/r", i), "")) },
		"Seed":    func(i int) { must(sub.Seed(fmt.Sprint("s", i), nil)); f.Delete(fmt.Sprint("sub/s", i)) },
		"Link":    func(i int) { f.Link(fmt.Sprint("/tmp/l", i), "/tmp/there") },
		"Read":    func(int) { _, err := f.Read("/tmp/link/none"); must(only(err, sio.ErrNotFound)) },
		"List":    func(int) { _, err := f.List("."); must(err) },
		"Walk":    func(int) { f.Snapshot(); sub.Snapshot() },
	}
	var wg sync.WaitGroup
	for _, call := range calls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 50 {
				call(i)
			}
		}()
	}
	wg.Wait()
	for p, want := range map[string]int{"log.md": 50 * len("a line\n"), "sub/n.md": 50} { // no call takes back another one
		if b, err := f.Read(p); err != nil || len(b) != want {
			t.Errorf("%s has %d bytes, %v; want %d", p, len(b), err, want)
		}
	}
}

// only gives err when it is another error than want.
func only(err, want error) error {
	if err == want {
		return nil
	}
	return fmt.Errorf("%v; want %v", err, want)
}
