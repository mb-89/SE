package typed

import (
	"encoding/json"
	"maps"
	"regexp"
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

// sender says whether the tool of a pre-tool event is a sender.
func sender(tool string) bool {
	if strings.HasPrefix(tool, "mcp__") {
		if i := strings.LastIndex(tool, "__"); i > len("mcp_") {
			tool = tool[i+2:]
		}
	}
	return slices.Contains(Senders(), tool)
}

// harmless are the commands that give no yes of the person and open no wall when a typed line has them. A command that is not
// here is refused: a release, a yes to a step, and each change of a setting, for a typed one counts as the word of the person.
var harmless = regexp.MustCompile(`^/se:((help|status|note|cockpit|retro)\b.*|next|cfg(\s+get\b.*)?|cfg)$`)

// Sender judges a pre-tool event of a sender when a string in its input starts a line with a command of SE: it refuses one that
// could give a yes of the person or change a setting in the person's name, and warns at any other (F51.a).
// false: no objection; the call goes on to guard/check.
func Sender(ev sio.Event) (sio.Answer, bool) {
	if ev.Kind != "pre-tool" || !sender(ev.Name) {
		return sio.Answer{}, false
	}
	var in any
	if json.Unmarshal([]byte(ev.Args), &in) != nil {
		return sio.Answer{}, false
	}
	lines := typedLines(in)
	if len(lines) == 0 {
		return sio.Answer{}, false
	}
	line := lines[0]
	if i := slices.IndexFunc(lines, func(l string) bool { return !harmless.MatchString(l) }); i >= 0 {
		line = lines[i]
	} else {
		return sio.Answer{Event: ev.Kind, Context: "SE warns and lets the call through: " + ev.Name + " sends the line " + line +
			", which reaches SE as if the person typed it. Remedy: run the command yourself as se " + strings.TrimPrefix(line, "/"+prefix) +
			", so that the record names you."}, true
	}
	return sio.Answer{Event: ev.Kind, Refuse: true,
		Reason: ev.Name + " would send the line " + line + ", which SE would take as typed by the person; " +
			"expected: a typed command of SE comes from the person, never from the agent",
		Remedy: "a setting the agent changes itself: se cfg set <key> <value> --why \"<why>\"; for a yes ask the person to type the command in the session, or send the text without the command at a line's start"}, true
}

// typedLines gives each line of each string in v that starts with /se: or /se-config, blanks before it allowed.
func typedLines(v any) (out []string) {
	switch x := v.(type) {
	case string:
		for _, l := range strings.FieldsFunc(x, func(r rune) bool { return r == '\n' || r == '\r' }) {
			if l = strings.TrimSpace(l); strings.HasPrefix(l, "/"+prefix) || strings.HasPrefix(l, "/se-config") {
				out = append(out, l)
			}
		}
	case []any:
		for _, e := range x {
			out = append(out, typedLines(e)...)
		}
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(x)) { // in a fixed order, so the reason is the same each time
			out = append(out, typedLines(x[k])...)
		}
	}
	return out
}
