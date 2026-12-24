package files

import sio "se/internal/io/port"

// The questions to a door that remembers which only the tests of this door ask here.

func Opened(f sio.Files) []string           { return sio.Opened(f) }
func Share(f sio.Files, ps []string) []byte { return sio.Share(f, ps) }
