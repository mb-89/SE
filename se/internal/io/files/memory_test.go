package files

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"se/internal/io/clock"
)

// project is a folder on the disk with one file, last written a while ago.
func project(t *testing.T) (top, file string) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	top = t.TempDir()
	file = filepath.Join(top, "a.md")
	put(t, file, "one")
	time.Sleep(2 * tick)
	return top, file
}

func put(t *testing.T, file, text string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// want reads file through m and says whether the read opened it.
func want(t *testing.T, m *Memory, file, text string, opened bool) {
	t.Helper()
	was := m.grew
	b, err := m.read(file)
	if err != nil || string(b) != text {
		t.Errorf("read: %q %v; want %q", b, err, text)
	}
	if (m.grew > was) != opened {
		t.Errorf("the read of %q opened the file: %v; want %v", text, m.grew > was, opened)
	}
	if len(b) > 0 {
		b[0] = '#' // the bytes are the caller's own
	}
}

func TestRealMemoryOpensAFileOnce(t *testing.T) {
	_, file := project(t)
	m := NewMemory()
	want(t, m, file, "one", true)
	want(t, m, file, "one", false)
	want(t, m, file, "one", false)
	put(t, file, "two") // the same size
	time.Sleep(2 * tick)
	want(t, m, file, "two", true)
	want(t, m, file, "two", false)
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if _, err := m.read(file); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a file that is gone: %v", err)
	}
	if _, err := m.read(filepath.Dir(file)); err == nil {
		t.Error("a folder was read")
	}
}

// A read within a tick of the last write does not stand for the next one: the file can change once more in that tick,
// with the same size and the same time.
func TestRealMemoryDoesNotTrustAFileThatIsNew(t *testing.T) {
	_, file := project(t)
	m := NewMemory()
	fi, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	put(t, file, "two")
	want(t, m, file, "two", true)
	put(t, file, "six")
	want(t, m, file, "six", true)
	if err := os.Chtimes(file, fi.ModTime(), fi.ModTime()); err != nil {
		t.Fatal(err)
	}
	k := m.files[file]
	k.At = k.Time + int64(tick)/2
	k.Changed = 0
	if k.holds() {
		t.Error("the bytes of half a tick after the write stand")
	}
	k.Time = k.Time / int64(time.Second) * int64(time.Second) // a file system that keeps whole seconds
	if k.At = k.Time + int64(time.Second); k.holds() {
		t.Error("the bytes of a second after the write stand on a file system that keeps whole seconds")
	}
	if k.At = k.Time - int64(time.Hour); k.holds() {
		t.Error("a file of the future stands")
	}
}

// The kept memory: the next process opens only what changed, two processes keep in one file, and bytes that are not
// right give nothing.
func TestRealMemoryOutlivesTheProcess(t *testing.T) {
	top, file := project(t)
	other, local := filepath.Join(top, "b.go"), filepath.Join(top, ".se", "x.yaml")
	put(t, other, "package b")
	if err := os.Mkdir(filepath.Dir(local), 0o700); err != nil {
		t.Fatal(err)
	}
	put(t, local, "x: 1")
	time.Sleep(2 * tick)
	dir := t.TempDir()
	start := func() (*Memory, func()) {
		m := NewMemory()
		return m, m.Keep(dir, "files.gob", top, []string{".se/"}, clock.Real{})
	}
	a, stopA := start()
	b, stopB := start()
	want(t, a, file, "one", true)
	want(t, a, local, "x: 1", true)
	want(t, b, other, "package b", true)
	stopA()
	stopB()

	c, stopC := start()
	want(t, c, file, "one", false)
	want(t, c, other, "package b", false)
	want(t, c, local, "x: 1", true) // SE keeps no copy of its own files
	kept := func() os.FileInfo {
		fi, err := os.Stat(filepath.Join(dir, "files.gob"))
		if err != nil {
			t.Fatal(err)
		}
		return fi
	}
	was := kept()
	if was.Mode().Perm() != 0o600 && ModesHold {
		t.Errorf("the kept memory has the mode %v", was.Mode())
	}
	stopC()
	if !os.SameFile(was, kept()) {
		t.Error("nothing changed, and the kept memory was written")
	}
	put(t, file, "two")
	time.Sleep(2 * tick)
	d, stopD := start()
	want(t, d, file, "two", true)
	want(t, d, other, "package b", false)
	stopD()

	b0, err := os.ReadFile(filepath.Join(dir, "files.gob"))
	if err != nil {
		t.Fatal(err)
	}
	for what, bad := range map[string][]byte{"half of it": b0[:len(b0)/2], "no memory": []byte("hello"), "empty": {}} {
		put(t, filepath.Join(dir, "files.gob"), string(bad))
		e, stopE := start()
		if want(t, e, file, "two", true); t.Failed() {
			t.Fatal(what)
		}
		stopE()
	}
	f, stopF := NewMemory(), func() {}
	stopF = f.Keep(dir, "files.gob", t.TempDir(), nil, clock.Real{}) // of another project
	want(t, f, file, "two", true)
	stopF()
}

