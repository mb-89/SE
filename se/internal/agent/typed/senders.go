package typed

import (
	"encoding/json"
	"slices"
	"strings"

	sio "se/internal/io"
)

// Senders are the tools that send a prompt into a session or start a session with one (T6, SP7 finding 1). A command of
// SE they send would reach the hook as if the person typed it. An MCP tool is named by the part after its server (mcp__<server>__<name>).
// AB4 reads this list.
func Senders() []string {
	return []string{"CronCreate", "ScheduleWakeup", "SendMessage", "RemoteTrigger", "send_message", "send_later",
		"create_trigger", "update_trigger", "fire_trigger", "create_session", "start_session", "spawn_task"}
}

// Sender refuses a pre-tool event of a sender when a text in its input starts a line with a command of SE, blanks before it
// allowed. false: no objection; the call goes on to sentinel/check.
func Sender(ev sio.Event) (sio.Answer, bool) {
	tool := ev.Name
	if i := strings.LastIndex(tool, "__"); strings.HasPrefix(tool, "mcp__") && i > len("mcp_") {
		tool = tool[i+2:]
	}
	if ev.Kind != "pre-tool" || !slices.Contains(Senders(), tool) {
		return sio.Answer{}, false
	}
	for in := json.NewDecoder(strings.NewReader(ev.Args)); ; {
		next, err := in.Token()
		if err != nil { // the end
			return sio.Answer{}, false
		}
		text, _ := next.(string)
		for line := range strings.SplitSeq(text, "\n") {
			if line = strings.TrimSpace(line); strings.HasPrefix(line, "/"+prefix) {
				return sio.Answer{Event: ev.Kind, Refuse: true,
					Reason: ev.Name + " would send the line " + line + ", which SE would take as typed by the person; " +
						"expected: a typed command of SE comes from the person, never from the agent",
					Remedy: "ask the person to type the command in the session, or send the text without the command at a line's start"}, true
			}
		}
	}
}
