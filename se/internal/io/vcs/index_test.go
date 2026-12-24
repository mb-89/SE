package vcs

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"time"
)

// indexRepo makes a repository with three committed files whose index is up to date.
func indexRepo(t *testing.T) (*Real, string) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := t.TempDir()
	r := &Real{Dir: dir, Env: []string{"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.invalid", "GIT_COMMITTER_NAME=a",
		"GIT_COMMITTER_EMAIL=a@example.invalid", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_SYSTEM=" + os.DevNull}}
	t.Cleanup(func() { _ = r.Close() })
	put(t, dir, "a", "one")
	put(t, dir, "b", "two")
	put(t, dir, "c", "six")
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-q", "-m", "first"}} {
		if err := r.run("", args...); err != nil {
			t.Fatal(err)
		}
	}
	return r, dir
}

func put(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// SE compares the tree in the background, after each edit. git writes the index again then, and a git add at the same
// moment fails: "Unable to create .git/index.lock". So a comparison leaves the index as it is.
func TestChangedLeavesTheIndex(t *testing.T) {
	r, dir := indexRepo(t)
	index := filepath.Join(dir, ".git", "index")
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "a"), later, later); err != nil { // the same text with a new time
		t.Fatal(err)
	}
	put(t, dir, "b", "new")
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.Changed("HEAD")
	if err != nil || !slices.Equal(got, []string{"b"}) {
		t.Fatalf("Changed: %v, %v; want b alone", got, err)
	}
	after, err := os.ReadFile(index)
	if err != nil || !slices.Equal(before, after) {
		t.Errorf("Changed wrote the index (%v)", err)
	}
}

// git diff starts git status in a submodule, which reads the index of the submodule itself: it must not write it.
func TestChangedLeavesTheIndexOfASubmodule(t *testing.T) {
	r, dir := indexRepo(t)
	_, sub := indexRepo(t)
	for _, args := range [][]string{{"-c", "protocol.file.allow=always", "submodule", "--quiet", "add", sub, "sub"},
		{"commit", "-q", "-m", "sub"}} {
		if err := r.run("", args...); err != nil {
			t.Fatal(err)
		}
	}
	index := filepath.Join(dir, ".git", "modules", "sub", "index")
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "sub", "a"), later, later); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := r.Changed("HEAD"); err != nil || len(got) != 0 {
		t.Fatalf("Changed: %v, %v; want none", got, err)
	}
	if after, err := os.ReadFile(index); err != nil || !slices.Equal(before, after) {
		t.Errorf("Changed wrote the index of the submodule (%v)", err)
	}
}