// A file that one process read is not opened by the next one that learns it, but for a file that changed since.
func TestRealMemoryIsShared(t *testing.T) {
	top, file := project(t)
	f := Real{Root: top, Memory: NewMemory()}
	if _, err := f.Read("a.md"); err != nil {
		t.Fatal(err)
	}
	b := Share(f, []string{"a.md", "gone.md"})
	forget := func() { delete(f.Memory.files, file) }
	opened := func() int {
		was := f.Memory.grew
		if _, err := f.Read("a.md"); err != nil {
			t.Fatal(err)
		}
		return f.Memory.grew - was
	}
	forget()
	if Learn(f, b); opened() != 0 {
		t.Error("a file that is learned was opened")
	}
	forget()
	put(t, file, "two")
	time.Sleep(2 * tick)
	if Learn(f, b); opened() != 1 {
		t.Error("the bytes of an older file were taken")
	}
	if Learn(f, b); opened() != 0 {
		t.Error("an older share took the place of a newer read")
	}
	Learn(f, []byte("no share"))
	if Share(f, []string{"gone.md"}) != nil || Share(NewFake(Rules{}), []string{"a.md"}) != nil {
		t.Error("a share of nothing")
	}
}

// A command takes in the kept memory once it opened a few files, and not for one or two.
func TestRealMemoryIsTakenInByACommandThatReadsMany(t *testing.T) {
	top, _ := project(t)
	name := func(i int) string { return "n" + strconv.Itoa(i) }
	for i := range 3 * few {
		put(t, filepath.Join(top, name(i)), "one")
	}
	time.Sleep(2 * tick)
	dir := t.TempDir()
	m := NewMemory()
	stop := m.Keep(dir, "files.gob", top, nil, clock.Real{})
	for i := range 3 * few {
		want(t, m, filepath.Join(top, name(i)), "one", true)
	}
	stop()
	put(t, filepath.Join(top, "late"), "one")
	time.Sleep(2 * tick)
	for _, late := range []bool{true, false} { // the first command adds the file that the daemon did not read
		m = NewMemory()
		m.Recall(dir, "files.gob", top, nil)
		for i := range 3 * few {
			want(t, m, filepath.Join(top, name(i)), "one", i < few-1)
		}
		want(t, m, filepath.Join(top, "late"), "one", late)
		m.grew++ // more than a few
		m.End()
	}
}

// The files module reads through the memory that it has.
func TestRealReadGoesThroughTheMemory(t *testing.T) {
	top, _ := project(t)
	m := NewMemory()
	for _, f := range []Real{{Root: top}, {Root: top, Memory: m}} {
		for range 3 {
			if b, err := f.Read("a.md"); err != nil || string(b) != "one" {
				t.Fatalf("%q %v", b, err)
			}
		}
	}
	if m.grew != 1 {
		t.Errorf("%d opens; want 1", m.grew)
	}
}
