package cost

import "runtime/debug"

// raceOn says whether the race detector is on. Its shadow memory does not run under Valgrind, and it multiplies
// the count. It reads the build settings, not a build tag, as the items tests did.
func raceOn() bool {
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
}
