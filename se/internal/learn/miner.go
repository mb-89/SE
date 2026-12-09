package learn

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

// The sequence miner (E9, F23): each tool call of a transcript is normalized to its verb, and sequences of 3 to 5
// verbs that repeat are counted. A sequence seen at least proposeAt times is a tool proposal.
const (
	shortest  = 3
	longest   = 5
	repeated  = 2 // a sequence seen this often is a repeated sequence
	proposeAt = 3 // a sequence seen this often is a tool proposal (E9 principle)
)

// Sequence is a repeated sequence of verbs and the number of times it was seen.
type Sequence struct {
	Verbs []string
	Count int
}

// Show gives the sequence as the person reads it: each verb as the call first seen for it (C31 use 1:
// "go vet ./... -> go build ./... -> git status (3 times)").
func (s Sequence) Show(seen map[string]string) string {
	var out []string
	for _, v := range s.Verbs {
		out = append(out, cmp.Or(seen[v], v))
	}
	return fmt.Sprintf("%s (%d times)", strings.Join(out, " -> "), s.Count)
}

// shown gives the call as the person reads it: a shell call's command, else the verb.
func shown(c call, verb string) string {
	if c.tool == "Bash" && strings.TrimSpace(c.command) != "" {
		return strings.Join(strings.Fields(c.command), " ")
	}
	return verb
}

// call is one tool call of a transcript entry: the tool and, for a shell call, its command.
type call struct {
	tool, command string
	input         json.RawMessage
}

// logEntry is what SE reads of one entry of a Claude Code transcript (JSONL, C31): its time, its tokens (input
// plus output) and its tool calls.
type logEntry struct {
	at     time.Time
	tokens int
	calls  []call
}

// readEntry reads one transcript line; false when it is not JSON.
func readEntry(l string) (logEntry, bool) {
	var e struct {
		Type      string    `json:"type"`
		Timestamp time.Time `json:"timestamp"`
		Message   struct {
			Usage struct {
				In  int `json:"input_tokens"`
				Out int `json:"output_tokens"`
			} `json:"usage"`
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal([]byte(l), &e); err != nil {
		return logEntry{}, false
	}
	out := logEntry{at: e.Timestamp, tokens: e.Message.Usage.In + e.Message.Usage.Out}
	var blocks []struct {
		Type  string          `json:"type"`
		Name  string          `json:"name"`
		Input json.RawMessage `json:"input"`
	}
	if e.Type != "assistant" || json.Unmarshal(e.Message.Content, &blocks) != nil {
		return out, true // a text message has a string as content
	}
	for _, b := range blocks {
		if b.Type == "tool_use" {
			var in struct{ Command string }
			_ = json.Unmarshal(b.Input, &in)
			out.calls = append(out.calls, call{b.Name, in.Command, b.Input})
		}
	}
	return out, true
}

// calls gives the tool calls of a transcript, in order, and the numbers of the lines that are not JSON.
func calls(lines []string) (cs []call, bad []int) {
	for i, l := range lines {
		e, ok := readEntry(l)
		if !ok {
			bad = append(bad, i+1)
			continue
		}
		cs = append(cs, e.calls...)
	}
	return cs, bad
}

// verb normalizes a tool call (E9): the tool, and for a shell call the command and its first argument, paths
// masked; a leading `cd <dir> &&` and shell variable assignments are dropped. An MCP tool is its own name.
func verb(tool string, input json.RawMessage) string {
	if t, ok := strings.CutPrefix(tool, "mcp__"); ok {
		return t[strings.LastIndex(t, "__")+2:]
	}
	if tool != "Bash" {
		return tool
	}
	var in struct{ Command string }
	_ = json.Unmarshal(input, &in)
	cmd := strings.TrimSpace(in.Command)
	for {
		w := strings.Fields(cmd)
		if len(w) < 3 || w[0] != "cd" || w[2] != "&&" {
			break
		}
		cmd = strings.TrimSpace(strings.SplitN(cmd, "&&", 2)[1])
	}
	if i := strings.IndexAny(cmd, ";|&<>()"); i >= 0 {
		cmd = cmd[:i]
	}
	w := strings.Fields(cmd)
	for len(w) > 0 && assignment(w[0]) {
		w = w[1:]
	}
	if len(w) > 2 {
		w = w[:2]
	}
	for i := range w {
		if strings.ContainsAny(w[i], "/~") || strings.HasPrefix(w[i], ".") {
			w[i] = "<path>"
		}
	}
	if len(w) == 0 {
		return "Bash"
	}
	return "Bash:" + strings.Join(w, " ")
}

// assignment says whether a shell word is a variable assignment (NAME=value).
func assignment(w string) bool {
	name, _, ok := strings.Cut(w, "=")
	if !ok || name == "" {
		return false
	}
	for i, r := range name {
		if !(r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// mine gives the repeated sequences of the chats' verbs, the most frequent first, then the longest. A sequence is
// counted within a chat, each place it starts; one verb repeated is no sequence; a sequence that is part of a
// longer repeated one seen as often is left out (the longer one says it).
func mine(chats [][]string) []Sequence {
	var found []Sequence
	for n := longest; n >= shortest; n-- {
		counts := map[string]int{}
		var order []string
		for _, verbs := range chats {
			for i := 0; i+n <= len(verbs); i++ {
				k := strings.Join(verbs[i:i+n], "\x00")
				if counts[k] == 0 {
					order = append(order, k)
				}
				counts[k]++
			}
		}
		for _, k := range order {
			g := strings.Split(k, "\x00")
			if counts[k] < repeated || len(slices.Compact(slices.Sorted(slices.Values(g)))) == 1 {
				continue
			}
			if !slices.ContainsFunc(found, func(f Sequence) bool { return counts[k] <= f.Count && part(g, f.Verbs) }) {
				found = append(found, Sequence{g, counts[k]})
			}
		}
	}
	slices.SortStableFunc(found, func(a, b Sequence) int { return cmp.Or(b.Count-a.Count, len(b.Verbs)-len(a.Verbs)) })
	return found
}

// part says whether g is a run of verbs inside f.
func part(g, f []string) bool {
	for i := 0; i+len(g) <= len(f); i++ {
		if slices.Equal(g, f[i:i+len(g)]) {
			return true
		}
	}
	return false
}
