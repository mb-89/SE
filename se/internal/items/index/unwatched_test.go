package index

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	sio "se/internal/io"
)

// atTheLimit is what the watcher says at the system's limit of watches.
var atTheLimit = &sio.Unwatched{Err: errors.New("no watch for vendor: no space left on device"), Remedy: "raise fs.inotify.max_user_watches"}

const unwatchedID = "itm-028@"

// While the system watches a part of the files only, each answer is still that of the files as they are, and one finding
// says why the answers are slow and what helps. It goes when all files are watched again.
func TestAPartThatIsNotWatchedIsAFinding(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", ""))
	w.commit()
	r := findingRig(t, w)
	fresh := func(want ...string) {
		t.Helper()
		if err := r.w.Fresh(); err != nil {
			t.Fatal(err)
		}
		if fs, _ := r.findings(); !slices.Equal(ids(fs), want) {
			t.Errorf("findings/items: %v; want %v", ids(fs), want)
		}
	}
	fresh()
	r.src.Blind(atTheLimit)
	fresh(unwatchedID)
	fs, _ := r.findings()
	if f := fs[unwatchedID]; f != nil && (f.Severity != "warning" || !strings.Contains(f.Cause, "vendor") || !strings.Contains(f.Remedy, "max_user_watches")) {
		t.Errorf("the finding: %+v; want a warning with the folder and the remedy", f)
	}
	said := r.w.o.Reporter.n
	edit := item("F12", "Silent", "")
	w.seed("docs/F12.md", edit) // no event tells it
	fresh(unwatchedID)
	if h, _ := r.x.Hash("docs/F12.md"); h != sum(edit) {
		t.Error("an ask got the old text of a file that is not watched")
	}
	fresh(unwatchedID)
	if n := r.w.o.Reporter.n; n != said {
		t.Errorf("the finding was written %d times more; want once", n-said)
	}
	r.src.Blind(nil)
	fresh()
}

// A lost change that is over at once, such as too many changes at a time, is no finding.
func TestALostChangeAloneIsNoFinding(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", ""))
	w.commit()
	r := findingRig(t, w)
	r.src.Lose(errors.New("overflow"))
	r.burst()
	if fs, _ := r.findings(); len(fs) > 0 {
		t.Errorf("findings/items: %v; want none", ids(fs))
	}
}

// A watcher that does not open gives the finding too, until one opens that follows all.
func TestAWatcherThatDoesNotOpenIsAFinding(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", ""))
	w.commit()
	x, _ := w.start()
	open := func() (sio.Watcher, error) { return nil, atTheLimit }
	r := watchAgain(t, w, x, openReporter(t, w), open)
	_ = r.src.Close()
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) { // a hang guard only
		r.clock.Advance(openWait)
		if fs, _ := r.findings(); fs[unwatchedID] != nil {
			return
		}
		if time.Now().After(end) {
			t.Fatal("no finding says that the files are not watched")
		}
	}
}

// Asks that come while all changes are read again share the next read: each still gets the files as they were when it asked.
func TestAsksShareAFullRead(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", ""))
	w.commit()
	r := newRig(t, w)
	r.src.Blind(atTheLimit)
	done := make(chan error, 3)
	ask := func() { done <- r.w.Fresh() }
	queued := func(n int) {
		t.Helper()
		for end := time.Now().Add(5 * time.Second); len(r.src.Changes()) != n; time.Sleep(time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("%d changes wait; want %d", len(r.src.Changes()), n)
			}
		}
	}
	r.w.flushing.Lock() // the first read runs
	goOn := sync.OnceFunc(r.w.flushing.Unlock)
	t.Cleanup(goOn) // before the close of the watcher
	if err := r.src.Mark(99); err != nil {
		t.Fatal(err)
	}
	queued(0)
	for range 3 {
		go ask()
	}
	queued(6)
	goOn()
	for range 3 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	if n := len(r.bursts); n > 2 {
		t.Errorf("a read and the 3 asks after it read all changes %d times; want 2", n)
	}
}
