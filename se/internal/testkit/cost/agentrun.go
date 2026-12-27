package cost

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"se/internal/agent"
)

// AgentStep is one tool call of an agent run: the wait for the model before it, the time of the tool, and the guidance
// that the call loads ("" for none).
type AgentStep struct {
	Call        agent.Call
	Model, Tool time.Duration
	Guidance    string
}

// AgentRun is the record of an agent run (CK5.7): its steps, and the guidance that SE loaded by itself.
type AgentRun struct {
	Steps  []AgentStep
	Loaded []string // "<kind> <name> (step <step>)"
	// Wall is the time from the request to the answer, and Model the part of it that waited for the model.
	Wall, Model time.Duration
}

// Counted is the time that a requirement of the agent's request counts: without the model's (Q2).
func (r AgentRun) Counted() time.Duration { return r.Wall - r.Model }

// AgentRecord gives the steps of the entries of a transcript, one per tool call. The calls of one message run together:
// each has the time to the answer of them all, and the first one the wait for the model.
func AgentRecord(entries []agent.Entry) []AgentStep {
	var out []AgentStep
	var asked time.Time // when the model got what it answers
	for i, e := range entries {
		if e.Kind == "user" || asked.IsZero() {
			asked = e.At
		}
		wait := e.At.Sub(asked)
		for _, c := range e.Calls {
			s := AgentStep{Call: c, Model: wait, Guidance: GuidanceLoad(c)}
			wait = 0
			if j := slices.IndexFunc(entries[i:], func(n agent.Entry) bool { return n.Kind == "user" }); j >= 0 {
				s.Tool = entries[i+j].At.Sub(e.At)
			}
			out = append(out, s)
		}
		if len(e.Calls) > 0 {
			asked = e.At // a second message before the answer of the tool has no wait of its own to count again
		}
	}
	return out
}

var (
	// guidanceFile is a file that tells an agent how to work.
	guidanceFile = regexp.MustCompile(`(?:^|/)(?:process/guidance/|\.claude/(?:skills|agents)/|(?:CLAUDE|AGENTS)\.md$)`)
	// helpCall is a shell command that prints help or the guidance of SE.
	helpCall = regexp.MustCompile(`(?m)(?:^|[;&|(])[ \t]*(?:\w+=\S*[ \t]+|timeout[ \t]+\S+[ \t]+)*(` +
		`(?:\S*/)?se[ \t]+(?:--chat \S+[ \t]+)?(?:help|explain)\b[^;&|\n]*|(?:\S*/)?se[ \t](?:[^;&|(\n]*[ \t])?-h\b|[^;&|(\n]*[ \t]--help\b)`)
	guideTool = regexp.MustCompile(`^mcp__.*se__se_(?:help|doc_get)$`)
)

// GuidanceLoad names the guidance that the call loads: a skill, a page of help or a file of guidance; "" for none.
func GuidanceLoad(c agent.Call) string {
	switch {
	case c.Tool == "Skill":
		return "skill " + c.Input
	case guideTool.MatchString(c.Tool):
		return strings.TrimSpace(c.Tool[strings.LastIndex(c.Tool, "__")+2:] + " " + c.Input)
	case c.Tool == "Read" && guidanceFile.MatchString(strings.ReplaceAll(c.Path, `\`, "/")):
		return c.Path
	case c.Command != "":
		if m := helpCall.FindStringSubmatch(c.Command); m != nil {
			return strings.TrimSpace(m[1])
		}
	}
	return ""
}

// what names the call in a line: its tool with its command, path or input.
func (s AgentStep) what() string {
	return strings.TrimSpace(s.Call.Tool + " " + strings.Join(strings.Fields(cmp.Or(s.Call.Command, s.Call.Path, s.Call.Input)), " "))
}

// Guidance gives each guidance that the run loaded and that is not in may, with its step: what a call of the agent loaded,
// and what SE loaded by itself. may names one of SE without its step: "rule push".
func (r AgentRun) Guidance(may []string) []string {
	var out []string
	for i, s := range r.Steps {
		if s.Guidance != "" && !slices.Contains(may, s.Guidance) {
			out = append(out, fmt.Sprintf("step %d: %s", i+1, s.Guidance))
		}
	}
	for _, l := range r.Loaded {
		if name, _, _ := strings.Cut(l, " (step "); !slices.Contains(may, name) {
			out = append(out, "loaded by SE: "+l)
		}
	}
	return out
}

// Slowest names the n steps with the longest time of the tool.
func (r AgentRun) Slowest(n int) string {
	order := make([]int, len(r.Steps))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(r.Steps[b].Tool, r.Steps[a].Tool) })
	var out []string
	for _, i := range order[:min(n, len(order))] {
		out = append(out, fmt.Sprintf("step %d (%s): %s", i+1, r.Steps[i].what(), r.Steps[i].Tool.Round(time.Millisecond)))
	}
	return strings.Join(out, "; ")
}

// Table gives the record as lines with tabs: a step, its call, the wait for the model, the time of the tool and the
// guidance; then what SE loaded, and the sum.
func (r AgentRun) Table() string {
	lines := []string{"step\tcall\tmodel\ttool\tguidance"}
	sec := func(d time.Duration) string { return fmt.Sprintf("%.1f s", d.Seconds()) }
	for i, s := range r.Steps {
		lines = append(lines, fmt.Sprintf("%d\t%s\t%s\t%s\t%s", i+1, s.what(), sec(s.Model), sec(s.Tool), s.Guidance))
	}
	for _, l := range r.Loaded {
		lines = append(lines, "-\tloaded by SE\t\t\t"+l)
	}
	return strings.Join(append(lines, fmt.Sprintf("all\tcounted %s of %s\t%s\t\t", sec(r.Counted()), sec(r.Wall), sec(r.Model))), "\n") + "\n"
}
