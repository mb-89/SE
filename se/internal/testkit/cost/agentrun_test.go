package cost

import (
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/agent"
)

// run is a transcript of a request with three calls, two of them in one message: the lines as Claude Code writes them.
var run = strings.Split(`{"type":"user","timestamp":"2026-12-21T10:00:00Z","message":{"content":"Set calc.Limit to 20 and push the change to dev."}}
{"type":"assistant","timestamp":"2026-12-21T10:00:04Z","message":{"id":"m1","content":[{"type":"tool_use","name":"Read","input":{"file_path":"/w/calc/calc.go"}},{"type":"tool_use","name":"Skill","input":{"skill":"se:push"}}]}}
{"type":"user","timestamp":"2026-12-21T10:00:05Z","message":{"content":[{"type":"tool_result"}]}}
{"type":"assistant","timestamp":"2026-12-21T10:00:08Z","message":{"id":"m2","content":[{"type":"tool_use","name":"Bash","input":{"command":"se push"}}]}}
{"type":"user","timestamp":"2026-12-21T10:00:38Z","message":{"content":[{"type":"tool_result"}]}}
{"type":"assistant","timestamp":"2026-12-21T10:00:40Z","message":{"id":"m3","content":[{"type":"text","text":"pushed"}]}}`, "\n")

// Q2.v: the record of a run has each tool call with the wait for the model, the time of the tool and its guidance. The
// model's time does not count.
func TestAgentRecordSteps(t *testing.T) {
	es, skips, err := agent.Read(agent.Harness, run)
	if err != nil || len(skips) > 0 {
		t.Fatalf("%v %v", skips, err)
	}
	r := AgentRun{Steps: AgentRecord(es), Loaded: []string{"rule push (step -)"}, Wall: 40 * time.Second, Model: 9 * time.Second}
	want := `step	call	model	tool	guidance
1	Read /w/calc/calc.go	4.0 s	1.0 s	
2	Skill se:push	0.0 s	1.0 s	skill se:push
3	Bash se push	3.0 s	30.0 s	
-	loaded by SE			rule push (step -)
all	counted 31.0 s of 40.0 s	9.0 s		
`
	if got := r.Table(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if got := r.Slowest(1); got != "step 3 (Bash se push): 30s" {
		t.Errorf("slowest: %s", got)
	}
	if got := r.Guidance(nil); !slices.Equal(got, []string{"step 2: skill se:push", "loaded by SE: rule push (step -)"}) {
		t.Errorf("guidance: %q", got)
	}
	if got := r.Guidance([]string{"skill se:push"}); !slices.Equal(got, []string{"loaded by SE: rule push (step -)"}) {
		t.Errorf("what SE loads by itself counts too: %q", got)
	}
	if got := r.Guidance([]string{"skill se:push", "rule push"}); len(got) != 0 {
		t.Errorf("each load is allowed: %q", got)
	}
}

// IF1.v: what loads guidance, and what does the work.
func TestGuidanceLoad(t *testing.T) {
	for want, cs := range map[string][]agent.Call{
		"skill se:push":          {{Tool: "Skill", Input: "se:push"}},
		"se_help push":           {{Tool: "mcp__plugin_se_se__se_help", Input: "push"}},
		"process/guidance/x.md":  {{Tool: "Read", Path: "process/guidance/x.md"}},
		"/w/CLAUDE.md":           {{Tool: "Read", Path: "/w/CLAUDE.md"}},
		"/h/.claude/skills/a.md": {{Tool: "Read", Path: "/h/.claude/skills/a.md"}},
		"se help push": {{Tool: "Bash", Command: "se help push"}, {Tool: "Bash", Command: "cd /w && se help push; ls"},
			{Tool: "Bash", Command: "cd /w\nse help push\nls"}, {Tool: "Bash", Command: "PATH=/x:$PATH se help push"}, {Tool: "Bash", Command: "timeout 5 se help push"}},
		"se push -h":           {{Tool: "Bash", Command: "se push -h"}, {Tool: "Bash", Command: "cd /w && se push -h | head"}},
		"se --chat c1 explain": {{Tool: "Bash", Command: "se --chat c1 explain"}},
		"git --help":           {{Tool: "Bash", Command: "git --help"}},
		"": {{Tool: "Edit", Path: "calc/calc.go"}, {Tool: "Read", Path: "calc/calc.go"}, {Tool: "Bash", Command: "se test"},
			{Tool: "Bash", Command: "se push"}, {Tool: "Bash", Command: "grep -rn helper calc"}, {Tool: "Bash", Command: "se state\ngrep -h Limit calc.go"}, {Tool: "mcp__plugin_se_se__se_push"}},
	} {
		for _, c := range cs {
			if got := GuidanceLoad(c); got != want {
				t.Errorf("%+v: %q, want %q", c, got, want)
			}
		}
	}
}
