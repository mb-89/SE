package agent

// guidance.go gives each agent session the guidance of its step, and no more (AB1.4, IF1.c): one block of text, the
// step context, from the hub values work/state and steps/resolved. The block holds the texts themselves: the agent
// reads no file for its guidance.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	sio "se/internal/io"
	"se/internal/msg"
)

// guidanceRule is the step context rule: the order, the headings and the words. Go holds none of them.
//
//go:embed guidance.cue
var guidanceRule string

// The hub values the step context reads, through the agent's ports status and step (module.yaml).
const (
	StateName = "work/state"
	StepsName = "steps/resolved"
)

// StepContext gives the step in work and the lines of its step context: its step model, the text of each of its
// notes and the names of its tool notes. No step in work, no steps/resolved or the step not in it: no lines. An
// error is a port error, or a broken rule.
func StepContext(p sio.HubPort) (step string, lines []string, err error) {
	v, err := p.Read(StateName)
	if err != nil {
		return "", nil, err
	}
	if v.Provided && len(v.Messages) == 1 {
		if st, ok := v.Messages[0].(*msg.State); ok {
			step, _ = st.Values["step"].(string)
		}
	}
	if step == "" {
		return "", nil, nil
	}
	in := struct { // what is not there has its default in the rule
		Step     string              `json:"step"`
		Found    bool                `json:"found"`
		Guidance []string            `json:"guidance,omitempty"`
		Tools    []string            `json:"tools,omitempty"`
		Model    map[string][]string `json:"model,omitempty"`
		Texts    map[string]string   `json:"texts,omitempty"`
	}{Step: step}
	steps, err := p.Read(StepsName)
	if err != nil {
		return "", nil, err
	}
	for _, m := range steps.Messages {
		if s, ok := m.(*msg.Step); ok && s.ID == step {
			in.Found, in.Guidance, in.Tools, in.Model, in.Texts = true, s.Guidance, s.Tools, s.Model, s.Texts
			break
		}
	}
	lines, err = Lines("guidance.cue", guidanceRule, in)
	return step, lines, err
}

// Lines gives out.lines of the CUE rule in the file name for in, the JSON input of the rule (its field in).
func Lines(name, rule string, in any) ([]string, error) {
	b, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	ctx := cuecontext.New()
	r := ctx.CompileString(rule, cue.Filename(name))
	if r.Err() != nil {
		return nil, fmt.Errorf("%s: %w", name, r.Err())
	}
	data := ctx.CompileBytes(b, cue.Filename("in.json"))
	if data.Err() != nil {
		return nil, data.Err()
	}
	var lines []string
	if err := r.FillPath(cue.ParsePath("in"), data).LookupPath(cue.ParsePath("out.lines")).Decode(&lines); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return lines, nil
}

// Guide gives the step context to the chats of one workspace, and remembers per chat the step it gave last. The
// memory is in the daemon only: after a restart, the next prompt gives the block once more. Its zero value is ready;
// a nil Guide gives the block at each session start and nothing at a prompt.
type Guide struct {
	mu   sync.Mutex
	last map[string]string // by chat: the step whose block the chat got last
}

// Context gives the lines of the step context for the hook event kind of chat: at a session start always (with
// every source, the context is new or lost), at a prompt only when the step differs from the one the chat got
// last, at any other event none. source is the source of a session start. A port error gives no lines: a stalled
// SE must never stall the agent (C25).
func (g *Guide) Context(p sio.HubPort, chat, kind, source string) []string {
	if kind != "session-start" && (kind != "prompt" || g == nil) {
		return nil
	}
	step, lines, err := StepContext(p)
	if err != nil {
		return nil
	}
	if g == nil {
		return lines
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.last == nil {
		g.last = map[string]string{}
	}
	if kind == "prompt" && g.last[chat] == step {
		return nil
	}
	g.last[chat] = step
	return lines
}
