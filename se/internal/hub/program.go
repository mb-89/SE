package hub

import "errors"

// ErrReplaced is the end of a daemon whose program file was replaced, as a new install does (HUB1.10). The program
// that runs the daemon then starts the new build in its place.
var ErrReplaced = errors.New("the program of the hub was replaced: a new build starts in its place")

// programWatch follows the daemon's program file by its stamp (Doors.Program): the stamp at the start, and the door
// that gives the stamp now. With no door, or no file at the start, there is nothing to follow.
type programWatch struct {
	stamp func() string
	first string
}

// newProgramWatch takes the stamp of the program at the daemon's start.
func newProgramWatch(stamp func() string) programWatch {
	w := programWatch{stamp: stamp}
	if stamp != nil {
		w.first = stamp()
	}
	return w
}

// check says whether the daemon stops for its program: ErrReplaced when another file is there now (a new install),
// no error when the file is gone (SE was removed). While the file is the one it started from, it goes on.
func (w programWatch) check() (stop bool, err error) {
	if w.stamp == nil || w.first == "" {
		return false, nil
	}
	switch now := w.stamp(); now {
	case w.first:
		return false, nil
	case "":
		return true, nil
	default:
		return true, ErrReplaced
	}
}
