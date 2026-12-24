package bridgehead

import "se/internal/io/harness"

// RunAt answers one hook event at the place p as a command hook gives it: the exit code, standard output and standard error.
func RunAt(stdin []byte, env map[string]string, p Place) (int, string, string) {
	ad := harness.Real{}
	ev, err := ad.Event(stdin)
	if err != nil {
		return 0, "", ""
	}
	return ad.Answer(Answer(ev, env, p))
}
