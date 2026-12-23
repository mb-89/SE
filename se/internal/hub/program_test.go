package hub

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"se/internal/errid"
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

// watched is a watch of a file that the test changes.
type watched struct {
	*programWatch
	file string
	told []string
}

func watch(removed bool) *watched {
	r := &watched{file: "1"}
	r.programWatch = newProgramWatch(Doors{Process: localProcess{pid: 7}, Runs: "1", Program: func() string { return r.file },
		Removed: func() bool { return removed }}, func(why string) { r.told = append(r.told, why) })
	return r
}

// looks does n looks, or fewer when the daemon stops.
func (r *watched) looks(n int) (stop bool, err error) {
	for range n {
		if stop, err = r.check(); stop {
			break
		}
	}
	return stop, err
}

// HUB1.10: the daemon stays while the file is gone by accident, and says it once: with no daemon no hook is checked.
func TestTheDaemonStaysWhileItsFileIsGone(t *testing.T) {
	r := watch(false)
	r.file = ""
	if stop, _ := r.looks(30); stop || len(r.told) != 1 {
		t.Errorf("the file is gone: stop %v, told %q; want it to stay and to say it once", stop, r.told)
	}
	r.file = "1"
	if r.looks(3); len(r.told) != 2 || r.told[1] != "" {
		t.Errorf("the file is back: told %q; want the word that it is over", r.told)
	}
	r = watch(true)
	r.file = ""
	if stop, err := r.looks(3); !stop || err != nil {
		t.Errorf("SE was removed: stop %v, %v; want the end", stop, err)
	}
}

// HUB1.10: only the file at the path of the daemon gets its place. A program at another path and an older one get a refusal.
func TestWhoGetsThePlaceOfTheDaemon(t *testing.T) {
	for _, x := range []struct {
		what, file, asks string
		gets             bool
	}{
		{"the new file", "2", "2", true},
		{"a program at another path", "1", "9", false},
		{"a program at another path, after an install", "2", "9", false},
		{"the build of before", "2", "1", false},
		{"no build", "2", "", false},
	} {
		r := watch(false)
		r.file = x.file
		var last msg.Reply
		_ = json.Unmarshal(r.asked(mustJSON(Build{Stamp: x.asks})), &last)
		stop, _ := r.check()
		if (last.Refused == nil) != x.gets || stop != x.gets {
			t.Errorf("%s: refused %v, leaves at the next look %v; want the place %v", x.what, last.Refused, stop, x.gets)
		}
		if last.Refused != nil && last.Refused.ID != errid.HubBuildOther {
			t.Errorf("%s: %v", x.what, last.Refused)
		}
	}
}
