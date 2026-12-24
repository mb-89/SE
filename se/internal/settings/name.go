// Package settings holds what others read of the settings: their names, the settings files as they are written, and the
// settings in force. Their owner is the package effective, and the components of a project stand in the package components.
package settings

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve/spelling"
)

// ModuleName is the module's own name, the element of its module.yaml (MOD1.8). Its packages open their hub port by it
// and write as it; no other package names it.
const ModuleName = "settings"

// Name is the value this package writes.
const Name = "settings/effective"

// ProjectFile is the project's settings file at the top of the project (DEC-U13).
const ProjectFile = sio.ProjectFile

// The sources of a value (contracts.cue, #Settings.source).
const (
	FromDefault = api.FromDefault
	FromProject = "project"
	FromSession = "session"
)

// The requests the owner answers.
const (
	GetName   = "cfg/get"
	SetName   = "cfg/set"
	ResetName = "cfg/reset"
)

// Chats is the folder of the chat layers: <chat>.yaml.
const Chats = ".se/sessions/"

// ChatFile is the file of the chat layer, or "" when the chat names no file.
func ChatFile(chat string) string {
	if chat == "" || chat == "." || chat == ".." || strings.ContainsAny(chat, `/\`) {
		return ""
	}
	return Chats + chat + ".yaml"
}

// NoMark says what a project with no mark adds: the finding of the owner, and the line at the start of a session.
func NoMark() *msg.Refusal {
	return msg.Refuse(errid.SettingsNoMark, ProjectFile+" has no key project:, the mark of an SE project; SE still checks here",
		"an SE project has the key project: in "+ProjectFile, "run se new here: it adds the key")
}

// block is the highest level: only it refuses an act.
const block = "block"

// Levels are the values of rule.<id>.level, weakest first: off says nothing, and only block refuses an act.
func Levels() []string { return []string{"off", "info", "warning", "error", "critical", block} }

// NoLevel gives the refusal of a key that sets the level of an entry that is fixed, which says why; nil for any other key. where is the
// place of the key.
func NoLevel(es []errid.Entry, key, where string) *msg.Refusal {
	i := slices.IndexFunc(es, func(e errid.Entry) bool { return e.Fixed != "" && key == api.LevelKey(e.ID.String()) })
	if i < 0 {
		return nil
	}
	return msg.Refuse(errid.SettingsLevelFixed, where+" sets the level of "+es[i].ID.String()+", which is fixed: "+es[i].Fixed,
		"the level of a rule; an error that stops what you asked has nothing to turn down", "remove "+key+" from "+where)
}

// InForce gives the settings of a value of settings/effective that are in force in the chat, by key; "" is the project
// with no chat. A message of another type is refused with Q5.
func InForce(v sio.Value, chat string) (map[string]*msg.Settings, error) {
	out := map[string]*msg.Settings{}
	for _, m := range v.Messages {
		s, ok := m.(*msg.Settings)
		if !ok {
			return nil, msg.Refuse(errid.MsgType, Name+" holds a "+msg.NameOf(m)+", not a settings message",
				Name+" holds settings", "fix the writer of "+Name)
		}
		if s.Session == "" || s.Session == chat { // a chat's own values come after the project's
			out[s.Key] = s
		}
	}
	return out, nil
}

// Closest gives the keys near to name: those with name as their dotted start or end, else those that a slip of the hand
// makes of it (spelling.Near); none when no key is near. Ported from old SE (state/setting.go, Schema.closest).
func Closest(keys []string, name string) []string {
	var near []string
	for _, k := range keys {
		if strings.HasPrefix(k, name+".") || strings.HasSuffix(k, "."+name) {
			near = append(near, k)
		}
	}
	if len(near) > 0 {
		return near
	}
	return spelling.Near(name, keys)
}

// NeedsReason says whether the value v of a layer does not apply because it has no reason: a rule that blocks by its default def
// comes with one, when somebody turns it down.
func NeedsReason(v, def any, why string) bool {
	return def == block && fmt.Sprint(v) != fmt.Sprint(def) && strings.TrimSpace(why) == ""
}

// Look asks the owner of the settings over the port p to look at the settings files: an edit of a moment ago holds then.
// With no owner the settings stay as they were written last, and a reader of them says that nobody writes them.
func Look(p sio.HubPort) error {
	_, err := p.Call(GetName, &msg.Request{Kind: GetName, Args: map[string]any{"query": "project.name"}, Actor: "agent"})
	var r *msg.Refusal
	if errors.As(err, &r) && r.ID == errid.HubUnanswered {
		return nil
	}
	return err
}
