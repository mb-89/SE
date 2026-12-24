package api

import (
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// The level of a finding (ER1.7), for each writer of findings: those of the modules and the hub itself.

// FromDefault is the source of a setting that nobody set.
const FromDefault = "default"

// LevelKey is the key of the level of the entry id of the register.
func LevelKey(id string) string { return "rule." + id + ".level" }

// RuleID gives the ID of the rule that SE names name, else the name: a rule of an installed module is not in here.
func RuleID(name string) string {
	name = strings.TrimPrefix(name, "guard.") // as an older SE named the setting
	for _, e := range errid.Rules() {
		if e.Name == name {
			return e.ID.String()
		}
	}
	return name
}

// Leveled gives fs at the levels that the person set in settings (LevelOf): a finding set off is dropped.
func Leveled(fs []msg.Finding, settings sio.Value) []msg.Finding {
	out := make([]msg.Finding, 0, len(fs))
	for _, f := range fs {
		level, ok := LevelOf(settings, f.Rule, f.Severity)
		if !ok {
			continue
		}
		f.Severity = level
		out = append(out, f)
	}
	return out
}

// ChatLevels gives the levels that the person set in the chat, by the key of the level; none for a chat with none of its own.
func ChatLevels(settings sio.Value, chat string) map[string]string {
	out := map[string]string{}
	for _, m := range settings.Messages {
		s, ok := m.(*msg.Settings)
		if !ok || chat == "" || s.Session != chat || !strings.HasPrefix(s.Key, "rule.") {
			continue
		}
		if l, ok := s.Value.(string); ok {
			out[s.Key] = l
		}
	}
	return out
}

// LevelOf gives the level of a finding of rule from settings/effective: off drops the finding (false). With no value of the
// person, the level that the check reported. The level of the project counts, never one of a chat: a push is for everyone.
func LevelOf(settings sio.Value, rule, reported string) (string, bool) {
	for _, m := range settings.Messages {
		s, ok := m.(*msg.Settings)
		if !ok || s.Session != "" || s.Key != LevelKey(rule) || s.Source == FromDefault {
			continue
		}
		l, _ := s.Value.(string)
		return l, l != "off"
	}
	return reported, true
}
