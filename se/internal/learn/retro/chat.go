package retro

import (
	"cmp"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Chat is one session's log as the harness keeps it, measured (F22.a): its tool calls and where its time went.
type Chat struct {
	ID, Version string
	Entries     int   // without those that another chat holds, too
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
	Refused     string        // the guard that refused it, or ""
	Cause       string        // what that guard said
	Lost        time.Duration // of a refused call: its share, and the time of the agent until its next call starts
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

// Sub says whether the chat is a subagent's.
func (c Chat) Sub() bool { return strings.Contains(c.ID, "/") }

// origin is what tells an entry of a transcript from its copy in another one: a forked session starts with the
// entries of the first session, under their ids.
type origin struct {
	UUID string `json:"uuid"`
	From struct {
		Entry string `json:"messageUuid"`
	} `json:"forkedFrom"`
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

// ReadChats measures the transcripts, by chat. An entry that several chats hold counts once, for the chat it comes
// from; a chat with no entry of its own is left out. clean takes private data out of each text that the report may
// show, before any cut of it.
func ReadChats(chats map[string][]string, clean func(string) string) []Chat {
	copied := map[string]int{}
	keys := map[string][][]string{}
	for id, ls := range chats {
		for _, l := range ls {
			var o origin
			var bs []block
			_ = json.Unmarshal([]byte(l), &o)
			_ = json.Unmarshal(o.Message.Content, &bs)
			var ks []string
			for _, k := range []string{o.UUID, o.From.Entry} {
				if k != "" {
					ks = append(ks, k)
				}
			}
			if o.From.Entry != "" {
				copied[id]++
			}
			for _, b := range bs {
				if b.Type == "tool_use" || b.Type == "tool_result" {
					ks = append(ks, b.Type+" "+b.ID+b.For)
				}
			}
			keys[id] = append(keys[id], ks)
		}
	}
	ids := slices.SortedFunc(maps.Keys(chats), func(a, b string) int { return cmp.Or(copied[a]-copied[b], cmp.Compare(a, b)) })
	seen := map[string]string{}
	var out []Chat
	for _, id := range ids {
		var own []string
		for i, l := range chats[id] {
			first := true
			for _, k := range keys[id][i] {
				if by, ok := seen[k]; ok && by != id {
					first = false
				} else {
					seen[k] = id
				}
			}
			if first {
				own = append(own, l)
			}
		}
		if len(own) > 0 {
			out = append(out, readChat(id, own, clean))
		}
	}
	for i, c := range out { // the work of a subagent counts where it is, not in the call that waits for it
		if !slices.ContainsFunc(out, func(s Chat) bool { return strings.HasPrefix(s.ID, c.ID+"/") }) {
			continue
		}
		for k, call := range c.Calls {
			if call.Verb == "Agent" || call.Verb == "Task" {
				out[i].Wait += call.Share
				c.Calls[k].Share = 0
			}
		}
	}
	return out
}

// Names says whether an entry of the chat itself names the session id: what a tool printed, such as a list of
// commits, names the sessions of others, too.
func Names(lines []string, id string) bool {
	return slices.ContainsFunc(lines, func(l string) bool {
		return strings.Contains(l, id) && !strings.Contains(l, `"tool_result"`)
	})
}

// readChat measures the lines of one transcript.
func readChat(id string, lines []string, clean func(string) string) Chat {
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
				c.Calls = append(c.Calls, Call{Verb: clean(v), Text: clean(text)})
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
				if b.Error {
					c.Calls[k].Refused, c.Calls[k].Cause = refusedBy(true, clean(resultText(b.Content)))
					c.Calls[k].Failed = c.Calls[k].Refused == ""
				}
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
	for k := range c.Calls {
		if call := &c.Calls[k]; call.Refused != "" {
			call.Lost = call.Share
			for n := k + 1; n < len(c.Calls); n++ {
				if gap := start[n].Sub(done[k]); gap >= 0 { // else it ran beside the refused one
					call.Lost += gap
					break
				}
			}
		}
	}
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

// switchName is the setting that a refusal of SE names at its end: "rule.chk-122.level switches the rule to warning".
var switchName = regexp.MustCompile(`((?:guard|rule)\.[a-z0-9.-]+) switches the rule`)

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
