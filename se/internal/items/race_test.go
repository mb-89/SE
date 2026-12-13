//go:build race

package items

// raceOn: the race detector slows the code several times, so the timed tests report their times and do not assert
// them.
const raceOn = true
