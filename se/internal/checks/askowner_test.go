package checks

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"se/internal/checks/finds"
	"se/internal/checks/looks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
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
			p, err := daemonOf(x.Hub).Port(finds.Instance)
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			stop, err := p.Answer(looks.RunName, func(ask msg.Message) ([]msg.Message, error) {
				if all, _ := ask.(*msg.Request).Args["all"].(bool); !all {
					return items.Record(looks.RunName, Result{})
				}
				if n++; n > 1000 {
					return items.Record(looks.RunName, Result{}) // else the test would hang
				}
				x.Clock.(*clock.Fake).Advance(allWait)
				return items.Record(looks.RunName, Result{Reply: looks.Reply{Due: c.due(n)}})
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
		lost  func(ask int) string
		begun bool
		why   string
		most  time.Duration
	}{
		{"soon", func(n int) int { return max(3-n, 0) }, nil, true, "", time.Second},
		{"at once", func(int) int { return 0 }, nil, true, "", time.Second},
		{"never", func(int) int { return 1 }, nil, false, "SE still checks the project", looks.BegunMost + looks.BegunPause},
		{"nobody", nil, nil, false, "", 0},
		{"it fails", func(int) int { return 1 }, func(int) string { return "no Git repository" }, false, "SE cannot check the project (no Git repository)", time.Second},
		{"it fails once", func(n int) int { return max(9-n, 0) }, func(n int) string { return strings.Repeat("the index starts", max(3-n, 0)) }, true, "", time.Second},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := ruleWorld(t, map[string]string{"docs/a.md": "a\n"})
			x.Hub = kvHub(t)
			n := 0
			if c.due != nil {
				p, err := daemonOf(x.Hub).Port(finds.Instance)
				if err != nil {
					t.Fatal(err)
				}
				stop, err := p.Answer(looks.RunName, func(msg.Message) ([]msg.Message, error) {
					n++
					res := Result{Reply: looks.Reply{Due: c.due(n)}}
					if c.lost != nil {
						res.Lost = c.lost(n)
					}
					return items.Record(looks.RunName, res)
				})
				if err != nil {
					t.Fatal(err)
				}
				defer stop()
			}
			from := x.Clock.Now()
			if got, why := looks.Begun(x); got != c.begun || !strings.HasPrefix(why, c.why) || (why == "") != (c.why == "") {
				t.Errorf("begun: %v, %q after %d asks; want %v, %q", got, why, n, c.begun, c.why)
			}
			if took := x.Clock.Now().Sub(from); took > c.most {
				t.Errorf("it waited %v", took)
			}
		})
	}
}

// The reason of a failed look is told in a few words: the innermost cause, with no word on what was expected.
func TestTheCauseOfAFailedLook(t *testing.T) {
	for said, want := range map[string]string{
		"refused: itm-024: the item index did not start: refused: vc-007: changed failed: no git repository here. Expected: changed works on this repository. Remedy: fix the cause, then ask again.. Expected: an index. Remedy: ask again": "changed failed: no git repository here",
		"items: read docs/loop.md: too many levels of symbolic links": "items: read docs/loop.md: too many levels of symbolic links",
	} {
		if got := causeOf(errors.New(said)); got != want {
			t.Errorf("%q; want %q", got, want)
		}
	}
	if got := causeOf(nil); got != "" {
		t.Errorf("no error: %q", got)
	}
}

// twoOfOneID is a project in which two items have one ID, on a hub on which no index answers.
func twoOfOneID(t *testing.T) (x sio.IO, serve func()) {
	t.Helper()
	const item = "---\nid: REQ-AAAAA\nkind: requirement\n---\n"
	x = ruleWorld(t, map[string]string{"docs/a.md": item})
	_ = x.Files.(*files.Fake).Seed("docs/b.md", []byte(item)) // it is new
	x.Hub = kvHub(t)
	return x, func() { withIndex(t, x) }
}

// A rule that did not check says nothing of a file: what it found there before stays open.
func TestARuleThatDidNotCheckKeepsItsFindings(t *testing.T) {
	x, _ := twoOfOneID(t)
	if err := finds.Apply(x, []finds.Finding{{Rule: "chk-025", Path: "docs/b.md", Severity: "error", Cause: "two items have the ID", Remedy: "a new ID"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := Paths(x, "", []string{"docs/b.md"}); err != nil {
		t.Fatal(err)
	}
	if o, err := finds.OpenAt(x, "chk-025"); err != nil || len(o.Findings) != 1 {
		t.Errorf("open: %+v %v; want the finding that nobody looked at again", o.Findings, err)
	}
}

// laterClock does something when somebody waited for so long.
type laterClock struct {
	*clock.Fake
	at time.Time
	do func()
}

func (c *laterClock) Sleep(d time.Duration) {
	c.Fake.Sleep(d)
	if c.do != nil && !c.Now().Before(c.at) {
		do := c.do
		c.do = nil
		do()
	}
}

// A push does not pass on a rule of the level error that could not check: SE asks again while a part can still come, and then
// the push is refused. A rule that stops no push does not hold it.
func TestAPushWaitsForTheRulesThatCanStopIt(t *testing.T) {
	x, serve := twoOfOneID(t)
	c := &laterClock{Fake: x.Clock.(*clock.Fake)}
	x.Clock = c
	began := c.Now()
	var not sio.NotChecked
	if r, err := Blocking(x, []string{"docs/b.md"}); !errors.As(err, &not) || not.Remedy == "" {
		t.Errorf("no index answers: %+v, %v; want a refusal that says what did not check", r.Blocking, err)
	}
	if took := c.Now().Sub(began); took < sureFor || took > 2*sureFor {
		t.Errorf("it waited %v; want about %v", took, sureFor)
	}
	c.at, c.do = c.Now().Add(sureFor/3), serve
	r, err := Blocking(x, []string{"docs/b.md"})
	if err != nil || len(r.Blocking) != 1 || r.Blocking[0].Rule != "chk-025" {
		t.Errorf("the index comes late: %+v, %v; want chk-025 to stop the push", r.Blocking, err)
	}
	x, _ = twoOfOneID(t)
	_ = x.Files.(*files.Fake).Seed("se.yaml", []byte("rule.chk-025.level: \"warning\"\n"))
	if _, err := Blocking(x, []string{"docs/b.md"}); err != nil {
		t.Errorf("a rule that stops no push: %v", err)
	}
}

// A release rests on every rule: one that got no answer stops it.
func TestAReleaseWaitsForEveryRule(t *testing.T) {
	x, _ := twoOfOneID(t)
	_ = x.Files.(*files.Fake).Seed("se.yaml", []byte("rule.chk-025.level: \"warning\"\n"))
	var not sio.NotChecked
	if _, err := Release(x); !errors.As(err, &not) {
		t.Errorf("a release with no index: %v; want what did not check", err)
	}
}
