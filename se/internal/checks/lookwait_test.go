package checks

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/cli"
	"se/internal/io/clock"
	"se/internal/items"
)

// looking is a project whose text R1 changed, while the owner makes the look at the test of R1: that look waits for goOn.
func looking(t *testing.T) (w *owned, goOn func()) {
	t.Helper()
	return lookingAt(t, func(w *owned, hold *func()) { w.git.hold.Store(hold) })
}

// lookingAt is looking with a look that waits where at puts its hold.
func lookingAt(t *testing.T, at func(w *owned, hold *func())) (w *owned, goOn func()) {
	t.Helper()
	w = newOwned(t, map[string]string{"docs/requirements.md": "- R1: a day costs at most 15 euros\n",
		"tests/test_fee.py": "# serves: R1\ndef test_max():\n    assert fee(24) == 15\n"})
	began, release := make(chan struct{}), make(chan struct{})
	hold := func() {
		at(w, nil) // the looks after it go on, as that of a command
		close(began)
		<-release
	}
	at(w, &hold)
	_ = w.disk().Seed("docs/requirements.md", []byte("- R1: a day costs at most 20 euros\n"))
	w.src.Emit("docs/requirements.md")
	w.until("a look begins", func() bool {
		select {
		case <-began:
			return true
		default:
			return false
		}
	})
	goOn = sync.OnceFunc(func() { close(release) })
	t.Cleanup(goOn) // the end of the owner waits for the look
	return w, goOn
}

// until moves the clock until ok. The wait is a hang guard. The steps grow: on a busy machine a look takes long on this clock, and the owner
// rests lookRest times as long after it.
func (w *owned) until(what string, ok func() bool) {
	w.t.Helper()
	for i := range 5000 {
		if ok() {
			return
		}
		w.x.Clock.(*clock.Fake).Advance(items.Window * time.Duration(1+i/100))
		time.Sleep(time.Millisecond)
	}
	w.t.Fatalf("it does not come so far that %s", what)
}

// leftOut says whether the open findings say that the rule of the looks did not check.
func (w *owned) leftOut() bool {
	return strings.Contains(Findings(w.x, []string{"--open"}).Result, lookRule+" not checked: the look at what rests on a changed text")
}

const theLook = lookRule + " tests/test_fee.py"

// chk-027: the look at what rests on a changed text can take minutes, on a long history. An ask for one file does not wait for its
// end: the hub ends a part that does not come back within its limit, and the look then begins from its start. While the look
// goes on, its rule counts as not checked; at its end its finding is open.
func TestAnAskDoesNotWaitForTheLook(t *testing.T) {
	w, goOn := looking(t)
	answered := make(chan bool, 1)
	go func() { _, ok := asked(w.x, "", []string{"docs/requirements.md"}, false); answered <- ok }()
	select {
	case ok := <-answered:
		if !ok {
			t.Error("the ask got no answer while the owner looks")
		}
	case <-time.After(3 * time.Second):
		t.Error("the ask for one file waits for the end of the look")
	}
	w.until("the look counts as not checked", w.leftOut)
	goOn()
	w.until("the look is open", func() bool { return !w.leftOut() && slices.Contains(w.open(), theLook) })
}

// A person who asks for the check of all while the look takes long gets the whole answer: the command looks itself.
func TestTheCheckOfAllHasTheLooksWhileTheOwnerLooks(t *testing.T) {
	w, goOn := looking(t)
	defer goOn()
	got := make(chan string, 1)
	go func() { got <- Check(w.x, []string{"--all"}).Result }()
	w.until("se check --all answers", func() bool {
		select {
		case text := <-got:
			if !strings.Contains(text, lookRule) {
				t.Errorf("se check --all: %q; want the open look", text)
			}
			return true
		default:
			return false
		}
	})
}

// A file that changes during a look: what the look saw is not kept, and the owner looks again at the files as they are.
func TestALookAtOldFilesIsNotKept(t *testing.T) {
	w, goOn := looking(t)
	_ = w.disk().Seed("tests/test_fee.py", []byte("# serves: R1\ndef test_max():\n    assert fee(24) == 20\n"))
	w.src.Emit("tests/test_fee.py")
	if _, ok := asked(w.x, "", []string{"tests/test_fee.py"}, false); !ok {
		t.Fatal("the ask got no answer while the owner looks")
	}
	was := w.git.n.Load()
	goOn()
	w.until("the owner looks again", func() bool { return w.git.n.Load() > was })
	w.until("the looks are known", func() bool { return !w.leftOut() && LookText(w.x) == "" })
	if got := w.open(); len(got) != 0 {
		t.Errorf("the open findings are %v; want none, for the test followed", got)
	}
}

