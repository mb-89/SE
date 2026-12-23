// Package agent is the Agent binding (AB). transcript.go is AB2.4: it reads a harness transcript and gives the
// time, tool calls and tokens of each entry; with the step marks of the session's log it gives each step's time
// and tokens. The hub does not see the harness's tokens (R3.18); this reader is where they come from. The log
// stays the record of steps (DEC-10d): the reader only adds tokens to it. The lines come from the harness door
// (harness.Real.Transcript and Transcripts); the reader parses, the door reads.
package agent

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"se/internal/errid"
	"se/internal/msg"
)

// Harness is the one harness whose transcript Read reads (T8).
const Harness = "claude"

// NoStep is the step of the entries before the first step mark (T6).
const NoStep = "-"

// Usage is the four token counts of a message, kept apart: cache reads cost less than new input (T3).
type Usage struct {
	Input      int // input_tokens
	Output     int // output_tokens
	CacheWrite int // cache_creation_input_tokens
	CacheRead  int // cache_read_input_tokens
}

// Tokens gives the sum of the four counts.
func (u Usage) Tokens() int { return u.Input + u.Output + u.CacheWrite + u.CacheRead }

func (u Usage) plus(v Usage) Usage {
	return Usage{u.Input + v.Input, u.Output + v.Output, u.CacheWrite + v.CacheWrite, u.CacheRead + v.CacheRead}
}

// Call is one tool call: the tool, the command of a shell call (Bash, PowerShell), the path of a file tool, and for a
// skill or a tool of an MCP server its first text: the skill's name, or the first input by its name.
type Call struct {
	Tool    string
	Command string
	Path    string
	Input   string
}

// Entry is one transcript entry: its line number (from 1), time, kind (user, assistant or system), the id of its
// message, its usage and its tool calls. Of the entries of one message, only the last carries the usage (T4).
type Entry struct {
	Line    int
	At      time.Time
	Kind    string
	Message string
	Usage   Usage
	Calls   []Call
}

// Skip names a line that Read could not read, and why (T5).
type Skip struct {
	Line int
	Why  string
}

// StepCost is one step's time, tokens and tool calls.
type StepCost struct {
	Step       string
	Start, End time.Time
	Duration   time.Duration
	Usage      Usage
	Calls      []Call
}

// kept says whether Read keeps an entry of kind k; it skips other kinds silently, so that a new kind does not break
// it (T5).
func kept(k string) bool { return k == "user" || k == "assistant" || k == "system" }

