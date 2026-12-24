package checks

import (
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/items"
)

// looking is a project whose text R1 changed, while the owner makes the look at the test of R1: that look waits for goOn.
func looking(t *testing.T) (w *owned, goOn func()) {
	t.Helper()
	w = newOwned(t, map[string]string{"docs/requirements.md": "- R1: a day costs at most 15 euros\n",
		"tests/test_fee.py": "# serves: R1\ndef test_max():\n    assert fee(24) == 15\n"})
	began, release := make(chan struct{}), make(chan struct{})
	hold := func() {
		w.git.hold.Store(nil) // the looks after it go on, as that of a command
		close(began)
		<-release
	}
	w.git.hold.Store(&hold)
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
	return w, func() { close(release) }
}

// until moves the clock until ok. The wait is a hang guard.
func (w *owned) until(what string, ok func() bool) {
	w.t.Helper()
	for range 5000 {
		if ok() {
			return
		}
		w.x.Clock.(*clock.Fake).Advance(items.Window)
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
