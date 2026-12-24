package land

import (
	"errors"
	"time"

	sio "se/internal/io"
	"se/internal/io/doorset"
)

// dueAfter is the age of the last release from which a major change that waits makes a release due.
const dueAfter = 7 * 24 * time.Hour

// Waiting keeps what waits for a release, for who asks often: the tags and the log are read only after a new commit.
type Waiting struct {
	head  string
	since time.Time // the last release; zero when no major change came after it
}

// ReleaseDue says whether a release is due (F7.e): the last release is a week old or older, and the commits since it hold
// a breaking change, so that the next version is a major one. A project with no release yet has none due.
func (w *Waiting) ReleaseDue(x doorset.IO) (bool, error) {
	head, err := x.VCS.Tip("HEAD")
	if errors.Is(err, sio.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if head != w.head {
		since, err := majorSince(x)
		if err != nil {
			return false, err
		}
		*w = Waiting{head, since}
	}
	return !w.since.IsZero() && x.Clock.Now().Sub(w.since) >= dueAfter, nil
}

// breaking is the line of a message that makes the next version a major one, as nextVersion reads it.
const breaking = `^([[:alnum:]_]+(\([^)]*\))?!: |BREAKING[- ]CHANGE: )`

// majorSince gives the time of the last release when a major change came after it, else zero.
func majorSince(x doorset.IO) (time.Time, error) {
	tags, err := x.VCS.Tags()
	if err != nil {
		return time.Time{}, err
	}
	last := ""
	for _, t := range tags {
		if v, ok := semver(t.Name); ok && (last == "" || less(mustSemver(last), v)) {
			last = t.Name
		}
	}
	if last == "" {
		return time.Time{}, nil
	}
	c, err := x.VCS.Head(last)
	if err != nil {
		return time.Time{}, err
	}
	log, err := x.VCS.Search(last+"..HEAD", breaking, 0) // Git reads the messages, and gives only those
	if err != nil {
		return time.Time{}, err
	}
	if _, kind := nextVersion(last, log); len(log) == 0 || kind != "major" {
		return time.Time{}, nil
	}
	return c.Date, nil
}
