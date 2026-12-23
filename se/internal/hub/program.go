package hub

import (
	"encoding/json"
	"errors"
	"sync"
	"time"
)

// ErrReplaced is the end of a daemon whose program file was replaced, as a new install does (HUB1.10). The program
// that runs the daemon then starts the new build in its place.
var ErrReplaced = errors.New("the program of the hub was replaced: a new build starts in its place")

// programWatch follows the daemon's program file by its stamp (Doors.Program), against the stamp of the build that the
// daemon runs (Doors.Runs). With no door, or no stamp of the build, there is nothing to follow. The daemon leaves its place
// only for a file whose hub starts (Doors.Try): until then it stays and judges, for a machine with no hub checks no call.
type programWatch struct {
	Doors
	tell  func(why string) // tells the person why this daemon goes on; "": the reason is over
	tried chan struct{}    // a try has ended

	mu     sync.Mutex
	last   string // the stamp at the last look
	trying bool
	good   string        // the stamp of the file whose hub started
	bad    string        // the stamp of the file whose hub did not start
	pause  time.Duration // how long bad waits for its next try, which is at next
	next   time.Time
	told   string // the look that tell was for
}

// gone is the look at a program file that nobody puts there.
const gone = "gone"

// The first and the longest time between two tries of a file that did not start.
const (
	firstPause = time.Minute
	longPause  = time.Hour
)

func newProgramWatch(d Doors, tell func(why string)) *programWatch {
	return &programWatch{Doors: d, tell: tell, tried: make(chan struct{}, 1), last: d.Runs}
}

// check says whether the daemon stops for its program: ErrReplaced when another file is there now whose hub starts (a new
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
		if w.try(now); w.good == now {
			return true, ErrReplaced
		}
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
	w.last = o.Stamp
	if w.try(o.Stamp); w.bad == o.Stamp && !w.trying {
		return refusedReply(stays(Standing{Pid: w.Process.Pid()}))
	}
	return []byte("{}")
}

// try starts the hub of the file with the stamp now once, beside this one, and keeps whether it stood. One that did not
// is tried again later, for a busy machine can be the reason. The caller holds the lock.
func (w *programWatch) try(now string) {
	if w.trying || w.good == now || w.bad == now && w.Clock.Now().Before(w.next) {
		return
	}
	if w.Try == nil {
		w.good = now
		return
	}
	w.trying = true
	go func() {
		err := w.Try()
		w.mu.Lock()
		defer w.mu.Unlock()
		w.trying = false
		if err == nil {
			w.good = now
		} else {
			if w.bad != now {
				w.bad, w.pause = now, firstPause/2
			}
			w.pause = min(2*w.pause, longPause)
			w.next = w.Clock.Now().Add(w.pause)
			w.say(now, "the hub of the new program file of SE does not start: "+err.Error())
		}
		select {
		case w.tried <- struct{}{}:
		default:
		}
	}()
}

// say tells the person once about the look now.
func (w *programWatch) say(now, why string) {
	if w.told != now && w.tell != nil {
		w.tell(why)
	}
	w.told = now
}
