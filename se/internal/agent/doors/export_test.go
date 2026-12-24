package doors

import sio "se/internal/io"

// Mark gives the act of the tool call ev alone.
func Mark(f sio.Files, ev sio.Event, read Reader) string {
	a, _ := Action(ev)
	Edits(f, ev, a, read)
	return a.Act
}