// A command that checked one file itself made no look, so the owner's own stands: else each such command costs a look at the
// whole project.
func TestARunOverOneFileCostsNoLook(t *testing.T) {
	w, goOn := looking(t)
	goOn()
	w.until("the look is open", func() bool { return slices.Contains(w.open(), theLook) })
	w.until("the owner rests", func() bool { return LookText(w.x) != "" })
	was := w.git.n.Load()
	if _, err := paths(w.x, "", []string{"tests/test_fee.py"}, false, false); err != nil {
		t.Fatal(err)
	}
	w.until("the owner took the word of the command", func() bool {
		w.o.besides.Lock()
		defer w.o.besides.Unlock()
		return len(w.o.theirs) == 0
	})
	if LookText(w.x) == "" || w.git.n.Load() != was {
		t.Errorf("after the command the owner compared the files %d times more; want 0, and the look still open", w.git.n.Load()-was)
	}
}

// The walk over the commits asks for the places of a node at each commit, so they are worked out once: with 300 looks, 600 commits
// and 300 changed files they were 97 of 100 parts of the time of a look.
func TestThePlacesOfANodeAreWorkedOutOnce(t *testing.T) {
	h := &past{changed: []string{"a_test.go", "b_test.go", "c.go"}, held: map[string][]string{}}
	n := Node{ID: "a_test.go::TestA", Path: "a_test.go", Kind: kindTest}
	first := h.places(n)
	h.changed = nil
	if again := h.places(n); !slices.Equal(first, []string{"a_test.go", "b_test.go"}) || !slices.Equal(first, again) {
		t.Errorf("the places are %v, then %v; want the two test files, worked out once", first, again)
	}
}

// Someone saves a test file during each look, for an hour. What the look saw of the other files is kept, so its finding is open
// meanwhile, with the rule as not checked. And the background rests between its looks: a look at each change is a core at full load
// for as long as the work goes on.
func TestTheLooksAreToldWhileFilesChange(t *testing.T) {
	const slow = 45 * time.Second
	w := newOwned(t, map[string]string{"docs/requirements.md": "- R1: a day costs at most 15 euros\n- R2: an hour costs 2 euros\n",
		"tests/test_fee.py": "# serves: R1\ndef test_max():\n    assert fee(24) == 15\n", "tests/test_hour.py": ""})
	c := w.x.Clock.(*clock.Fake)
	var looks atomic.Int32
	save := func(n int) {
		_ = w.disk().Seed("tests/test_hour.py", []byte(fmt.Sprintf("# serves: R2\ndef test_hour():\n    assert fee(1) == %d\n", n)))
		w.src.Emit("tests/test_hour.py")
		if _, ok := asked(w.x, "", []string{"tests/test_hour.py"}, false); !ok { // the hook after an edit
			t.Error("the ask got no answer")
		}
	}
	during := func() {
		save(-int(looks.Add(1)))
		c.Advance(slow)
	}
	w.git.hold.Store(&during)
	_ = w.disk().Seed("docs/requirements.md", []byte("- R1: a day costs at most 20 euros\n- R2: an hour costs 2 euros\n"))
	w.src.Emit("docs/requirements.md")
	w.until("the look is open while the next change waits", func() bool { return w.leftOut() && slices.Contains(w.open(), theLook) })
	for n := range 360 {
		save(n)
		c.Advance(10 * time.Second)
		time.Sleep(time.Millisecond)
	}
	w.git.hold.Store(nil)
	w.until("all is known once the work rests", func() bool { return !w.leftOut() && slices.Contains(w.open(), theLook) })
	if n, most := int(looks.Load()), int(time.Hour/(lookRest*slow))+2; n < 2 || n > most {
		t.Errorf("%d looks in an hour of changes; want 2 to %d", n, most)
	}
}

