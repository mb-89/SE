package hub

import (
	"encoding/json"
	"errors"
	"sync"
)

// ErrReplaced is the end of a daemon whose program file was replaced, as a new install does (HUB1.10). The program
// that runs the daemon then starts the new build in its place.
var ErrReplaced = errors.New("the program of the hub was replaced: a new build starts in its place")

// programWatch follows the daemon's program file by its stamp (Doors.Program), against the stamp of the build that the
// daemon runs (Doors.Runs). With no door, or no stamp of the build, there is nothing to follow.
type programWatch struct {
	Doors
	tell func(why string) // tells the person why this daemon goes on; "": the reason is over

	mu   sync.Mutex
	last string // the stamp at the last look
	told string // the look that tell was for
}

// gone is the look at a program file that nobody puts there.
const gone = "gone"

func newProgramWatch(d Doors, tell func(why string)) *programWatch {
	return &programWatch{Doors: d, tell: tell, last: d.Runs}
}

// check says whether the daemon stops for its program: ErrReplaced when another file is there now (a new
// install), no error when SE was removed (Doors.Removed). It waits for a second look that finds the same: until then the
// file may still be written.
func (w *programWatch) check() (stop bool, err error) {
	if w.Program == nil || w.Runs == "" {
		return false, nil
	}
	now := w.Program()
	if now == "" && (w.Gone == nil || w.Gone()) {
		now = gone
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	same := now == w.last
	w.last = now
	switch {
	case now == w.Runs:
		w.say("", "")
	case now == "" || !same:
	case now == gone:
		if w.Removed == nil || w.Removed() {
			return true, nil
		}
		w.say(gone, "the program file of SE is gone")
	default:
		return true, ErrReplaced
	}
	return false, nil
}

// asked answers the program that asks for the place: only the file at the path of this daemon gets it, at once. A file that
// runs is whole, so it needs no second look.
func (w *programWatch) asked(ask []byte) []byte {
	var o Build
	if json.Unmarshal(ask, &o) != nil || o.Stamp == "" || w.Program == nil || o.Stamp == w.Runs || w.Program() != o.Stamp {
		return refusedReply(otherBuild())
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.last = o.Stamp // the next look finds it once more, and the daemon leaves
	return []byte("{}")
}

// say tells the person once about the look now.
func (w *programWatch) say(now, why string) {
	if w.told != now && w.tell != nil {
		w.tell(why)
	}
	w.told = now
}
