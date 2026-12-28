package bridgehead

import (
	"fmt"
	"path"
	"regexp"
	"strings"
	"sync"
)

// Told keeps what the agent of each session heard already, so that a warning of the sentinel comes whole once. The same rule on the
// same thing again is one line, with how often. A nil Told tells everything whole.
type Told struct {
	mu   sync.Mutex
	said map[string]map[string]int // session -> rule and thing -> how often
}

// warned matches a warning in the reason of a verdict: the words about a loss with no undo, the rule and the cause.
var warned = regexp.MustCompile(`^(No undo for this: [^.]*\. )?sentinel rule (\S+) warns and lets the action through: (.*)\. Expected: `)

// Short gives the reason as the agent of the session needs it now, and counts each warning in it.
func (t *Told) Short(session, reason string) string {
	if t == nil || session == "" {
		return reason
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.said == nil {
		t.said = map[string]map[string]int{}
	}
	if t.said[session] == nil {
		t.said[session] = map[string]int{}
	}
	lines := strings.Split(reason, "\n")
	for i, l := range lines {
		m := warned.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		rule, thing := m[2], thingOf(m[2], m[3])
		t.said[session][rule+"\x00"+thing]++
		if n := t.said[session][rule+"\x00"+thing]; n > 1 {
			lines[i] = fmt.Sprintf("%sagain, %s time: %s", m[1], nth(n), rule)
			if strings.HasPrefix(rule, "files.") {
				lines[i] += " in " + thing
			}
		}
	}
	return strings.Join(lines, "\n")
}

// Forget drops what the session heard: its agent does not know it any more after a compaction, and nobody asks after its end.
func (t *Told) Forget(session string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.said, session)
}

// thingOf gives what the warning is about: for a file its folder, else the cause.
func thingOf(rule, cause string) string {
	if file, _, ok := strings.Cut(cause, " "); ok && strings.HasPrefix(rule, "files.") {
		return path.Dir(file)
	}
	return cause
}

// nth gives 2nd, 3rd, 4th.
func nth(n int) string {
	end := "th"
	if n%100 < 11 || n%100 > 13 {
		end = map[int]string{1: "st", 2: "nd", 3: "rd"}[n%10]
		if end == "" {
			end = "th"
		}
	}
	return fmt.Sprint(n) + end
}