// line is what Read takes from one line of Claude Code's JSONL (T3; ported from learn/miner.go).
type line struct {
	Type      string `json:"type"`
	Timestamp string `json:"timestamp"`
	Message   struct {
		ID    string `json:"id"`
		Usage struct {
			Input      int `json:"input_tokens"`
			Output     int `json:"output_tokens"`
			CacheWrite int `json:"cache_creation_input_tokens"`
			CacheRead  int `json:"cache_read_input_tokens"`
		} `json:"usage"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

// Read reads the lines of a transcript of harness. A line that is not JSON, or that has no time, is skipped and
// named; a line of an unknown kind is skipped silently. Another harness than Claude Code is refused with Q5 (T8).
func Read(harness string, lines []string) ([]Entry, []Skip, error) {
	if harness != Harness {
		return nil, nil, msg.Refuse(errid.AgentTranscriptHarness,
			fmt.Sprintf("the transcript reader cannot read a transcript of harness %q", harness),
			"a Claude Code transcript (harness \"claude\")",
			"read the tokens of this harness from its usage stream (AB2.3); its transcript format is not documented")
	}
	var es []Entry
	var skips []Skip
	last := map[string]int{} // message id -> index in es of its last entry so far
	for i, l := range lines {
		n := i + 1
		var x line
		if err := json.Unmarshal([]byte(l), &x); err != nil {
			skips = append(skips, Skip{n, "not JSON: " + err.Error()})
			continue
		}
		if !kept(x.Type) {
			continue
		}
		if x.Timestamp == "" {
			skips = append(skips, Skip{n, "no timestamp"})
			continue
		}
		t, err := time.Parse(time.RFC3339Nano, x.Timestamp)
		if err != nil {
			skips = append(skips, Skip{n, "timestamp " + x.Timestamp + " is no RFC 3339 time"})
			continue
		}
		u := x.Message.Usage
		e := Entry{Line: n, At: t, Kind: x.Type, Message: x.Message.ID,
			Usage: Usage{u.Input, u.Output, u.CacheWrite, u.CacheRead}}
		if x.Type == "assistant" {
			e.Calls = calls(x.Message.Content)
		}
		if id := e.Message; id != "" {
			if j, ok := last[id]; ok {
				es[j].Usage = Usage{}
			}
			last[id] = len(es)
		}
		es = append(es, e)
	}
	return es, skips, nil
}

// calls gives the tool calls of an assistant message's content; a text message has a string as content.
func calls(content json.RawMessage) []Call {
	var blocks []struct {
		Type  string         `json:"type"`
		Name  string         `json:"name"`
		Input map[string]any `json:"input"`
	}
	if json.Unmarshal(content, &blocks) != nil {
		return nil
	}
	var out []Call
	for _, b := range blocks {
		if b.Type != "tool_use" {
			continue
		}
		c := Call{Tool: b.Name}
		c.Command, _ = b.Input["command"].(string)
		c.Path, _ = b.Input["file_path"].(string)
		if b.Name == "Skill" || strings.HasPrefix(b.Name, "mcp__") {
			for _, k := range slices.Sorted(maps.Keys(b.Input)) {
				if s, ok := b.Input[k].(string); ok && c.Input == "" {
					c.Input = s
				}
			}
			if s, ok := b.Input["skill"].(string); ok {
				c.Input = s
			}
		}
		out = append(out, c)
	}
	return out
}

// PerStep gives each step's time, tokens and tool calls. A step mark is a log line with a step: the step starts
// at its first line and ends at the first line of the next step, or at the last entry. Entries before the first
// mark belong to step NoStep. A mark whose time is not a time is left out.
func PerStep(entries []Entry, marks []*msg.Log) []StepCost {
	var steps []StepCost
	seen := map[string]bool{}
	for _, m := range marks {
		if m == nil || m.Step == "" || seen[m.Step] {
			continue
		}
		t, err := time.Parse(time.RFC3339Nano, m.At)
		if err != nil {
			continue
		}
		seen[m.Step] = true
		steps = append(steps, StepCost{Step: m.Step, Start: t})
	}
	sort.SliceStable(steps, func(i, j int) bool { return steps[i].Start.Before(steps[j].Start) })

	es := append([]Entry(nil), entries...)
	sort.SliceStable(es, func(i, j int) bool { return es[i].At.Before(es[j].At) })
	if len(es) > 0 && (len(steps) == 0 || es[0].At.Before(steps[0].Start)) {
		steps = append([]StepCost{{Step: NoStep, Start: es[0].At}}, steps...)
	}
	for i := range steps {
		switch {
		case i+1 < len(steps):
			steps[i].End = steps[i+1].Start
		case len(es) > 0 && es[len(es)-1].At.After(steps[i].Start):
			steps[i].End = es[len(es)-1].At
		default:
			steps[i].End = steps[i].Start
		}
		steps[i].Duration = steps[i].End.Sub(steps[i].Start)
	}
	k := 0
	for _, e := range es {
		for k+1 < len(steps) && !e.At.Before(steps[k+1].Start) {
			k++
		}
		steps[k].Usage = steps[k].Usage.plus(e.Usage)
		steps[k].Calls = append(steps[k].Calls, e.Calls...)
	}
	return steps
}

// LogLines gives one log line of session per step: an operation of the step with its tokens, for a caller to
// append on log/append (T7). The reader appends nothing itself.
func LogLines(session string, costs []StepCost) []*msg.Log {
	out := make([]*msg.Log, 0, len(costs))
	for _, c := range costs {
		n := c.Usage.Tokens()
		out = append(out, &msg.Log{Session: session, Kind: "operation", Text: "tokens of step " + c.Step,
			Step: c.Step, Tokens: &n})
	}
	return out
}
