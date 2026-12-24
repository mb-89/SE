package retro

import (
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
)

// idleDays is the time after which a command that nobody ran counts as unused.
const idleDays = 90

// Command is a command that the project can drop. Sent says that another part answers it: the operation log names the runs of
// these later than those of the others, so each kind has a first day of its own.
// Source is the file of the project that brought the command, and Since a text that stands there from then on.
type Command struct {
	Name          string
	Sent          bool
	Source, Since string
}

// idle gives the commands that nobody ran in the last idleDays, by the lines of the operation log, and how many it cannot judge, as the log
// does not name the runs of their kind for so long, or the project does not have them for so long.
func idle(x sio.IO, commands []Command, now time.Time, lines []string) (unused []Unused, early int) {
	first, last := map[bool]time.Time{}, map[string]time.Time{}
	for _, l := range OpLines(lines, time.Time{}) {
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
	there := since(x, long)
	for _, c := range commands {
		switch from := first[c.Sent]; {
		case last[c.Name].After(long):
		case from.IsZero() || from.After(long) || !there(c):
			early++
		default:
			unused = append(unused, Unused{Name: c.Name, From: from, Last: last[c.Name]})
		}
	}
	slices.SortFunc(unused, func(a, b Unused) int { return strings.Compare(a.Name, b.Name) })
	return unused, early
}

// since gives what says whether the project has a command since the time: whether the first commit after it holds the text that
// brought the command. Git is asked with the first command only, and once for each file.
func since(x sio.IO, at time.Time) func(Command) bool {
	var log []sio.Commit
	var err error
	asked, texts := false, map[string]*string{} // nil: the file was not there
	return func(c Command) bool {
		if !asked {
			asked = true
			log, err = x.VCS.LogSince("HEAD", at)
		}
		if err != nil || len(log) == 0 { // no change since: it is as old as the project
			return err == nil
		}
		text, ok := texts[c.Source]
		if !ok {
			first := slices.MinFunc(log, func(a, b sio.Commit) int { return a.Date.Compare(b.Date) })
			if b, err := x.VCS.Show(first.ID, c.Source); err == nil {
				text = new(string(b))
			}
			texts[c.Source] = text
		}
		return text != nil && strings.Contains(*text, c.Since)
	}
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
