package state

import (
	"encoding/json"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/keep"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/settings/settingsfile"
	"se/internal/state/place"
)

// owner is the name under which this package writes files.
const owner = "work"

// SettingCall is the call E2.setting: {"key", "release"}; the chat is the caller's.
func SettingCall(x sio.IO, schema place.Schema, args json.RawMessage) (any, error) {
	var a struct {
		Key     string `json:"key"`
		Release bool   `json:"release"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	chat := x.Harness.Caller(x.Env).Chat
	if a.Release {
		chat = ""
	}
	return place.Read(x, schema, chat).Get(a.Key)
}

// Replay makes the changes rs of one chat anew, as the owner of the settings makes them (settings.Replay).
type Replay func(p sio.HubPort, f sio.Files, rs []*msg.Request) (b []byte, refused map[int]error, err error)

// Restored writes the settings file of the chat when it is gone (a restart of the machine), from the commands that the person typed in
// the chat, as its transcript has them (F11.b): /se:cfg set and reset, in order, each made as the owner of the settings makes it; a
// command that was refused then changes nothing now. lost says in one line which of them do not come back, once: the file then is there.
// With an error nothing is written, and the next call tries again.
func Restored(x sio.IO, chat string, replay Replay) (lost string, err error) {
	p := settingsfile.ChatFile(chat)
	if p == "" || place.Mode(x) != "SE" {
		return "", nil
	}
	if _, err := x.Files.Read(p); !errors.Is(err, sio.ErrNotFound) {
		return "", nil // a file SE cannot read stays: its reader says so
	}
	entries, err := x.Harness.Transcript(chat)
	if err != nil && !errors.Is(err, harness.ErrNoTranscript) { // none: nothing to rebuild
		return "", err
	}
	var tools *resolve.Registry
	var rs []*msg.Request
	var lines []string
	for _, e := range entries {
		if !strings.Contains(e, typedCfg) { // most entries: to parse them all takes longer than a hook waits
			continue
		}
		if tools == nil {
			if tools, err = resolve.Default(); err != nil {
				return "", err
			}
		}
		line := typedIn(e)
		request, args, ok := typedChange(tools, line)
		if !ok || args["scope"] != "session" { // the project's settings are in se.yaml
			continue
		}
		lines = append(lines, strings.TrimSpace(line))
		rs = append(rs, &msg.Request{Kind: request, Args: args, Actor: "person", Proof: "typed command", Session: chat})
	}
	if len(rs) == 0 {
		return "", nil
	}
	if x.Hub == nil {
		return "", errors.New("the hub does not answer")
	}
	port, err := x.Hub.Port(settingsfile.ModuleName)
	if err != nil {
		return "", err
	}
	b, refused, err := replay(port, x.Files, rs)
	if err != nil {
		return "", err
	}
	var gone []string
	for _, i := range slices.Sorted(maps.Keys(refused)) {
		var r *msg.Refusal
		why := refused[i].Error()
		if errors.As(refused[i], &r) {
			why = r.Cause
		}
		gone = append(gone, lines[i]+" ("+why+")")
	}
	if len(gone) > 0 {
		lost = "not all settings of this chat came back after the restart; type again: " + strings.Join(gone, "; ")
		if len(b) == 0 {
			b = []byte("# no setting of this chat came back after a restart\n")
		}
	}
	if len(b) == 0 {
		return "", nil
	}
	err = keep.Replace(x.Files, p, settingsfile.ModuleName, nil, b)
	if errors.Is(err, keep.ErrChanged) {
		return "", nil // another call made it meanwhile
	}
	return lost, err
}

// typedCfg is the typed command of the settings.
const typedCfg = "/se:cfg"

// typedChange reads a typed /se:cfg set or reset; false for any other line. It reads the words as the command itself does
// (agent/typed), with the inputs of its manifest, so no form of the line counts there and not here.
func typedChange(tools *resolve.Registry, line string) (request string, args map[string]any, ok bool) {
	words := cli.Fields(line)
	if tools == nil || len(words) < 2 || words[0] != typedCfg || slices.ContainsFunc(words, cli.HelpWord) {
		return "", nil, false
	}
	words[0] = strings.TrimPrefix(words[0], "/se:")
	name, _ := cli.Line{Tools: tools}.Find(words)
	t, _ := tools.Get(name)
	if t.Request != settingsfile.SetName && t.Request != settingsfile.ResetName {
		return "", nil, false
	}
	args, _, err := cli.ParseCorrected(t, words[len(strings.Fields(name)):])
	return t.Request, args, err == nil
}

// blockedLine is the head of the notice that Claude Code writes for a typed line that a hook answered, and lineAt stands before
// the line. The answer of the hook is between them.
var blockedLine = regexp.MustCompile(`^UserPrompt(?:Submit|Expansion) operation blocked by hook:\n`)

const lineAt = "\n\nOriginal prompt: "

// typedIn gives the command of SE that the person typed, from an entry of the transcript of Claude Code. The hook of SE answers
// such a line, so it is a notice of the system: with the answer, and the line after it. "" for any other entry, and for a command
// that SE refused. What the agent says, and what a tool gives, has another type.
func typedIn(entry string) string {
	var e struct {
		Type    string `json:"type"`
		Content string `json:"content"`
	}
	if json.Unmarshal([]byte(entry), &e) != nil || e.Type != "system" {
		return ""
	}
	head := blockedLine.FindString(e.Content)
	answer, line, _ := strings.Cut(strings.TrimPrefix(e.Content, head), lineAt)
	if head == "" || strings.HasPrefix(answer, "se: refused") || strings.Contains(line, lineAt) { // a second mark: one of the two is no word of the person
		return ""
	}
	return line
}
