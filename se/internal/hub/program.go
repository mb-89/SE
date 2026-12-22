package hub

import (
	"errors"
	"strings"
)

// ErrReplaced is the end of a daemon whose program file was replaced, as a new install does (HUB1.10). The program
// that runs the daemon then starts the new build in its place.
var ErrReplaced = errors.New("the program of the hub was replaced: a new build starts in its place")

// programWatch follows the daemon's program file by its stamp (Doors.Program), against the stamp of the build that the
// daemon runs (Doors.Runs). With no door, or no stamp of the build, there is nothing to follow.
type programWatch struct {
	runs  string
	stamp func() string
	last  string // the stamp at the last look
}

func newProgramWatch(runs string, stamp func() string) *programWatch {
	return &programWatch{runs: runs, stamp: stamp, last: runs}
}

// check says whether the daemon stops for its program: ErrReplaced when another file is there now (a new install),
// no error when the file is gone (SE was removed). It waits for a second look that finds the same: until then the file
// may still be written, or be away for the moment of an install on Windows.
func (w *programWatch) check() (stop bool, err error) {
	if w.stamp == nil || w.runs == "" {
		return false, nil
	}
	now := w.stamp()
	if now != w.runs {
		ZZ("look:" + strings.ReplaceAll(now, " ", "/"))
	}
	same := now == w.last
	w.last = now
	switch {
	case now == w.runs || !same:
		return false, nil
	case now == "":
		return true, nil
	default:
		return true, ErrReplaced
	}
}
