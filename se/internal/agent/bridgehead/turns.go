package bridgehead

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/prose/issuerefs"
	"se/internal/sentinel"
)

// VoiceName is the request that checks a message of the agent (F32.h).
const VoiceName = "voice/check"

// maxAgain is how often SE lets the agent write one message again. After that the message stands, with a hint: no message loops.
const maxAgain = 2

// Turns keeps what SE knows of the turn of each chat: what the person named, whether the agent looked at its work, how
// often it wrote its message again, and the hint for the next prompt. It is in the daemon only, and it holds no prompt and no message but
// the first words of a sentence that the hint names. The zero value is ready.
type Turns struct {
	mu sync.Mutex
	of map[string]*turn
}

type turn struct {
	known  []string // the numbers and the IDs in the prompt of the person
	looked bool     // a test, a check or a look ran since the last change, or SE cannot know it
	now    bool     // one of them ran in this turn
	again  int      // how often the agent was told to write the message of this turn again
	hint   string   // what the next prompt brings to the agent, once
}

// turnsMost is how many chats Turns keeps: a daemon runs for weeks. A chat that goes loses a hint.
const turnsMost = 64

// at gives the turn of the chat. The caller holds mu.
func (t *Turns) at(chat string) *turn {
	if t.of[chat] == nil {
		if t.of == nil || len(t.of) >= turnsMost {
			t.of = map[string]*turn{}
		}
		t.of[chat] = &turn{looked: true} // the daemon can be younger than the chat
	}
	return t.of[chat]
}

// heard takes what the event says of the turn of its chat.
func (t *Turns) heard(ev sio.Event) {
	if t == nil || ev.Chat == "" {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	switch ev.Kind {
	case "session-end":
		delete(t.of, ev.Chat)
	case "prompt":
		n := t.at(ev.Chat)
		n.known, n.again, n.now = issuerefs.Refs(ev.Args), 0, false
	case "session-start":
		if src := source(ev); src == "startup" || src == "clear" {
			t.at(ev.Chat).looked = false
		}
	case "pre-tool":
		a, ok := Action(ev)
		if !ok {
			return
		}
		switch n := t.at(ev.Chat); sentinel.Shows(a) {
		case sentinel.Looked:
			n.looked, n.now = true, true
		case sentinel.Changed:
			// The report of a subagent is a look of the agent at what it did. An edit after a look of the same turn is mostly a small one.
			if !n.now && !ofSubagent(ev) {
				n.looked = false
			}
		}
	}
}

// ofSubagent says whether an agent below the one of the session makes the call.
func ofSubagent(ev sio.Event) bool {
	var m struct {
		Agent string `json:"agent_id"`
	}
	return json.Unmarshal(ev.Raw, &m) == nil && m.Agent != ""
}

// Hint gives what SE says to the agent of its last message, and forgets it; "" for nothing.
func (t *Turns) Hint(chat string) string {
	if t == nil {
		return ""
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.of[chat] == nil {
		return ""
	}
	text := t.of[chat].hint
	t.of[chat].hint = ""
	return text
}

// ended has the last message of a turn checked, and gives the answer to its end. A finding is a hint for the next prompt, for any
// text at the end of a turn makes the agent go on. Only one at the level error or above does that: the agent writes the
// message again. No check, no answer: a message never waits for SE.
func (t *Turns) ended(ev sio.Event, h sio.Hub) sio.Answer {
	out := sio.Answer{Event: ev.Kind}
	if t == nil || h == nil || ev.Chat == "" || strings.TrimSpace(ev.Args) == "" {
		return out
	}
	t.mu.Lock()
	known, looked := t.at(ev.Chat).known, t.at(ev.Chat).looked
	t.mu.Unlock()
	p, err := h.Port(Instance)
	if err != nil {
		return out
	}
	args := map[string]any{"text": ev.Args, "looked": looked}
	if len(known) > 0 {
		args["known"] = known
	}
	ms, err := p.Call(VoiceName, &msg.Request{Kind: VoiceName, Args: args, Actor: "agent", Session: ev.Chat})
	if err != nil {
		return out
	}
	lines, stops := told(ms)
	t.mu.Lock()
	defer t.mu.Unlock()
	n := t.at(ev.Chat)
	n.hint = ""
	switch {
	case lines == "":
	case stops && n.again < maxAgain:
		n.again++
		out.Block = true
		out.Reason = "SE: a rule of this project does not let your last message stand. Write the whole message again without these faults, and do not name this note.\n" + lines
	default:
		n.hint = "[SE] your last message broke rules of SE for a message to the person. Do not send it again; avoid this from now on.\n" + lines
	}
	return out
}

// told gives one line for each rule of the findings, with its first finding, and says whether one of them stops the message.
func told(ms []msg.Message) (lines string, stops bool) {
	var first []*msg.Finding
	n := map[string]int{}
	for _, m := range ms {
		f, ok := m.(*msg.Finding)
		if !ok {
			continue
		}
		stops = stops || slices.Contains([]string{"error", "critical"}, f.Severity)
		if n[f.Rule]++; n[f.Rule] == 1 {
			first = append(first, f)
		}
	}
	var out []string
	for _, f := range first {
		more := ""
		if n[f.Rule] > 1 {
			more = fmt.Sprintf(" (and %d more)", n[f.Rule]-1)
		}
		out = append(out, "- "+f.Severity+" "+f.Rule+": "+f.Cause+more+"; remedy: "+f.Remedy)
	}
	return strings.Join(out, "\n"), stops
}
