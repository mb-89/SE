package retro

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Chat is one session's log as the harness keeps it, measured (F22.a): its tool calls and where its time went.
type Chat struct {
	ID, Version string
	Entries     int
	Bad         []int // the lines that are not JSON
	Start, End  time.Time
	Calls       []Call
	Think, Wait time.Duration // the agent thinks and writes; nothing runs until the next message
}

// Call is one tool call. Took is its time from start to result. Share is its part of the session's time: calls that
// run side by side share a moment, and the one that started first gets it, so the shares add up to the whole.
type Call struct {
	Verb, Text  string
	Took, Share time.Duration
	Failed      bool
	Refused     string // the guard that refused it, or ""
	Cause       string // what that guard said
}

// Work is the session's time without the wait for messages.
func (c Chat) Work() time.Duration {
	d := c.Think
	for _, k := range c.Calls {
		d += k.Share
	}
	return d
}

// entry is what the measure reads of one transcript line (Claude Code, JSONL).
type entry struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
	Meta      bool      `json:"isMeta"`
	Message   struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type block struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Input   json.RawMessage `json:"input"`
	For     string          `json:"tool_use_id"`
	Error   bool            `json:"is_error"`
	Content json.RawMessage `json:"content"`
}

// The kinds of a moment of a session.
const (
	atAgent   = iota // the agent wrote something
	atStart          // a call starts
	atEnd            // a call's result is there
	atMessage        // a message from outside starts a turn
)

type moment struct {
	at   time.Time
	kind int
	call int // the index of the call
}

// ReadChat measures the lines of one transcript.
func ReadChat(id string, lines []string) Chat {
	c := Chat{ID: id, Entries: len(lines)}
	byID := map[string]int{}
	done := map[int]time.Time{}
	start := map[int]time.Time{}
	var ms []moment
	for i, l := range lines {
		var e entry
		if json.Unmarshal([]byte(l), &e) != nil {
			c.Bad = append(c.Bad, i+1)
			continue
		}
		if e.Version != "" {
			c.Version = e.Version
		}
		if e.Type != "assistant" && e.Type != "user" {
			continue
		}
		var bs []block
		_ = json.Unmarshal(e.Message.Content, &bs) // a text message has a string as its content
		results := false
		for _, b := range bs {
			switch b.Type {
			case "tool_use":
				k := len(c.Calls)
				byID[b.ID] = k
				v, text := verb(b.Name, b.Input)
				c.Calls = append(c.Calls, Call{Verb: v, Text: text})
				start[k] = e.Timestamp
				if !e.Timestamp.IsZero() {
					ms = append(ms, moment{e.Timestamp, atStart, k})
				}
			case "tool_result":
				results = true
				k, ok := byID[b.For]
				if !ok {
					continue
				}
				done[k] = e.Timestamp
				c.Calls[k].Refused, c.Calls[k].Cause = refusedBy(b.Error, resultText(b.Content))
				c.Calls[k].Failed = b.Error && c.Calls[k].Refused == ""
				ms = append(ms, moment{e.Timestamp, atEnd, k})
			}
		}
		switch {
		case e.Timestamp.IsZero() || results:
		case e.Type == "assistant":
			ms = append(ms, moment{at: e.Timestamp, kind: atAgent})
		case !e.Meta:
			ms = append(ms, moment{at: e.Timestamp, kind: atMessage})
		}
	}
	slices.SortStableFunc(ms, func(a, b moment) int { return a.at.Compare(b.at) })
	for k, at := range done {
		if s := start[k]; !s.IsZero() && at.After(s) {
			c.Calls[k].Took = at.Sub(s)
		}
	}
	c.divide(ms, done)
	return c
}

// divide gives each moment between two entries to one owner: the call that runs longest, else the wait when the
// next entry is a message, else the agent. A call with no result owns no time.
func (c *Chat) divide(ms []moment, done map[int]time.Time) {
	var open []int
	for i, m := range ms {
		if i == 0 {
			c.Start = m.at
		} else if d := m.at.Sub(ms[i-1].at); d > 0 {
			switch {
			case len(open) > 0:
				c.Calls[open[0]].Share += d
			case m.kind == atMessage:
				c.Wait += d
			default:
				c.Think += d
			}
		}
		c.End = m.at
		switch m.kind {
		case atStart:
			if _, ok := done[m.call]; ok {
				open = append(open, m.call)
			}
		case atEnd:
			open = slices.DeleteFunc(open, func(k int) bool { return k == m.call })
		}
	}
}

// resultText gives the text of a tool result: a string, or the text blocks.
func resultText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var bs []struct{ Text string }
	_ = json.Unmarshal(raw, &bs)
	var out []string
	for _, b := range bs {
		out = append(out, b.Text)
	}
	return strings.Join(out, "\n")
}

// hookError is the head of a hook's refusal in Claude Code: "PreToolUse:Bash hook error: <rule>: <cause>".
var hookError = regexp.MustCompile(`^PreToolUse:\S+ hook error: (?:\[[^\]]*\]: )?([^\n]*)`)

var ruleName = regexp.MustCompile(`^([a-z][a-z0-9]*(?:[.-][a-z0-9]+)+): `)

// switchName is the setting that a refusal of SE names at its end: "guard.files.outside switches the rule to warn".
var switchName = regexp.MustCompile(`(guard\.[a-z0-9.-]+) switches the rule`)

// Permission is the guard name of a call that the harness's own permission check, or the person at its prompt,
// refused.
const Permission = "permission check of the harness"

// refusedBy gives the guard that refused a call with this result and what it said, or "" when the call ran.
func refusedBy(isError bool, text string) (guard, cause string) {
	if !isError {
		return "", ""
	}
	if m := hookError.FindStringSubmatch(text); m != nil {
		said := strings.TrimPrefix(m[1], "se: refused: ")
		if r := ruleName.FindStringSubmatch(said); r != nil {
			return r[1], strings.TrimPrefix(said, r[0])
		}
		if r := switchName.FindStringSubmatch(said); r != nil {
			return r[1], said
		}
		return "hook: " + short(said, 60), said
	}
	for _, p := range []string{"Permission to use ", "Permission for this action", "The user doesn't want to proceed", "Claude requested permissions"} {
		if strings.HasPrefix(text, p) {
			return Permission, text
		}
	}
	return "", ""
}

// short cuts s to n runes on one line.
func short(s string, n int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > n {
		return strings.TrimSpace(string(r[:n-1])) + "…"
	}
	return string(r)
}
