package stories

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"context"
)

// real is the real agent: `claude -p` with SE's agent, one session over the turns until a turn opens a new one.
type real struct {
	m    *Machine
	dir  string
	chat string
	log  []Event
	Cost float64 // dollars, as the agent counts them
}

// realTurn is the longest time of a turn.
const realTurn = 15 * time.Minute

func (a *real) Log() []Event { return a.log }
func (a *real) Open(_ testing.TB, _ int, dir string) {
	a.dir, a.chat = dir, ""
}
func (a *real) End(t testing.TB) {
	t.Logf("the real agent cost %.2f dollars", a.Cost)
	if d := os.Getenv("SE_TRANSCRIPTS"); d != "" { // to read the walk after the run; the folder is the person's
		b, _ := json.MarshalIndent(a.log, "", " ")
		_ = os.WriteFile(filepath.Join(d, filepath.Base(a.dir)+".json"), b, 0o600)
	}
}

func (a *real) Say(t testing.TB, turn int, words string) {
	t.Helper()
	args := []string{"-p", words, "--output-format", "stream-json", "--verbose"}
	tools := "Bash Read Write Edit Glob Grep mcp__plugin_se_se"
	if servers := a.m.servers(t, a.dir); servers == nil {
		args = append(args, "--agent", "se:se")
	} else {
		b, err := json.Marshal(map[string]any{"mcpServers": servers})
		if err != nil {
			t.Fatal(err)
		}
		args = append(args, "--mcp-config", string(b))
		for name := range servers {
			tools += " mcp__" + name
		}
	}
	args = append(args, "--allowedTools", tools)
	if model := os.Getenv("SE_REAL_MODEL"); model != "" {
		args = append(args, "--model", model)
	}
	if a.chat != "" {
		args = append(args, "--resume", a.chat)
	}
	ctx, cancel := context.WithTimeout(context.Background(), realTurn)
	defer cancel()
	c := exec.CommandContext(ctx, a.m.find("claude"), args...)
	c.Dir, c.Env = a.dir, a.m.Env
	out, err := c.Output()
	calls := map[string]int{} // where each call stands in the log
	for _, l := range strings.Split(string(out), "\n") {
		var e struct {
			Type    string
			Session string  `json:"session_id"`
			Cost    float64 `json:"total_cost_usd"`
			IsError bool    `json:"is_error"`
			Result  string
			Output  string // of a hook
			Message struct{ Content json.RawMessage }
		}
		if json.Unmarshal([]byte(l), &e) != nil {
			continue
		}
		if e.Session != "" {
			a.chat = e.Session
		}
		if e.Type == "result" {
			a.Cost += e.Cost
			if e.IsError {
				t.Fatalf("turn %d: the agent failed: %s", turn, e.Result)
			}
		}
		var hook answer
		if e.Output != "" && json.Unmarshal([]byte(e.Output), &hook) == nil && hook.Specific.Context != "" {
			a.log = append(a.log, Event{turn, "given", strings.TrimSpace(hook.Specific.Context)})
		}
		var parts []struct {
			Type, Text, Name, ID string
			Input                map[string]any
			ToolUse              string `json:"tool_use_id"`
			Content              json.RawMessage
		}
		if json.Unmarshal(e.Message.Content, &parts) != nil {
			continue
		}
		for _, p := range parts {
			switch p.Type {
			case "text":
				if e.Type == "assistant" {
					a.log = append(a.log, Event{turn, "says", p.Text})
				}
			case "tool_use":
				calls[p.ID] = len(a.log)
				if p.Name == "ToolSearch" { // it loads the tools it names, and calls none
					calls[p.ID] = -1
					continue
				}
				a.log = append(a.log, Event{turn, "call", callText(p.Name, p.Input)})
			case "tool_result":
				if calls[p.ToolUse] < 0 {
					continue
				}
				a.log = answered(a.log, calls, p.ToolUse, Event{turn, "answer", resultText(p.Content)})
			}
		}
	}
	if err != nil {
		t.Fatalf("turn %d: claude: %v", turn, err)
	}
}

// answered puts the answer after its call id: an agent can make several calls at once, and their answers come later.
func answered(log []Event, calls map[string]int, id string, answer Event) []Event {
	at, ok := calls[id]
	if !ok {
		return append(log, answer)
	}
	for c, i := range calls {
		if i > at {
			calls[c] = i + 1
		}
	}
	return slices.Insert(log, at+1, answer)
}

func TestAnAnswerStandsAfterItsCall(t *testing.T) {
	log := []Event{{1, "call", "a"}, {1, "call", "b"}, {1, "call", "c"}}
	calls := map[string]int{"1": 0, "2": 1, "3": 2}
	for _, id := range []string{"1", "3", "2"} {
		log = answered(log, calls, id, Event{1, "answer", id})
	}
	var got []string
	for _, e := range log {
		got = append(got, e.Text)
	}
	if !slices.Equal(got, []string{"a", "1", "b", "2", "c", "3"}) {
		t.Errorf("the log %v", got)
	}
}

// resultText gives the text of a tool's result: a text, or a list of parts.
func resultText(b json.RawMessage) string {
	var s string
	if json.Unmarshal(b, &s) == nil {
		return s
	}
	var parts []struct{ Text string }
	_ = json.Unmarshal(b, &parts)
	var out []string
	for _, p := range parts {
		out = append(out, p.Text)
	}
	return strings.Join(out, "\n")
}
