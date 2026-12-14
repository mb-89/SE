package typed

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	sio "se/internal/io"
)

// Senders are the tools that send a prompt into a session (T6, SP7 finding 1). A /se: line they send would reach
// the hook as if the person typed it. An MCP tool is named by the part after its server (mcp__<server>__<name>).
// AB4 reads this list.
func Senders() []string {
	return []string{"CronCreate", "ScheduleWakeup", "SendMessage", "RemoteTrigger", "send_message", "send_later",
		"create_trigger"}
}

// sender says whether the tool of a pre-tool event is a sender.
func sender(tool string) bool {
	if strings.HasPrefix(tool, "mcp__") {
		if i := strings.LastIndex(tool, "__"); i > len("mcp_") {
			tool = tool[i+2:]
		}
	}
	return slices.Contains(Senders(), tool)
}

// Sender refuses a pre-tool event of a sender when a string in its input starts a line with /se:. false: no
// objection; the call goes on to guard/check.
func Sender(ev sio.Event) (sio.Answer, bool) {
	if ev.Kind != "pre-tool" || !sender(ev.Name) {
		return sio.Answer{}, false
	}
	var in any
	if json.Unmarshal([]byte(ev.Args), &in) != nil {
		return sio.Answer{}, false
	}
	line, ok := typedLine(in)
	if !ok {
		return sio.Answer{}, false
	}
	return sio.Answer{Event: ev.Kind, Refuse: true,
		Reason: ev.Name + " would send the line " + line + ", which SE would take as typed by the person; " +
			"expected: a typed /se: command comes from the person, never from the agent",
		Remedy: "ask the person to type the command in the session, or send the text without /se: at a line's start"}, true
}

// typedLine gives the first line of a string in v that starts with /se:, blanks before it allowed.
func typedLine(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		for _, l := range strings.Split(x, "\n") {
			if l = strings.TrimSpace(l); strings.HasPrefix(l, "/"+prefix) {
				return l, true
			}
		}
	case []any:
		for _, e := range x {
			if l, ok := typedLine(e); ok {
				return l, true
			}
		}
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(x)) { // in a fixed order, so the reason is the same each time
			if l, ok := typedLine(x[k]); ok {
				return l, true
			}
		}
	}
	return "", false
}
