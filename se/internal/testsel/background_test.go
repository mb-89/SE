package testsel

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/msg"
)

// settingsOf gives a value of settings/effective with the pairs key, value, source.
func settingsOf(kvs ...string) sio.Value {
	v := sio.Value{Name: SettingsName, Provided: true}
	for i := 0; i+2 < len(kvs); i += 3 {
		v.Messages = append(v.Messages, &msg.Settings{Stamp: msg.Stamp{Type: "settings", V: 1}, Key: kvs[i],
			Value: kvs[i+1], Origin: kvs[i+2], By: "person"})
	}
	return v
}

// bg is a background element on the Go world of select_test.go.
type bg struct {
	t    *testing.T
	b    *Background
	tree *files.Fake
	p    *programs.Fake
	c    *clock.Fake
}

func newBG(t *testing.T) *bg {
	x, tree, p, c := goWorld(t)
	return &bg{t: t, b: NewBackground(x), tree: tree, p: p, c: c}
}

// edit changes the content of the file path; each call gives new content.
func (w *bg) edit(path string) {
	w.t.Helper()
	pkg := path[:strings.Index(path, "/")]
	if err := w.tree.Seed(path, []byte("package "+pkg+"\n\n// at "+w.c.Now().String()+"\n")); err != nil {
		w.t.Fatal(err)
	}
}

// minutes makes a look at each of the next n minutes and gives the minute (from the start) of each Detach.
func (w *bg) minutes(m Mode, from, n int, edits map[int][]string) []int {
	w.t.Helper()
	var at []int
	for i := from; i < from+n; i++ {
		for _, p := range edits[i] {
			w.edit(p)
		}
		before := len(w.p.Detached)
		w.b.Minute(m)
		if len(w.p.Detached) > before {
			at = append(at, i)
		}
		w.c.Advance(time.Minute)
	}
	return at
}

var on = ReadMode(settingsOf(BackgroundKey, "on", "project"))

// B-1, the card's first setting: project on; an edit opens TestB; after 5 quiet minutes se test starts it.
func TestBackgroundOnQuiet(t *testing.T) {
	w := newBG(t)
	at := w.minutes(on, 0, 7, map[int][]string{0: {"c/c.go"}})
	if !slices.Equal(at, []int{5}) || !slices.Equal(w.p.Detached[0], []string{"test", "b/b_test.go::TestB"}) {
		t.Fatalf("runs at minutes %v: %v; want one run at minute 5 of b/b_test.go::TestB", at, w.p.Detached)
	}
}

// B-2, the card's second setting: default off; the edit gives the finding, no line and no run.
func TestBackgroundOff(t *testing.T) {
	w := newBG(t)
	off := ReadMode(settingsOf(BackgroundKey, "off", "default"))
	if at := w.minutes(off, 0, 7, map[int][]string{0: {"c/c.go"}}); len(at) != 0 {
		t.Fatalf("off: runs at minutes %v; want none", at)
	}
	found, line := AfterChange(w.b.x, "", "c/c.go")
	if len(found) != 1 || found[0].Path != "b/b_test.go" || line != "" {
		t.Fatalf("off: %+v %q; want the finding of TestB and no line", found, line)
	}
	if l := on.Line(2); l != "tests: 2 open, run in the background when quiet for 5 min" {
		t.Fatalf("on: the line is %q", l)
	}
}

// B-3: a session value of tests.background is ignored, with a note that names the project setting.
func TestSessionValueIgnored(t *testing.T) {
	w := newBG(t)
	m := ReadMode(settingsOf(BackgroundKey, "on", "session"))
	if at := w.minutes(m, 0, 7, map[int][]string{0: {"c/c.go"}}); len(at) != 0 {
		t.Fatalf("session on: runs at minutes %v; want none", at)
	}
	if !strings.Contains(m.Line(1), "tests.background is a project setting; the session value is ignored") {
		t.Fatalf("the note: %q", m.Line(1))
	}
}

// B-4: the tests of the change have a kept pass: nothing is open, nothing runs.
func TestNoOpenTestsNoRun(t *testing.T) {
	w := newBG(t)
	w.edit("c/c.go")
	w.p.TeachProgram("go", func(args []string, _ string) sio.Result {
		return sio.Result{Stdout: `{"Action":"pass","Package":"m/b","Test":"TestB"}` + "\n"}
	})
	if Test(w.b.x, nil, nil); len(Pending(w.b.x, "c/c.go")) != 0 {
		t.Fatal("se test kept no pass for TestB")
	}
	if at := w.minutes(on, 0, 7, nil); len(at) != 0 {
		t.Fatalf("kept pass: runs at minutes %v; want none", at)
	}
}

