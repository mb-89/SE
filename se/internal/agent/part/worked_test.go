package part

import (
	"fmt"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
)

// counted counts the writes of a files port.
type counted struct {
	*files.Fake
	n int
}

func (c *counted) Write(p string, b []byte, by string) error { c.n++; return c.Fake.Write(p, b, by) }

// The file has the project of each session, is written only when one goes to another project, outlives the daemon, and
// stays small.
func TestWhereEachSessionWorkedLast(t *testing.T) {
	const at = "/home/kim/.se/" + sio.WorkedFile
	f := &counted{Fake: files.NewFake(files.Rules{Home: "/home/kim", Install: "/home/kim/.se"})}
	w := &worked{files: f, path: at}
	if got := w.Last("a"); got != "" {
		t.Errorf("a new session worked in %q", got)
	}
	for range 3 {
		w.Take("a", "/w/ant")
	}
	w.Take("b", "/w/bee")
	w.Take("a", "/w/bee")
	if f.n != 3 {
		t.Errorf("%d writes; want 3: one for each change", f.n)
	}
	b, err := f.Read(at)
	if err != nil {
		t.Fatal(err)
	}
	if x, y := sio.WorkedIn(b, "a"), (&worked{files: f, path: at}).Last("b"); x != "/w/bee" || y != "/w/bee" {
		t.Errorf("the file gives %q and the next daemon %q; want /w/bee", x, y)
	}
	for i := range workedMost {
		w.Take(fmt.Sprint("s", i), "/w/ant")
	}
	if b, _ = f.Read(at); sio.WorkedIn(b, "a") != "" || sio.WorkedIn(b, "s0") != "/w/ant" {
		t.Error("the file does not keep the sessions that changed last")
	}
}