// A person closes a look while an older one runs, which read the history before. An ask that comes then gets the looks as they are
// after the commit.
func TestAnAskAfterACommitGetsNoOlderLook(t *testing.T) {
	w, goOn := lookingAt(t, func(w *owned, hold *func()) {
		w.git.read.Store(nil)
		if hold != nil { // the look reads the log since the last push after its compare
			first := func() { w.git.hold.Store(nil); w.git.read.Store(hold) }
			w.git.hold.Store(&first)
		}
	})
	if a := Fits(w.x, []string{"test_max", "--why", "the cap is the same"}); a.Kind != cli.Done {
		t.Fatalf("se fits: %+v", a)
	}
	got := make(chan Result, 1)
	go func() { res, _ := asked(w.x, "", nil, true); got <- res }()
	for asks := false; !asks; time.Sleep(time.Millisecond) { // the clock stands: the ask waits until the look ends
		w.o.mu.Lock()
		asks = w.o.anew
		w.o.mu.Unlock()
	}
	goOn()
	if res := <-got; slices.Contains(words(res.Found), theLook) {
		t.Error("the answer has a look that the commit before the ask closed")
	}
	w.until("the look is closed", func() bool { return !w.leftOut() && !slices.Contains(w.open(), theLook) })
}

// A file changed during a look, so the rule counts as not checked until the next one. That one ends at the moment when the owner stops
// to wait for it: the rule then counts as checked. Nothing else wakes the owner, so the finding would stay until the next change.
func TestALookThatEndsWithTheWaitForItIsKnown(t *testing.T) {
	w, goOn := looking(t)
	_ = w.disk().Seed("tests/test_fee.py", []byte("# serves: R1\ndef test_max():\n    assert fee(24) == 20\n"))
	w.src.Emit("tests/test_fee.py")
	if _, ok := asked(w.x, "", []string{"tests/test_fee.py"}, false); !ok {
		t.Fatal("the ask got no answer while the owner looks")
	}
	w.x.Clock.(*clock.Fake).Advance(allWait) // the rest after a look is as long as the look
	goOn()
	for over := false; !over; time.Sleep(time.Millisecond) { // the clock stands: the owner rests before the next look
		w.o.mu.Lock()
		over = w.o.looking == nil
		w.o.mu.Unlock()
	}
	began, release := make(chan struct{}), make(chan struct{})
	hold := func() { w.git.hold.Store(nil); close(began); <-release }
	w.git.hold.Store(&hold)
	second := sync.OnceFunc(func() { close(release) })
	t.Cleanup(second)
	for begun := false; !begun; { // the clock moves by the rest alone, so the wait for the next look has its whole time
		w.x.Clock.(*clock.Fake).Advance(lookRest * allWait)
		select {
		case <-began:
			begun = true
		case <-time.After(time.Second):
		}
	}
	w.o.mu.Lock() // both wait for the lock: first the end of the look, then the owner
	second()
	time.Sleep(50 * time.Millisecond)
	w.x.Clock.(*clock.Fake).Advance(allWait)
	time.Sleep(50 * time.Millisecond)
	w.o.mu.Unlock()
	w.until("the look is known", func() bool { return !w.leftOut() })
}

// A text goes back while a look runs, and comes again before the next look: the disturbed look compared other bytes, so it is no word on
// this text. Else "0 findings" stays until the next commit.
func TestALookAtOtherBytesIsNoWordOnTheText(t *testing.T) {
	w, goOn := looking(t)
	write := func(euros string) {
		_ = w.disk().Seed("docs/requirements.md", []byte("- R1: a day costs at most "+euros+" euros\n"))
		w.src.Emit("docs/requirements.md")
		if _, ok := asked(w.x, "", []string{"docs/requirements.md"}, false); !ok {
			t.Fatal("the ask got no answer")
		}
	}
	write("15")
	w.x.Clock.(*clock.Fake).Advance(allWait) // the rest after a look is as long as the look
	goOn()
	for over := false; !over; time.Sleep(time.Millisecond) {
		w.o.mu.Lock()
		over = w.o.looking == nil
		w.o.mu.Unlock()
	}
	write("20")
	w.until("the look is open", func() bool { return !w.leftOut() && slices.Contains(w.open(), theLook) })
}
