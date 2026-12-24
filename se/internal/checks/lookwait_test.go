package checks

import (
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

// looking is a project whose text R1 changed, while the owner makes the look at the test of R1: the Git of that look waits for goOn.
// now gives how many looks are at work in Git.
func looking(t *testing.T) (w *owned, goOn func(), now *atomic.Int32) {
	t.Helper()
	w = newOwned(t, map[string]string{"docs/requirements.md": "- R1: a day costs at most 15 euros\n",
		"tests/test_fee.py": "# serves: R1\ndef test_max():\n    assert fee(24) == 15\n"})
	began, release, now := make(chan struct{}, 100), make(chan struct{}), new(atomic.Int32)
	hold := func() {
		now.Add(1)
		defer now.Add(-1)
		began <- struct{}{}
		<-release
	}
	w.git.hold.Store(&hold)
	_ = w.disk().Seed("docs/requirements.md", []byte("- R1: a day costs at most 20 euros\n"))
	w.src.Emit("docs/requirements.md")
	w.until("a look begins", func() bool { return len(began) > 0 })
	goOn = sync.OnceFunc(func() { close(release) })
	t.Cleanup(goOn) // the end of the owner waits for the look
	return w, goOn, now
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

const theLook = lookRule + " tests/test_fee.py"

// chk-027: the Git of a look can be slow. No ask waits for it: the hub ends a part that does not come back within its limit, and the look
// then begins from its start. An ask for a file and one for the trace get their answer, and one for all hears that the looks are not
// known yet. Only one look is at work, however many ask.
func TestNoAskWaitsForTheLook(t *testing.T) {
	w, goOn, now := looking(t)
	for name, args := range map[string]map[string]any{"a file": {"paths": []string{"docs/requirements.md"}}, "the trace": {"trace": true}, "all": {"all": true}, "the looks": {"looks": true}} {
		got := make(chan Result, 1)
		go func() {
			res, err := items.AskRecord[Result](w.x.Hub, cli.ModuleName, "", RunName, args)
			if err != nil {
				t.Errorf("the ask for %s: %v", name, err)
			}
			got <- res
		}()
		late := time.After(3 * time.Second)
		for done := false; !done; {
			select {
			case res := <-got:
				if later := name == "all" || name == "the looks"; (res.Due > 0) != later || name == "the trace" && len(res.Nodes) == 0 {
					t.Errorf("the ask for %s: %+v", name, res)
				}
				done = true
			case <-late:
				t.Fatalf("the ask for %s waits for the end of the look", name)
			case <-time.After(time.Millisecond):
				w.x.Clock.(*clock.Fake).Advance(items.Window)
			}
		}
		if n := now.Load(); n != 1 {
			t.Errorf("after the ask for %s %d looks are at work; want 1", name, n)
		}
	}
	goOn()
	w.until("the look is open", func() bool { return slices.Contains(w.open(), theLook) })
	if text := LookText(w.x); !strings.Contains(text, "test_max") {
		t.Errorf("the prompt says %q", text)
	}
}

// A person who asks for the check of all while the look takes long gets the whole answer: the command looks itself.
func TestTheCheckOfAllHasTheLooksWhileTheOwnerLooks(t *testing.T) {
	w, goOn, _ := looking(t)
	defer goOn()
	held := w.git.hold.Swap(nil) // the command's own Git answers
	defer w.git.hold.Store(held)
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

// A file changes during a look, and an ask takes the change in: what the look saw is not kept, and the owner looks again.
func TestALookAtOldFilesIsNotKept(t *testing.T) {
	w, goOn, _ := looking(t)
	_ = w.disk().Seed("tests/test_fee.py", []byte("# serves: R1\ndef test_max():\n    assert fee(24) == 20\n"))
	w.src.Emit("tests/test_fee.py")
	if _, ok := asked(w.x, "", []string{"tests/test_fee.py"}, false); !ok {
		t.Fatal("the ask got no answer while the owner looks")
	}
	if _, err := items.AskRecord[Result](w.x.Hub, cli.ModuleName, "", RunName, map[string]any{"trace": true}); err != nil { // the graph of the new text
		t.Fatal(err)
	}
	again, release := make(chan struct{}, 100), make(chan struct{})
	hold := func() { again <- struct{}{}; <-release }
	end := sync.OnceFunc(func() { close(release) })
	t.Cleanup(end)
	w.git.hold.Store(&hold)
	goOn()
	w.until("the owner looks again", func() bool { return len(again) > 0 })
	if got := w.open(); slices.Contains(got, theLook) {
		t.Errorf("between the looks the open findings are %v: the look at the old text is kept", got)
	}
	end()
	w.wait()
	if got := w.open(); len(got) != 0 {
		t.Errorf("the open findings are %v; want none, for the test followed", got)
	}
}

// A look that breaks runs beside the asks, so it must end nothing but itself: the owner goes on to answer, and looks again.
func TestALookThatBreaksEndsNothing(t *testing.T) {
	w, goOn, _ := looking(t)
	broken := make(chan struct{}, 100)
	hold := func() { broken <- struct{}{}; panic("planted") }
	w.git.hold.Store(&hold)
	goOn() // the look goes on to its next question to Git
	_ = w.disk().Seed("docs/requirements.md", []byte("- R1: a day costs at most 25 euros\n"))
	w.src.Emit("docs/requirements.md")
	w.until("a look breaks", func() bool { return len(broken) > 0 })
	if _, ok := asked(w.x, "", []string{"docs/requirements.md"}, false); !ok {
		t.Error("the owner gives no answer after a look that broke")
	}
	w.git.hold.Store(nil)
	_ = w.disk().Seed("docs/requirements.md", []byte("- R1: a day costs at most 30 euros\n"))
	w.src.Emit("docs/requirements.md")
	w.until("the owner looks again", func() bool { return slices.Contains(w.open(), theLook) })
}
