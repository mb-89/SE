package help

// This file is EX1.2: help answers where a value comes from (F8.g). A question that names a setting key and asks for
// its value or its source gets one line: the key, the value and one source label (changed at bless). The details are
// one click away: the link to the key's help entry, and se cfg get <key> for who set it and why.

import (
	"fmt"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
)

// SettingsName is the value of the effective settings that help reads (wiring.yaml, help.settings).
const SettingsName = settings.Name

// label gives the one-word source label of a source of settings/effective.
func label(source string) string {
	switch source {
	case settings.FromProject:
		return settings.ProjectFile
	case settings.FromSession:
		return "chat"
	}
	return source
}

// asking gives the words that ask for a value or its source.
func asking() []string {
	return []string{"where", "source", "value", "from", "come", "comes", "set", "resolve", "resolved", "resolves",
		"who"}
}

// SettingsOf gives the settings of a value of settings/effective as a reader gets it. Help keeps no copy (DEC-U46).
func SettingsOf(v sio.Value) ([]*msg.Settings, error) {
	var out []*msg.Settings
	for _, m := range v.Messages {
		s, ok := m.(*msg.Settings)
		if !ok {
			return nil, &msg.Refusal{Cause: fmt.Sprintf("%s holds a %s, not a settings message", SettingsName,
				msg.NameOf(m)), Expectation: SettingsName + " holds settings messages",
				Remedy: "check the writer of " + SettingsName}
		}
		out = append(out, s)
	}
	return out, nil
}

// ReadSettings reads one settings message from its bytes. A newer major version is refused with Q5.
func ReadSettings(data []byte) (*msg.Settings, error) {
	s := &msg.Settings{}
	if err := msg.DecodeInto(data, s); err != nil {
		return nil, err
	}
	return s, nil
}

// Resolve answers a question that names a setting key or a template field and asks for its value or its source.
// It says false for any other question; EX1.1's search answers that. A bare key is no resolve question, so the link
// of a resolve answer reaches the key's help entry.
func Resolve(ss []*msg.Settings, es []Entry, question string) (*msg.Answer, bool) {
	toks := tokens(question)
	if !slices.ContainsFunc(toks, func(w string) bool { return slices.Contains(asking(), w) }) {
		return nil, false
	}
	var keys []string
	firsts := map[string]bool{}
	for _, s := range ss {
		keys = append(keys, s.Key)
		firsts[strings.SplitN(s.Key, ".", 2)[0]] = true
	}
	for _, w := range toks {
		if !dotted(w) {
			continue
		}
		if i := slices.IndexFunc(ss, func(s *msg.Settings) bool { return s.Key == w }); i >= 0 {
			return value(ss[i]), true
		}
	}
	for _, w := range toks {
		if !dotted(w) || slices.ContainsFunc(es, func(e Entry) bool { return strings.EqualFold(e.Topic, w) }) {
			continue
		}
		if firsts[strings.SplitN(w, ".", 2)[0]] {
			near := settings.Closest(keys, w)
			return &msg.Answer{Stamp: stamp(), Lines: near,
				Text: fmt.Sprintf("no setting %s; the closest keys follow (se cfg get * lists them all)", w)}, true
		}
		return &msg.Answer{Stamp: stamp(),
			Text: w + " names no setting; for a template field SE cannot say the source until the template model " +
				"(PS2.1) is built",
			Lines: []string{"ask for a setting instead, for example: se help where does guard.git.force-push come from"}}, true
	}
	return nil, false
}

// value is the answer for one setting: one line, the link to its help entry, and the command for who and why.
func value(s *msg.Settings) *msg.Answer {
	return &msg.Answer{Stamp: stamp(), Text: fmt.Sprintf("%s: %v, source: %s", s.Key, s.Value, label(s.Origin)),
		Link:  "se help " + s.Key,
		Lines: []string{"se cfg get " + s.Key + " shows who set it and why; help runs nothing"}}
}

// tokens gives the words of a question in lower case, with quotes and end marks cut off.
func tokens(q string) []string {
	var out []string
	for _, f := range strings.Fields(strings.ToLower(q)) {
		if w := strings.Trim(f, "`'\"?!,;:.()"); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// dotted says whether w has the form of a key or a field: two or more parts joined by dots, each part a letter
// first, then letters, digits or hyphens.
func dotted(w string) bool {
	parts := strings.Split(w, ".")
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts {
		if p == "" || p[0] < 'a' || p[0] > 'z' || strings.Trim(p, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" {
			return false
		}
	}
	return true
}
