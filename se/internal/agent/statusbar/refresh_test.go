package statusbar

import (
	"time"

	sio "se/internal/io"
)

// Refresh writes the feed of h to fs once, at the time now and with the notes n, and gives it.
func Refresh(h sio.Hub, fs Files, now time.Time, n Notes) (f Feed, err error) {
	err = (&Writer{Files: fs, Clock: fixed{now}, Notes: func() Notes { return n }, Took: func(got Feed) { f = got }}).Refresh(h)
	return f, err
}