// failing is a programs door whose Detach fails.
type failing struct{ *programs.Fake }

func (failing) Detach([]string) error { return errors.New("no se program beside the hub") }

// B-5: a run that does not start gives a finding with the remedy se test, and is tried again at the next minute.
func TestDetachFails(t *testing.T) {
	x, tree, p, c := goWorld(t)
	x.Programs = failing{p}
	b := NewBackground(x)
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	b.Minute(on)
	c.Advance(5 * time.Minute)
	ids, fs := b.Minute(on)
	if len(ids) != 0 || len(fs) != 1 || fs[0].Rule != BackgroundRule || fs[0].Remedy != "se test" ||
		!strings.Contains(fs[0].Cause, "no se program beside the hub") {
		t.Fatalf("%v %+v; want no run and one finding with the remedy se test", ids, fs)
	}
	if _, fs := b.Minute(on); len(fs) != 1 {
		t.Fatalf("the next minute: %+v; want the start tried again", fs)
	}
}

// B-6: edits at minutes 0, 3 and 6 keep the run back until minute 11.
func TestNotWhileWorking(t *testing.T) {
	w := newBG(t)
	if at := w.minutes(on, 0, 13, map[int][]string{0: {"c/c.go"}, 3: {"c/c.go"}, 6: {"c/c.go"}}); !slices.Equal(at, []int{11}) {
		t.Fatalf("runs at minutes %v; want [11]", at)
	}
}

// B-7: TestB builds from b and c. c is quiet, b changed 2 minutes ago: TestB waits for b.
func TestBusySecondInput(t *testing.T) {
	w := newBG(t)
	at := w.minutes(on, 0, 10, map[int][]string{0: {"c/c.go"}, 4: {"b/b.go"}})
	if !slices.Equal(at, []int{9}) {
		t.Fatalf("runs at minutes %v; want [9], 5 minutes after the edit of b", at)
	}
}

// B-8: an edit by hand (no edit event, only new content) starts the wait again.
func TestHandEditCounts(t *testing.T) {
	w := newBG(t)
	w.edit("c/c.go")
	at := w.minutes(on, 0, 10, map[int][]string{4: {"c/c.go"}})
	if !slices.Equal(at, []int{9}) {
		t.Fatalf("runs at minutes %v; want [9]", at)
	}
}

// B-9: the test stays open after its run; later minutes start nothing for the same state of its inputs.
func TestOnceForOneState(t *testing.T) {
	w := newBG(t)
	if at := w.minutes(on, 0, 12, map[int][]string{0: {"c/c.go"}}); !slices.Equal(at, []int{5}) {
		t.Fatalf("runs at minutes %v; want [5] only", at)
	}
	if at := w.minutes(on, 12, 7, map[int][]string{12: {"c/c.go"}}); !slices.Equal(at, []int{17}) {
		t.Fatalf("after a new edit: runs at minutes %v; want [17]", at)
	}
}

// B-10: tests.quiet 10 in the project: no run at 5 minutes, a run at 10.
func TestQuietSetting(t *testing.T) {
	w := newBG(t)
	m := ReadMode(settingsOf(BackgroundKey, "on", "project", QuietKey, "10", "project"))
	if at := w.minutes(m, 0, 12, map[int][]string{0: {"c/c.go"}}); !slices.Equal(at, []int{10}) {
		t.Fatalf("runs at minutes %v; want [10]", at)
	}
	for _, bad := range []string{"0", "121", "soon"} {
		if q := ReadMode(settingsOf(QuietKey, bad, "project")).Quiet; q != DefaultQuiet {
			t.Fatalf("tests.quiet %s gives %v; want the default", bad, q)
		}
	}
}

// B-11: while no writer answers settings/effective, the project file se.yaml gives the mode; the edit's line says
// when its tests run.
func TestProjectFileWhenNoWriter(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	_ = tree.Seed("se.yaml", []byte("tests:\n  background: \"on\"\n  quiet: 7\n"))
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	if m := modeOf(x, sio.Value{}); !m.On || m.Quiet != 7*time.Minute {
		t.Fatalf("from se.yaml: %+v; want on, 7 min", m)
	}
	if _, line := AfterChange(x, "", "c/c.go"); line != "tests: 1 open, run in the background when quiet for 7 min" {
		t.Fatalf("the line: %q", line)
	}
}
