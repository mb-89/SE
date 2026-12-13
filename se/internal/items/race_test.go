package items

import "runtime/debug"

// raceOn: the race detector slows the code several times, so the timed tests report their times and do not assert
// them under it. It reads the build settings, not a build tag: only the OS door may carry build tags.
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
