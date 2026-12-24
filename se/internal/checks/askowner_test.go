package checks

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/items"
	"se/internal/msg"
)

// slowFiles is a disk on which each read of a code file takes a while: 100 ms, as with a virus scanner. After most reads it
// is quick, so that a command that never ends fails its test and does not hang it.
type slowFiles struct {
	sio.Files
	clock *clock.Fake
	n     int
	most  int
}

func (f *slowFiles) Read(p string) ([]byte, error) {
	if strings.HasSuffix(p, ".go") {
		if f.n++; f.n <= f.most {
			f.clock.Advance(100 * time.Millisecond)
		}
	}
	return f.Files.Read(p)
}

// Q21: where the index follows no file, each ask of the owner takes in every file that is not committed. On a slow disk the
// owner cannot look at all of them in the time of one ask. se check --all still ends: an ask that goes on takes no change in.
func TestCheckAllEndsWhereEachAskTakesLong(t *testing.T) {
	fs := map[string]string{}
	for i := range 3 * passBatch {
		fs[fmt.Sprintf("src/f%d.go", i)] = "package src\n"
	}
	w := unowned(t, fs, nil)
	for p := range fs {
		_ = w.disk().Seed(p, []byte("package src // not committed\n"))
	}
	slow := &slowFiles{Files: w.x.Files, clock: w.x.Clock.(*clock.Fake)}
	own := w.x
	own.Files = slow
	w.start(own)
	w.wait()
	Check(w.x, []string{"--all"}) // it knows each file now
	w.o.mu.Lock()
	slow.n, slow.most = 0, 40*len(fs)
	w.o.mu.Unlock()
	a := Check(w.x, []string{"--all"})
	w.o.mu.Lock()
	defer w.o.mu.Unlock()
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, fmt.Sprintf("checked %d files: ", len(fs)+1)) {
		t.Errorf("se check --all: %+v", a)
	}
	if slow.n > 6*len(fs) {
		t.Errorf("se check --all read %d times one of %d files: it does not end while the disk is slow", slow.n, len(fs))
	}
}

// An owner that says at each ask that files are due, and comes no further, does not hold a command: the command checks the
// files itself. One that comes further is waited for.
func TestACommandLeavesAnOwnerThatComesToNoEnd(t *testing.T) {
	for _, c := range []struct {
		name string
		due  func(ask int) int
		asks int
		text string
	}{
		{"stuck", func(int) int { return 7 }, 60, "chk-030"},
		{"up and down", func(n int) int { return 7 + n%5 }, 60, "chk-030"},
		{"slow", func(n int) int { return max(100-n, 0) }, 200, "0 findings"},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := ruleWorld(t, map[string]string{"docs/a.md": "[gone](gone.md)\n"})
			p, err := daemonOf(x.Hub).Port(Instance)
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			stop, err := p.Answer(RunName, func(ask msg.Message) ([]msg.Message, error) {
				if all, _ := ask.(*msg.Request).Args["all"].(bool); !all {
					return items.Record(RunName, Result{})
				}
				if n++; n > 1000 {
					return items.Record(RunName, Result{}) // else the test would hang
				}
				x.Clock.(*clock.Fake).Advance(allWait)
				return items.Record(RunName, Result{Due: c.due(n)})
			})
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			a := Check(x, []string{"--all"})
			if n > c.asks {
				t.Errorf("the command asked %d times; want %d at most", n, c.asks)
			}
			if !strings.Contains(a.Result, c.text) {
				t.Errorf("se check --all: %+v; want %s", a, c.text)
			}
		})
	}
}

// While no index answers, nobody knows whether the project holds an item. chk-028 then says that it did not check, as each
// other rule that asks the index does: it guesses nothing about the files of a project that may hold none.
func TestNoIndexGivesNoFindingOfEachCodeFile(t *testing.T) {
	x := ruleWorld(t, map[string]string{"src/a.go": "package src\n", "src/b.go": "package src\n"})
	x.Hub = kvHub(t)
	a := Check(x, []string{"--all"})
	if strings.Contains(a.Result, "chk-028") || !strings.Contains(fmt.Sprint(a.Warnings), "chk-028 not checked: the item index") {
		t.Errorf("se check --all with no index: %+v; want chk-028 not checked", a)
	}
}

// The first command after a start of the hub waits until the owner has looked at the project. It asks nobody twice where
// nobody checks, and leaves an owner that comes to no end.
func TestBegunWaitsForTheFirstLook(t *testing.T) {
	for _, c := range []struct {
		name  string
		due   func(ask int) int // nil: nobody answers
		begun bool
	}{
		{"soon", func(n int) int { return max(3-n, 0) }, true},
		{"at once", func(int) int { return 0 }, true},
		{"never", func(int) int { return 1 }, false},
		{"nobody", nil, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := ruleWorld(t, map[string]string{"docs/a.md": "a\n"})
			x.Hub = kvHub(t)
			n := 0
			if c.due != nil {
				p, err := daemonOf(x.Hub).Port(Instance)
				if err != nil {
					t.Fatal(err)
				}
				stop, err := p.Answer(RunName, func(msg.Message) ([]msg.Message, error) {
					n++
					return items.Record(RunName, Result{Due: c.due(n)})
				})
				if err != nil {
					t.Fatal(err)
				}
				defer stop()
			}
			from := x.Clock.Now()
			if got := Begun(x); got != c.begun {
				t.Errorf("begun: %v after %d asks; want %v", got, n, c.begun)
			}
			if took := x.Clock.Now().Sub(from); took > begunMost+begunPause || c.begun && took > time.Second || c.due == nil && took > 0 {
				t.Errorf("it waited %v", took)
			}
		})
	}
}
