package hub

import (
	"errors"
	"strings"
	"testing"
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
		w := newProgramWatch(x.runs, func() string { return strings.TrimPrefix(x.looks[at], away) },
			func() bool { return x.looks[at] != away })
		for ; at < len(x.looks); at++ {
			stop, err := w.check()
			last := at == len(x.looks)-1
			if stop != (last && x.stops) || last && !errors.Is(err, x.err) {
				t.Errorf("%s, look %d: stop %v, %v", x.what, at+1, stop, err)
			}
		}
	}
	if stop, err := newProgramWatch("100 1", nil, nil).check(); stop || err != nil {
		t.Errorf("no stamp door: stop %v, %v; want the daemon to go on", stop, err)
	}
}
