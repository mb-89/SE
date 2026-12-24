package bridgehead

import "se/internal/io/harness"

// RunAt answers one hook event at the place p: the exit code, standard output and standard error for the harness.
func RunAt(stdin []byte, env map[string]string, p Place) (int, string, string) {
	ev, err := harness.Real{}.Event(stdin)
	if err != nil { // no event SE reads: it passes (C29)
		return 0, "", ""
	}
	return harness.Real{}.Answer(p.Answer(ev, env))
}