// A program that ends during a comparison leaves its copy of the index: Sweep takes the old ones, not one in use.
func TestSweep(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp)
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	for name, age := range map[string]time.Duration{indexTemp + "1": 2 * time.Hour, showTemp + "1": 2 * time.Hour, indexTemp + "2": 0,
		"other": 2 * time.Hour} {
		dir := filepath.Join(tmp, name)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		put(t, dir, "index", "x")
		if err := os.Chtimes(dir, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	Sweep(now)
	left, _ := filepath.Glob(filepath.Join(tmp, "*"))
	if want := []string{filepath.Join(tmp, "other"), filepath.Join(tmp, indexTemp+"2")}; !slices.Equal(left, want) {
		t.Errorf("left %v; want %v", left, want)
	}
}

// An edit in the same moment as the commit, of the same length: only the time of the index tells git to read the file.
func TestChangedSeesAnEditAtTheCommit(t *testing.T) {
	r, dir := indexRepo(t)
	index := filepath.Join(dir, ".git", "index")
	at := time.Now().Add(-time.Minute).Truncate(time.Second)
	for _, p := range []string{filepath.Join(dir, "c"), index} {
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.run("", "update-index", "--refresh"); err != nil { // the entry of c takes the time at
		t.Fatal(err)
	}
	put(t, dir, "c", "ten")
	for _, p := range []string{filepath.Join(dir, "c"), index} {
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := r.Changed("HEAD"); err != nil || !slices.Equal(got, []string{"c"}) {
		t.Fatalf("Changed: %v, %v; want c", got, err)
	}
}

// After a clone the files are of the second of the index, and git opens each of them at each comparison. SE lets it look
// once: the next comparison of any process finds the copy, a change of each kind still shows, and the index stays.
func TestChangedSettlesANewClone(t *testing.T) {
	r, dir := indexRepo(t)
	for i := range racyMost {
		put(t, dir, "f"+strconv.Itoa(i), "one")
	}
	second := time.Now().Add(-time.Minute).Truncate(time.Second)
	for _, p := range matches(t, filepath.Join(dir, "*")) {
		if err := os.Chtimes(p, second, second); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-q", "-m", "second"}} {
		if err := r.run("", args...); err != nil {
			t.Fatal(err)
		}
	}
	index := filepath.Join(dir, ".git", "index")
	if err := os.Chtimes(index, second, second); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(index)
	if err != nil || racy(before, second, time.Now()) <= racyMost {
		t.Fatalf("%d files of the second of the index, %v", racy(before, second, time.Now()), err)
	}
	changed := func(want ...string) {
		t.Helper()
		if got, err := r.Changed("HEAD"); err != nil || !slices.Equal(got, want) {
			t.Fatalf("Changed: %v, %v; want %v", got, err, want)
		}
	}
	changed()
	copies := matches(t, index+settledMark+"*")
	if len(copies) != 1 {
		t.Fatalf("the settled copies are %v; want one", copies)
	}
	b, err := os.ReadFile(copies[0])
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(copies[0]); err != nil || racy(b, fi.ModTime(), time.Now()) != 0 {
		t.Errorf("git still opens %d files at each comparison (%v)", racy(b, fi.ModTime(), time.Now()), err)
	}
	put(t, dir, "f3", "two") // the same size
	changed("f3")
	if after, err := os.ReadFile(index); err != nil || !slices.Equal(before, after) {
		t.Errorf("Changed wrote the index (%v)", err)
	}
	if err := r.run("", "add", "f3"); err != nil { // the index is another one: the old copy does not count
		t.Fatal(err)
	}
	changed("f3")
	put(t, dir, "f3", "one")
	changed()
}

// many makes a repository with files enough to settle, all of the second of the index, some time ago.
func many(t *testing.T) (*Real, string) {
	t.Helper()
	r, dir := indexRepo(t)
	for i := range racyMost + 5 {
		put(t, dir, "f"+strconv.Itoa(i), "one")
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-q", "-m", "second"}} {
		if err := r.run("", args...); err != nil {
			t.Fatal(err)
		}
	}
	index := filepath.Join(dir, ".git", "index")
	st, err := os.Stat(index)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range matches(t, filepath.Join(dir, "*")) { // the write of the files can fall in the second before
		if err := os.Chtimes(p, st.ModTime(), st.ModTime()); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.run("", "update-index", "--refresh"); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(index, st.ModTime(), st.ModTime()); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	return r, dir
}

// The first look at a new clone is the one that settles: it is one start of git, as each later look. A start more would fall
// into the act of the agent that looks first, by chance.
func TestTheFirstLookSettlesByItself(t *testing.T) {
	r, dir := many(t)
	put(t, dir, "f3", "two") // the same size
	put(t, dir, "new", "x")
	time.Sleep(1100 * time.Millisecond) // the copy is of a later second than the edit
	index := filepath.Join(dir, ".git", "index")
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.index(); err != nil { // else the first look asks git where the repository is
		t.Fatal(err)
	}
	n := counted(t)
	for _, when := range []string{"the first look", "the next look"} {
		if got, err := r.Changed("HEAD"); err != nil || !slices.Equal(got, []string{"f3", "new"}) {
			t.Fatalf("%s: Changed: %v, %v; want f3 and new", when, got, err)
		}
		if ls := n(); len(ls) != 1 || !strings.Contains(ls[0], " status ") {
			t.Errorf("%s: %d starts of git, want one git status:\n%s", when, len(ls), strings.Join(ls, "\n"))
		}
		copies := matches(t, index+settledMark+"*")
		if len(copies) != 1 {
			t.Fatalf("%s: the settled copies are %v; want one", when, copies)
		}
		b, err := os.ReadFile(copies[0])
		if err != nil {
			t.Fatal(err)
		}
		if fi, err := os.Stat(copies[0]); err != nil || len(b) == 0 || racy(b, fi.ModTime(), time.Now()) != 0 {
			t.Errorf("%s: the copy has %d bytes, and git still opens %d files (%v)", when, len(b), racy(b, fi.ModTime(), time.Now()), err)
		}
	}
	if after, err := os.ReadFile(index); err != nil || !slices.Equal(before, after) {
		t.Errorf("the look wrote the index (%v)", err)
	}
}

// Where SE can keep no copy, the look still answers.
func TestALookWithNoPlaceForTheCopy(t *testing.T) {
	r, dir := indexRepo(t)
	put(t, dir, "b", "new")
	own, none := filepath.Join(dir, ".git", "index"), filepath.Join(t.TempDir(), "none", "index")
	got, err := r.now(r.settling([]string{"GIT_INDEX_FILE=" + own}, own, none, none+settledMark))
	if err != nil || !got.sure || !slices.Equal(got.changed, []string{"b"}) {
		t.Fatalf("the look says %+v, %v; want b", got, err)
	}
}

// A copy can settle as soon as the clock that stamps files is in a later second than the index: the first look of a session
// comes in the second after a clone, and one that settles nothing lets the next one read each file again.
func TestWhenACopyCanSettle(t *testing.T) {
	index := time.Unix(1000, int64(300*time.Millisecond))
	for _, c := range []struct {
		now  time.Time
		want bool
	}{
		{time.Unix(1000, int64(990*time.Millisecond)), false},
		{time.Unix(1001, 0), false}, // the clock that stamps files can be behind
		{time.Unix(1001, int64(clockStep)), true},
		{time.Unix(999, 0), false},
	} {
		if got := laterSecond(index, c.now); got != c.want {
			t.Errorf("at %v: %v; want %v", c.now, got, c.want)
		}
	}
}

// The git status that settles must not write the index of a submodule either.
func TestTheFirstLookLeavesTheIndexOfASubmodule(t *testing.T) {
	r, dir := many(t)
	_, sub := indexRepo(t)
	for _, args := range [][]string{{"-c", "protocol.file.allow=always", "submodule", "--quiet", "add", sub, "sub"}, {"commit", "-q", "-m", "sub"}} {
		if err := r.run("", args...); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-time.Minute).Truncate(time.Second)
	for i := range racyMost + 5 {
		if err := os.Chtimes(filepath.Join(dir, "f"+strconv.Itoa(i)), old, old); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.run("", "update-index", "--refresh"); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(dir, ".git", "index"), old, old); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond)
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "sub", "a"), later, later); err != nil {
		t.Fatal(err)
	}
	index := filepath.Join(dir, ".git", "modules", "sub", "index")
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := r.Changed("HEAD"); err != nil || len(got) != 0 {
		t.Fatalf("Changed: %v, %v; want none", got, err)
	}
	if after, err := os.ReadFile(index); err != nil || !slices.Equal(before, after) {
		t.Errorf("the look wrote the index of the submodule (%v)", err)
	}
	if n := len(matches(t, filepath.Join(dir, ".git", "index"+settledMark+"*"))); n != 1 {
		t.Errorf("%d settled copies; want one", n)
	}
}

// SE keeps no copy of the index with a file whose next change can have the same time: by the time of its change, and, as
// Windows has none, by that of its last write. A file of the future does not count: git opens it each time.
func TestAYoungFileKeepsNoCopy(t *testing.T) {
	start := time.Unix(1000, 0)
	for _, c := range []struct {
		changed, written uint32
		want             bool
	}{{999, 999, false}, {1000, 900, true}, {500, 1000, true}, {500, 1001, true}, {500, 5000, false}} {
		b := make([]byte, 12+64)
		copy(b, "DIRC")
		binary.BigEndian.PutUint32(b[4:], 2)
		binary.BigEndian.PutUint32(b[8:], 1)
		binary.BigEndian.PutUint32(b[12:], c.changed)
		binary.BigEndian.PutUint32(b[20:], c.written)
		b[12+61], b[12+62] = 1, 'f'
		if got := young(b, start, time.Unix(1001, 0)); got != c.want {
			t.Errorf("changed at %d, written at %d: %v; want %v", c.changed, c.written, got, c.want)
		}
	}
}

// oldTime gives the file f3 of dir another text of the same size, and the time it had.
func oldTime(t *testing.T, dir string) {
	t.Helper()
	f := filepath.Join(dir, "f3")
	st, err := os.Stat(f)
	if err != nil {
		t.Fatal(err)
	}
	put(t, dir, "f3", "two")
	if err := os.Chtimes(f, st.ModTime(), st.ModTime()); err != nil {
		t.Fatal(err)
	}
}

// changeTime says whether git knows the time of a change here, by an edit that sets the old time back: Git for Windows has
// the time of the creation in its place, and shows such an edit to nobody once it wrote its index.
func changeTime(t *testing.T) bool {
	t.Helper()
	r, dir := many(t)
	if err := r.run("", "update-index", "-q", "--refresh", "--force-write-index"); err != nil {
		t.Fatal(err)
	}
	oldTime(t, dir)
	got, err := r.git("", "diff", "--name-only", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(got) == "f3"
}

// An edit that keeps the size and sets the old time back shows in the time of the change, also in the second in which
// SE made its copy, and where the person told git not to look at that time: git opens the file in the person's index. Where
// git has no such time, the copy hides what git itself hides.
func TestChangedSeesAnEditWithTheOldTime(t *testing.T) {
	known, want := changeTime(t), []string{"f3"}
	if !known {
		want = nil
	}
	for _, set := range []string{"core.checkStat=default", "core.trustctime=false"} {
		r, dir := many(t)
		k, v, _ := strings.Cut(set, "=")
		if err := r.run("", "config", k, v); err != nil {
			t.Fatal(err)
		}
		f := filepath.Join(dir, "f3")
		st, err := os.Stat(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(f, st.ModTime(), st.ModTime()); err != nil { // the time of its change is now
			t.Fatal(err)
		}
		if got, err := r.Changed("HEAD"); err != nil || len(got) > 0 {
			t.Fatalf("%s: Changed: %v, %v; want none", set, got, err)
		}
		for _, p := range matches(t, filepath.Join(dir, ".git", "index"+settledMark+"*")) {
			if fi, err := os.Stat(p); known && (err != nil || fi.Size() > 0) {
				t.Errorf("%s: SE kept a copy in the second of a change (%v)", set, err)
			}
		}
		oldTime(t, dir)
		if got, err := r.Changed("HEAD"); err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: Changed: %v, %v; want %v, as git shows it", set, got, err, want)
		}
	}
}

// Git cannot trust a file whose time is in the future, whatever SE does. A comparison then costs what it did before SE
// had the copy: it does not try again and again.
func TestChangedDoesNotSettleFilesOfTheFuture(t *testing.T) {
	r, dir := many(t)
	later := time.Now().Add(24 * time.Hour)
	for _, p := range matches(t, filepath.Join(dir, "*")) {
		if err := os.Chtimes(p, later, later); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.run("", "update-index", "--refresh"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	trace := filepath.Join(t.TempDir(), "trace")
	r.Env = append(r.Env, "GIT_TRACE="+trace)
	for range 3 {
		if got, err := r.Changed("HEAD"); err != nil || len(got) > 0 {
			t.Fatalf("Changed: %v, %v; want none", got, err)
		}
	}
	b, err := os.ReadFile(trace)
	if n := bytes.Count(b, []byte(": git status")); err != nil || n != 3 {
		t.Fatalf("%d comparisons in the trace, %v; want 3", n, err)
	}
	if n := bytes.Count(b, []byte(": git update-index")); n > 0 {
		t.Errorf("SE settled %d times; want none", n)
	}
}

func matches(t *testing.T, glob string) []string {
	t.Helper()
	ps, err := filepath.Glob(glob)
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

// A file that a merge could not join is unmerged until somebody adds it, whatever its text says.
func TestUnmergedUntilItIsAdded(t *testing.T) {
	r, dir := indexRepo(t)
	run(t, dir, "checkout", "-q", "-b", "side")
	put(t, dir, "a", "side")
	run(t, dir, "commit", "-q", "-am", "side")
	run(t, dir, "checkout", "-q", "-")
	put(t, dir, "a", "mine")
	run(t, dir, "commit", "-q", "-am", "mine")
	is := func(when string, want ...string) {
		t.Helper()
		if got, err := r.Unmerged(); err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: %q %v; want %q", when, got, err, want)
		}
	}
	is("before the merge")
	if err := r.run("", "merge", "-q", "side"); err == nil {
		t.Fatal("the merge has no conflict")
	}
	is("after the merge", "a")
	put(t, dir, "a", "both")
	is("solved, and not added", "a")
	run(t, dir, "add", "a")
	is("added")
}
