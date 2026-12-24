package files

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/files/wholefile"
	"se/internal/testkit/real"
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
	b, err := m.read(file, false)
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
	if _, err := m.read(file, false); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a file that is gone: %v", err)
	}
	if _, err := m.read(filepath.Dir(file), false); err == nil {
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

// started gives the memory of a process that starts with what dir keeps of the project at top, and its save and end.
func started(t *testing.T, dir, top string, c sio.Clock) (*Memory, func()) {
	t.Helper()
	m := NewMemory()
	stop := m.Keep(dir, "files.gob", top, []string{".se/"}, c)
	return m, func() {
		t.Helper()
		if err := m.save(placeOf(dir, "files.gob", top, []string{".se/"}), nil); err != nil {
			t.Error(err)
		}
		stop()
	}
}

// The daemon and its module host read the same files, each at its time. What one kept, the other takes in once it opened a
// few of them, and not each time.
func TestRealMemoryTakesInWhatTheOtherProcessKept(t *testing.T) {
	top, _ := project(t)
	var made []string
	for i := range 3 * few {
		made = append(made, filepath.Join(top, fmt.Sprintf("p%02d.go", i)))
		put(t, made[i], "package p")
	}
	time.Sleep(2 * tick)
	dir := t.TempDir()
	c := clock.NewFake(time.Now()) // it stands: a read waits for the kept memory until it is there, and nothing else is kept
	daemon, stop := started(t, dir, top, c)
	defer stop()
	daemon.await(made[0], true) // it found nothing at its start
	host, keep := started(t, dir, top, c)
	for _, f := range made {
		want(t, host, f, "package p", true)
	}
	keep()
	for i, f := range made {
		want(t, daemon, f, "package p", i < few-1)
	}
	was := daemon.loads[top].at
	put(t, made[0], "package q")
	time.Sleep(2 * tick)
	want(t, daemon, made[0], "package q", true)
	if daemon.loads[top].at != was || was == (Stamp{}) {
		t.Error("the daemon took the same kept memory in twice")
	}
}

// Another process can write the kept memory between the look at its stamp and the read of it, as at the start of two
// daemons. The memory then knows the stamp of what it took in, so it does not take the same in again.
func TestRealMemoryKnowsWhatItTookIn(t *testing.T) {
	top, file := project(t)
	dir := t.TempDir()
	c := clock.NewFake(time.Now())
	daemon, stop := started(t, dir, top, c)
	defer stop()
	daemon.await(file, true)
	host, keep := started(t, dir, top, c)
	want(t, host, file, "one", true)
	keep()
	daemon.mu.Lock()
	daemon.loads[top].take(Stamp{}) // it looked when there was none
	daemon.mu.Unlock()
	want(t, daemon, file, "one", false)
	if at := daemon.loads[top].at; at != daemon.loads[top].place.stamp() {
		t.Errorf("the memory took in a file of the stamp %+v, and holds %+v for it", daemon.loads[top].place.stamp(), at)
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
	start := func() (*Memory, func()) { return started(t, dir, top, clock.Real{}) }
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
	if was.Mode().Perm() != 0o600 && wholefile.ModesHold {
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
	f, stopF := started(t, dir, t.TempDir(), clock.Real{}) // of another project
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
	b := filerules.Of(f).Share([]string{"a.md", "gone.md"})
	forget := func() { delete(f.memory().files, file) }
	opened := func() int {
		was := f.memory().grew
		if _, err := f.Read("a.md"); err != nil {
			t.Fatal(err)
		}
		return f.memory().grew - was
	}
	forget()
	if filerules.Of(f).Learn(b); opened() != 0 {
		t.Error("a file that is learned was opened")
	}
	forget()
	put(t, file, "two")
	time.Sleep(2 * tick)
	if filerules.Of(f).Learn(b); opened() != 1 {
		t.Error("the bytes of an older file were taken")
	}
	if filerules.Of(f).Learn(b); opened() != 0 {
		t.Error("an older share took the place of a newer read")
	}
	for p, n := range map[string]int{"big1": shareMost / 2, "big2": shareMost, "small": 9} {
		put(t, filepath.Join(top, p), strings.Repeat("x", n))
	}
	time.Sleep(2 * tick)
	ps := []string{"big1", "big2", "small"}
	for _, p := range ps {
		if _, err := f.Read(p); err != nil {
			t.Fatal(err)
		}
	}
	if got := slices.Sorted(slices.Values(filerules.Of(f).Opened())); !slices.Equal(got, []string{"a.md", "big1", "big2", "small"}) {
		t.Errorf("this process opened %v", got)
	}
	b = filerules.Of(f).Share(ps)
	clear(f.memory().files)
	filerules.Of(f).Learn(b)
	if len(f.memory().files) != 2 {
		t.Errorf("a share holds %d files; want the two that fit in a message", len(f.memory().files))
	}
	filerules.Of(f).Learn([]byte("no share"))
	if filerules.Of(f).Share([]string{"gone.md"}) != nil || filerules.Of(fakefiles.NewFake(filerules.Rules{})).Share([]string{"a.md"}) != nil {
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
	for i := range 3 * few {
		want(t, m, filepath.Join(top, name(i)), "one", true)
	}
	if err := m.save(placeOf(dir, "files.gob", top, nil), nil); err != nil {
		t.Fatal(err)
	}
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

// A virus scanner can hold the kept memory for seconds. The start does not wait for it, a read waits a moment and opens
// its file then, and a patient reader waits longer. The stop frees each reader, and writes nothing.
func TestRealMemoryComesInBehindTheReads(t *testing.T) {
	top, file := project(t)
	other := filepath.Join(top, "b.md")
	put(t, other, "six")
	time.Sleep(2 * tick)
	dir := t.TempDir()
	a, stopA := started(t, dir, top, clock.Real{})
	want(t, a, file, "one", true)
	want(t, a, other, "six", true)
	stopA()
	kept := filepath.Join(dir, "files.gob")
	b, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	start := func() (*Memory, *clock.Fake, func(b []byte), func()) {
		free, m, c := real.Hold(t, kept), NewMemory(), clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
		return m, c, free, m.Keep(dir, "files.gob", top, nil, c)
	}
	read := func(m *Memory, file string, patient bool) (ended func(what string)) {
		got := make(chan error, 1)
		go func() {
			_, err := m.read(file, patient)
			got <- err
		}()
		return func(what string) {
			t.Helper()
			select {
			case err := <-got:
				if err != nil {
					t.Errorf("%s: %v", what, err)
				}
			case <-time.After(20 * time.Second):
				t.Fatalf("%s: the read still waits", what)
			}
		}
	}

	m, c, free, stop := start()
	brief, long := read(m, file, false), read(m, other, true)
	c.Sleep(loadWait)
	brief("a read after a moment")
	if m.grew != 1 {
		t.Errorf("%d opens; want 1, of the read that did not wait longer", m.grew)
	}
	free(b)
	long("a patient read once the memory is there")
	if m.grew != 1 {
		t.Errorf("%d opens; the patient read opened its file", m.grew)
	}
	stop()

	m, _, _, stop = start()
	long = read(m, other, true)
	stop()
	long("a patient read at the stop")
	if fi, err := os.Lstat(kept); err != nil || fi.Mode().IsRegular() {
		t.Errorf("the stop wrote the kept memory (%v)", err)
	}
}

// A process that is killed in its save leaves a temp file: the next save takes it away, and no other file.
func TestRealMemoryRemovesTheRestOfASave(t *testing.T) {
	top, file := project(t)
	dir := t.TempDir()
	for _, p := range []string{".files.gob.tmp-12", ".index.json.tmp-12"} {
		put(t, filepath.Join(dir, p), "half")
	}
	m, stop := started(t, dir, top, clock.Real{})
	want(t, m, file, "one", true)
	stop()
	es, err := os.ReadDir(dir)
	if err != nil || len(es) != 2 || es[0].Name() != ".index.json.tmp-12" || es[1].Name() != "files.gob" {
		t.Errorf("the folder has %v (%v); want the kept memory and the file of another", es, err)
	}
}

// A patient reader waits until the bytes of a file that changed just now stand for its stamp, so nobody opens it again.
func TestRealPatientReaderOpensANewFileOnce(t *testing.T) {
	top, file := project(t)
	f := filerules.Of(Real{Root: top, Memory: NewMemory()}).Waits(true).(Real)
	put(t, file, "two")
	for range 3 {
		if b, err := f.Read("a.md"); err != nil || string(b) != "two" {
			t.Fatalf("%q %v", b, err)
		}
	}
	if f.memory().grew != 1 {
		t.Errorf("%d opens; want 1", f.memory().grew)
	}
}

// A hurried reader does not wait for a file that changed just now, whoever made it patient. It reads the bytes of now, and they count
// for that read only: the next change in the same tick is not missed.
func TestRealHurriedReaderWaitsForNothing(t *testing.T) {
	top, file := project(t)
	f := filerules.Of(filerules.Of(Real{Root: top, Memory: NewMemory()}).Waits(true)).Waits(false).(Real)
	if f.patient {
		t.Error("the hurried reader is patient")
	}
	for _, text := range []string{"two", "six", "ten"} { // of one size, faster than the clock of the files
		put(t, file, text)
		if b, err := f.Read("a.md"); err != nil || string(b) != text {
			t.Fatalf("%q %v; want %q", b, err, text)
		}
	}
}

// The stop writes nothing, so a big change is kept soon: after a switch of the branch, a restart does not open each file
// again. An edit waits.
func TestMemoryIsWrittenWhenItIsWorthIt(t *testing.T) {
	for _, c := range []struct {
		opened int
		ago    time.Duration
		want   bool
	}{{0, time.Hour, false}, {1, keepPace, false}, {1, keepRest, true}, {many, keepPace, true}} {
		if got := worth(c.opened, c.ago); got != c.want {
			t.Errorf("%d files, %v after the last write: %v; want %v", c.opened, c.ago, got, c.want)
		}
	}
}

// paces is a clock that counts the waits of Keep, and ends each at once.
type paces struct {
	clock.Real
	asked atomic.Int64
}

func (p *paces) After(d time.Duration) <-chan time.Time {
	if d != keepPace {
		return p.Real.After(d)
	}
	p.asked.Add(1)
	now := make(chan time.Time, 1)
	now <- p.Now()
	return now
}

// Keep wakes for the files that enter, and then no more: an idle daemon has nothing to write.
func TestRealKeepSleepsUntilAFileEnters(t *testing.T) {
	top, f := project(t)
	dir, c := t.TempDir(), &paces{}
	m := NewMemory()
	defer m.Keep(dir, "files.gob", top, nil, c)()
	if _, err := m.read(f, false); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(time.Millisecond) {
		if _, err := os.Stat(filepath.Join(dir, "files.gob")); err == nil {
			break
		}
		if time.Now().After(end) { // a hang guard only
			t.Fatal("Keep did not write the memory")
		}
	}
	time.Sleep(50 * time.Millisecond)
	if n := c.asked.Load(); n > 3 {
		t.Errorf("%d waits for one file; want 3 at most", n)
	}
}

// A write a moment after the person deleted the project brings no folder of it back.
func TestAWriteBringsNoDeletedProjectBack(t *testing.T) {
	root := filepath.Join(t.TempDir(), "proj")
	r := Real{Root: root, Memory: NewMemory()}
	if err := r.Write("a/b.txt", []byte("x"), ""); err == nil {
		t.Error("the write says nothing")
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("the folder is back: %v", err)
	}
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := r.Write("a/b.txt", []byte("x"), ""); err != nil {
		t.Errorf("in a project that is there: %v", err)
	}
}
