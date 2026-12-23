package hub

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/io/clock"
	"se/internal/msg"
)

// away is a look at a program file that is away while an install puts another one there.
const away = "away"

// HUB1.10 P1: the daemon goes on while its program file is the one it runs; a replaced file stops it with ErrReplaced
// (the program then starts the new build); a removed file stops it with no error; with no stamp door it never stops for
// its program. It leaves only at the second look that finds the same: a file that is still written changes from look to
// look. An install on Windows has no file for a moment; its next one waits beside it, so SE is not removed then.
func TestTheDaemonFollowsItsProgram(t *testing.T) {
	for _, x := range []struct {
		what, runs string
		looks      []string // the stamp of the file at each look; the daemon goes on until the last one
		stops      bool
		err        error
	}{
		{"the same program", "100 1", []string{"100 1", "100 1", "100 1"}, false, nil},
		{"a new build", "100 1", []string{"100 1", "120 2", "120 2"}, true, ErrReplaced},
		{"a build that is still copied", "100 1", []string{"20 2", "60 3", "120 4", "120 4"}, true, ErrReplaced},
		{"a file that is away for a moment", "100 1", []string{"", "100 1", "", "100 1"}, false, nil},
		{"a new build after a moment with no file", "100 1", []string{"", "120 2", "120 2"}, true, ErrReplaced},
		{"a removed program", "100 1", []string{"100 1", "", ""}, true, nil},
		{"an install that is slow to put its file there", "100 1", []string{"", away, away, away, away, "120 2", "120 2"}, true, ErrReplaced},
		{"an install that gave up, and then a removal", "100 1", []string{away, away, away, "", ""}, true, nil},
		{"a build that came before the first look", "100 1", []string{"120 2", "120 2"}, true, ErrReplaced},
		{"no program at the start", "", []string{"", "120 2", "120 2"}, false, nil},
	} {
		at := 0
		w := newProgramWatch(Doors{Runs: x.runs, Program: func() string { return strings.TrimPrefix(x.looks[at], away) },
			Gone: func() bool { return x.looks[at] != away }}, nil)
		for ; at < len(x.looks); at++ {
			stop, err := w.check()
			last := at == len(x.looks)-1
			if stop != (last && x.stops) || last && !errors.Is(err, x.err) {
				t.Errorf("%s, look %d: stop %v, %v", x.what, at+1, stop, err)
			}
		}
	}
	if stop, err := newProgramWatch(Doors{Runs: "100 1"}, nil).check(); stop || err != nil {
		t.Errorf("no stamp door: stop %v, %v; want the daemon to go on", stop, err)
	}
}

// watched is a watch of a file that the test changes, with a try that ends when the test says so.
type watched struct {
	*programWatch
	clock *clock.Fake
	file  string
	tries int
	fails error
	told  []string
}

func watch(removed *bool) *watched {
	r := &watched{clock: clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)), file: "1"}
	r.programWatch = newProgramWatch(Doors{Clock: r.clock, Process: localProcess{pid: 7}, Runs: "1", Program: func() string { return r.file },
		Removed: func() bool { return *removed }, Try: func() error { r.tries++; return r.fails }},
		func(why string) { r.told = append(r.told, why) })
	return r
}

// looks does n looks, a second apart, and waits for a try that one of them began.
func (r *watched) looks(t *testing.T, n int) (stop bool, err error) {
	t.Helper()
	for range n {
		r.clock.Sleep(time.Second)
		if stop, err = r.check(); stop {
			return stop, err
		}
		r.mu.Lock()
		busy := r.trying
		r.mu.Unlock()
		if busy {
			<-r.tried
		}
	}
	return false, nil
}

// HUB1.10: the daemon stays while the file is gone by accident or its hub does not start, and says it once: with no daemon no
// hook is checked. It tries such a file again after a minute, then after two, and not at each look.
func TestTheDaemonStaysWhileNoOtherOneStarts(t *testing.T) {
	removed := false
	r := watch(&removed)
	r.file = ""
	if stop, _ := r.looks(t, 30); stop || len(r.told) != 1 {
		t.Errorf("the file is gone: stop %v, told %q; want it to stay and to say it once", stop, r.told)
	}
	r.file, r.fails = "2", errors.New("no hub")
	if stop, _ := r.looks(t, 50); stop || r.tries != 1 || len(r.told) != 2 {
		t.Errorf("a hub that does not start: stop %v, %d tries, told %q; want one try, said once", stop, r.tries, r.told)
	}
	if r.looks(t, 30); r.tries != 2 {
		t.Errorf("after a minute: %d tries; want 2", r.tries)
	}
	if r.looks(t, 100); r.tries != 2 {
		t.Errorf("before two more minutes: %d tries; want 2", r.tries)
	}
	r.file = "3"
	if stop, _ := r.looks(t, 3); stop || r.tries != 3 {
		t.Errorf("another file that does not start: stop %v, %d tries; want a try at once", stop, r.tries)
	}
	r.file, r.fails = "4", nil
	if stop, err := r.looks(t, 3); !stop || !errors.Is(err, ErrReplaced) {
		t.Errorf("a file whose hub starts: stop %v, %v; want the handover", stop, err)
	}
	r = watch(&removed)
	r.file, removed = "", true
	if stop, err := r.looks(t, 3); !stop || err != nil {
		t.Errorf("SE was removed: stop %v, %v; want the end", stop, err)
	}
	r = watch(&removed)
	r.file, removed = "", false
	r.looks(t, 3)
	r.file = "1"
	if r.looks(t, 3); len(r.told) != 2 || r.told[1] != "" {
		t.Errorf("the file is back: told %q; want the word that it is over", r.told)
	}
}

// HUB1.10: only the file at the path of the daemon gets its place. A program at another path, an older one and one whose hub
// does not start get a refusal, and the daemon tries nothing for the first two.
func TestWhoGetsThePlaceOfTheDaemon(t *testing.T) {
	removed := false
	for _, x := range []struct {
		what, file, asks string
		fails            error
		gets             bool
		tries            int
	}{
		{"the new file", "2", "2", nil, true, 1},
		{"a program at another path", "1", "9", nil, false, 0},
		{"a program at another path, after an install", "2", "9", nil, false, 0},
		{"the build of before", "2", "1", nil, false, 0},
		{"no build", "2", "", nil, false, 0},
		{"a build whose hub does not start", "2", "2", errors.New("no hub"), false, 1},
	} {
		r := watch(&removed)
		r.file, r.fails = x.file, x.fails
		var last msg.Reply
		for range 3 { // a client asks until the next hub stands
			last = msg.Reply{}
			_ = json.Unmarshal(r.asked(mustJSON(Build{Stamp: x.asks})), &last)
			r.mu.Lock()
			busy := r.trying
			r.mu.Unlock()
			if busy {
				<-r.tried
			}
		}
		stop, _ := r.check()
		if (last.Refused == nil) != x.gets || stop != x.gets || r.tries != x.tries {
			t.Errorf("%s: refused %v, leaves %v, %d tries; want the place %v and %d tries", x.what, last.Refused, stop, r.tries, x.gets, x.tries)
		}
		if last.Refused != nil && last.Refused.ID != errid.HubBuildOther {
			t.Errorf("%s: %v", x.what, last.Refused)
		}
	}
}
