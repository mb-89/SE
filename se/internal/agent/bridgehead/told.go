package bridgehead

import (
	"fmt"
	"path"
	"regexp"
	"strings"
	"sync"

	"se/internal/learn/spoken"
)

// Told keeps what the agent of each session heard already, so that a warning of the sentinel comes whole once. The same rule on the
// same thing again is one line, with how often. It counts the turns of the session, and gives each warning and refusal as a line
// for the log of the retro (spoken.Line). A nil Told tells everything whole and counts nothing.
type Told struct {
	mu   sync.Mutex
	chat map[string]*talk
}

// talk is one session.
type talk struct {
	said     map[string]int // rule and thing -> how often
	turn     int            // the messages of the agent with a call
	calls    int
	answered bool // an answer came since the last call: the next call is of a new message
	lines    []spoken.Line
}

func (t *Told) of(session string) *talk {
	if t.chat == nil {
		t.chat = map[string]*talk{}
	}
	if t.chat[session] == nil {
		t.chat[session] = &talk{said: map[string]int{}, answered: true}
	}
	return t.chat[session]
}

// Begin counts the event of the session, by its name at the harness: calls that stand together in one message are one turn.
func (t *Told) Begin(session, event string) {
	if t == nil || session == "" {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	switch k := t.of(session); event {
	case "PreToolUse":
		if k.calls++; k.answered {
			k.turn, k.answered = k.turn+1, false
		}
	case "PostToolUse", "UserPromptSubmit":
		k.answered = true
	}
}

// Turn gives the turn of the session.
func (t *Told) Turn(session string) int {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.of(session).turn
}

// Refused notes a refusal of the rule for the log.
func (t *Told) Refused(session, rule, cause string) {
	if t == nil || session == "" || rule == "" {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	k := t.of(session)
	k.answered = true // no answer of the tool comes
	k.note(spoken.Refusal, rule, thingOf(rule, cause))
}

func (k *talk) note(kind, rule, thing string) {
	k.lines = append(k.lines, spoken.Line{Kind: kind, Rule: rule, Thing: thing, Turn: k.turn, Call: k.calls})
}

// Lines gives what is noted for the log, each line once.
func (t *Told) Lines(session, role string) []spoken.Line {
	if t == nil || session == "" {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	k := t.of(session)
	out := k.lines
	k.lines = nil
	for i := range out {
		out[i].Session, out[i].Role = session, role
	}
	return out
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
	k := t.of(session)
	lines := strings.Split(reason, "\n")
	for i, l := range lines {
		m := warned.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		rule, thing := m[2], thingOf(m[2], m[3])
		k.note(spoken.Warning, rule, thing)
		k.said[rule+"\x00"+thing]++
		if n := k.said[rule+"\x00"+thing]; n > 1 {
			lines[i] = fmt.Sprintf("%sagain, %s time: %s", m[1], nth(n), rule)
			if strings.HasPrefix(rule, "files.") {
				lines[i] += " in " + thing
			}
		}
	}
	return strings.Join(lines, "\n")
}

// Forget drops what the session heard: its agent does not know it any more after a compaction, and nobody asks after its end. The
// log gets the turn at which that was.
func (t *Told) Forget(session string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	k := t.of(session)
	if k.turn > 0 {
		k.note(spoken.End, "", "")
	}
	t.chat[session] = &talk{said: map[string]int{}, answered: true, lines: k.lines}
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
