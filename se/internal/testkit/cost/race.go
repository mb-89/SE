package cost

import "runtime/debug"

// raceOn: the race detector's shadow memory does not run under Valgrind, and it multiplies the count. It reads the
// build settings, not a build tag, as the items tests did.
var raceOn = func() bool {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return false
	}
	for _, s := range info.Settings {
		if s.Key == "-race" {
			return s.Value == "true"
		}
	}
	return false
}()
