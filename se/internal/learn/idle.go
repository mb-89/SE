package learn

import (
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/learn/retro"
)

// idleDays is the time after which a command that nobody ran counts as unused.
const idleDays = 90

// Command is a command that the project can drop. Sent says that another part answers it: the operation log names the runs of
// these later than those of the others, so each kind has a first day of its own.
type Command struct {
	Name string
	Sent bool
}

// idle gives the commands that nobody ran in the last idleDays, by the operation log, and how many it cannot judge, as the log
// does not name the runs of their kind for so long.
func idle(x sio.IO, commands []Command, now time.Time) (unused []retro.Unused, early int) {
	lines, _ := logLines(x) // a log that cannot be read is named by the retro itself
	first, last := map[bool]time.Time{}, map[string]time.Time{}
	for _, l := range retro.OpLines(lines, time.Time{}) {
		c, ok := ran(commands, l.Op)
		if !ok {
			continue
		}
		if t := first[c.Sent]; t.IsZero() || l.At.Before(t) {
			first[c.Sent] = l.At
		}
		if l.At.After(last[c.Name]) {
			last[c.Name] = l.At
		}
	}
	long := now.AddDate(0, 0, -idleDays)
	for _, c := range commands {
		switch from := first[c.Sent]; {
		case last[c.Name].After(long):
		case from.IsZero() || from.After(long):
			early++
		default:
			unused = append(unused, retro.Unused{Name: c.Name, From: from, Last: last[c.Name]})
		}
	}
	slices.SortFunc(unused, func(a, b retro.Unused) int { return strings.Compare(a.Name, b.Name) })
	return unused, early
}

// ran gives the command that the operation of a log line names, "se retro answer 7": the one with the longest name.
func ran(commands []Command, op string) (found Command, ok bool) {
	for _, c := range commands {
		if strings.HasPrefix(op+" ", "se "+c.Name+" ") && len(c.Name) > len(found.Name) {
			found, ok = c, true
		}
	}
	return found, ok
}
