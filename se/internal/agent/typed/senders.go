package typed

import (
	"encoding/json"
	"slices"
	"strings"

	sio "se/internal/io/port"
)

// Senders are the tools that send a prompt into a session or start a session with one (T6, SP7 finding 1). A command of
// SE they send would reach the hook as if the person typed it. An MCP tool is named by the part after its server (mcp__<server>__<name>).
// AB4 reads this list.
func Senders() []string {
	return []string{"CronCreate", "ScheduleWakeup", "SendMessage", "RemoteTrigger", "send_message", "send_later",
		"create_trigger", "update_trigger", "fire_trigger", "create_session", "start_session", "spawn_task"}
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

// Sender refuses a pre-tool event of a sender when a string in its input starts a line with a command of SE, blanks before it allowed.
// false: no objection; the call goes on to sentinel/check.
func Sender(ev sio.Event) (sio.Answer, bool) {
	if ev.Kind != "pre-tool" || !sender(ev.Name) {
		return sio.Answer{}, false
	}
	in := json.NewDecoder(strings.NewReader(ev.Args))
	for {
		word, err := in.Token()
		if err != nil { // the end
			return sio.Answer{}, false
		}
		text, _ := word.(string)
		for _, line := range strings.Split(text, "\n") {
			if line = strings.TrimSpace(line); strings.HasPrefix(line, "/"+prefix) {
				return sio.Answer{Event: ev.Kind, Refuse: true,
					Reason: ev.Name + " would send the line " + line + ", which SE would take as typed by the person; " +
						"expected: a typed command of SE comes from the person, never from the agent",
					Remedy: "ask the person to type the command in the session, or send the text without the command at a line's start"}, true
			}
		}
	}
}
