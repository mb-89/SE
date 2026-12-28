package harness

import (
	"encoding/json"
	"slices"
	"strings"
)

// Sender is who sent a message of a chat, as far as the record of the session tells.
type Sender int

const (
	Nobody Sender = iota // a scheduled task, another session, a notice of the harness
	Agent                // the agent of the chat
	Unsure               // perhaps the person: it answers nothing, and it takes an answer back
	Tapped               // the person sent it, and may not have typed it: an agent can write the text of a button
	Person               // the person typed it
)

// Message is one message of a chat.
type Message struct {
	Who  Sender
	Text string
}

// Messages gives the messages of the chat in the entries of its transcript, in their order. The rows are no documented contract of
// Claude Code: only the marks that SE knows for a typed message make it one of the person, and a missing or unknown one is in doubt.
func Messages(entries []string, chat string) []Message {
	var out []Message
	for _, e := range entries {
		var r row
		if json.Unmarshal([]byte(e), &r) != nil || r.Session != chat || r.Side {
			continue
		}
		m := Message{Who: r.sender()}
		switch {
		case r.Type == "assistant":
			m = Message{Agent, strings.Join(textBlocks(r.Message.Content), "\n")}
		case r.Type == "attachment":
			m.Text = strings.Join(textBlocks(r.Attachment.Prompt), "\n")
		default:
			m.Text = strings.Join(textBlocks(r.Message.Content), "\n")
		}
		if m.Text = strings.TrimSpace(m.Text); m.Who != Nobody && (m.Text != "" || m.Who != Agent) {
			out = append(out, m)
		}
	}
	return out
}

// row is an entry of a transcript, as far as Messages reads it.
type row struct {
	Type      string `json:"type"`
	Session   string `json:"sessionId"`
	Meta      bool   `json:"isMeta"`
	Side      bool   `json:"isSidechain"`
	Summary   bool   `json:"isCompactSummary"`
	Task      string `json:"scheduledTaskId"`
	Fire      string `json:"scheduledFireId"`
	Source    string `json:"promptSource"`
	RowSource string `json:"rowSource"`
	Turn      string `json:"turnOrigin"`
	senderMarks
	Message struct {
		Content any `json:"content"`
	} `json:"message"`
	Attachment struct {
		Type   string `json:"type"`
		Prompt any    `json:"prompt"`
		Mode   string `json:"commandMode"`
		Meta   bool   `json:"isMeta"`
		Human  bool   `json:"humanTurn"`
		senderMarks
	} `json:"attachment"`
}

// senderMarks are the marks of a message that say who sent it, and how.
type senderMarks struct {
	Origin struct {
		Kind string `json:"kind"`
	} `json:"origin"`
	NotTyped bool `json:"textNotTyped"`
	Perhaps  bool `json:"mayNotBeTyped"`
}

// sender says who sent the prompt of the row.
func (r row) sender() Sender {
	a := r.Attachment
	if r.Meta || r.Summary || r.Task != "" || r.Fire != "" {
		return Nobody
	}
	from, known := r.senderMarks, false
	switch {
	case r.Type == "user" && len(textBlocks(r.Message.Content)) > 0:
		known = r.Turn == "human" && r.RowSource == "" && slices.Contains([]string{"sdk", "typed"}, r.Source)
	case r.Type == "attachment" && a.Type == "queued_command": // sent while the agent works
		from, known = a.senderMarks, a.Mode == "prompt" && a.Human && !a.Meta && r.RowSource == ""
	default:
		return Nobody
	}
	switch {
	case from.Origin.Kind != "" && from.Origin.Kind != "human":
		return Nobody
	case from.Origin.Kind == "" || !known:
		return Unsure
	case r.NotTyped || r.Perhaps || a.NotTyped || a.Perhaps:
		return Tapped
	}
	return Person
}

// textBlocks gives the texts of a content; none when it holds the result of a tool.
func textBlocks(content any) []string {
	switch c := content.(type) {
	case string:
		return []string{c}
	case []any:
		var out []string
		for _, b := range c {
			m, _ := b.(map[string]any)
			if m["type"] == "tool_result" {
				return nil
			}
			if s, ok := m["text"].(string); ok && m["type"] == "text" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
