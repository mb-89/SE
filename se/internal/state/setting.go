package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/keep"
	"se/internal/keep/confirmed"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/resolve/spelling"
	"se/internal/settings/settingsfile"
)

const (
	projectFile = sio.ProjectFile // se.yaml (DEC-U13)
	owner       = "work"
)

// Value is a setting in force and its scope, the layer it comes from: "chat", "project" or "default" (C04).
type Value struct {
	Value any    `json:"value"`
	Scope string `json:"scope"`
}

// Schema is the key schema (C04): each key with its default (a bool, an int or a string), as the element that
// reads it declares it. The caller passes it: SE keeps no schema of its own.
type Schema map[string]any

// NewSchema joins the settings the elements declare.
func NewSchema(parts ...map[string]any) Schema {
	s := Schema{}
	for _, p := range parts {
		maps.Copy(s, p)
	}
	return s
}

// choices are the values of a string key: by the last part of the key.
func choices(key string) []string {
	switch key[strings.LastIndex(key, ".")+1:] {
	case "level":
		return settingsfile.Levels()
	}
	return nil
}

// Layers are the settings layers in force in one chat, read once for a call (C04; the E2 budget of a hook).
type Layers struct {
	schema Schema
	ls     []layer
	errs   []error // the layers that were skipped, one error each
}

// Read reads the layers in force in the chat: the chat layer beats the project layer (se.yaml) beats the default.
// A release passes no chat: it reads the project layer and the defaults only (Q9). It writes nothing.
func Read(x sio.IO, schema Schema, chat string) Layers {
	in := Layers{schema: schema}
	if p := settingsfile.ChatFile(chat); p != "" {
		in.add(read(x, "chat", p))
	}
	in.add(read(x, "project", projectFile))
	return in
}

func (s *Layers) add(l layer, err error) {
	s.ls = append(s.ls, l)
	if err != nil {
		s.errs = append(s.errs, err)
	}
}

// Unread says why a layer, or a value in it, was skipped: its file does not read, or is no settings file, or the value is none that
// the key takes. nil: all of it counts.
func (s Layers) Unread() error {
	errs := slices.Clone(s.errs)
	for _, l := range s.ls {
		for _, key := range slices.Sorted(maps.Keys(l.keys)) {
			if _, known := s.schema[key]; known {
				if _, err := s.schema.value(key, l.keys[key], l.whys[key]); err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", l.path, err))
				}
			}
		}
	}
	return errors.Join(errs...)
}

// Get is the value of key in force. The value is always one to use; an error names a layer that was skipped, or
// the unknown key.
func (s Layers) Get(key string) (Value, error) {
	def, ok := s.schema[key]
	if !ok {
		return Value{}, s.schema.unknown(key)
	}
	errs := slices.Clone(s.errs)
	for _, l := range s.ls {
		if text, ok := l.keys[key]; ok {
			v, err := s.schema.value(key, text, l.whys[key])
			if err == nil {
				return Value{v, l.scope}, errors.Join(errs...)
			}
			errs = append(errs, fmt.Errorf("%s: %w", l.path, err))
		}
	}
	return Value{def, "default"}, errors.Join(errs...)
}

// Who gives the layer that sets key in force, who set it there and why; "default" for none.
func (s Layers) Who(key string) (scope, by, why string) {
	for _, l := range s.ls {
		if text, ok := l.keys[key]; ok {
			if _, err := s.schema.value(key, text, l.whys[key]); err == nil {
				return l.scope, l.bys[key], l.whys[key]
			}
		}
	}
	return "default", "", ""
}

// SettingCall is the call E2.setting: {"key", "release"}; the chat is the caller's.
func SettingCall(x sio.IO, schema Schema, args json.RawMessage) (any, error) {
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
	return Read(x, schema, chat).Get(a.Key)
}

// parse reads the text of a value of key as the schema types it.
func (s Schema) parse(key, text string) (any, error) {
	switch def, ok := s[key]; def.(type) {
	case nil:
		if !ok {
			return nil, s.unknown(key)
		}
	case bool:
		if text == "true" || text == "false" {
			return text == "true", nil
		}
		return nil, fmt.Errorf("%s takes true or false", key)
	case int:
		if n, err := strconv.Atoi(text); err == nil && n >= 0 {
			return n, nil
		}
		return nil, fmt.Errorf("%s takes a whole number", key)
	}
	if c := choices(key); len(c) > 0 && !slices.Contains(c, text) {
		return nil, fmt.Errorf("%s takes %s", key, strings.Join(c, ", "))
	}
	return text, nil
}

// value is parse for a value of a layer with its reason why: a rule away from its default needs one, as the owner of
// settings/effective says.
func (s Schema) value(key, text, why string) (any, error) {
	v, err := s.parse(key, text)
	if err == nil && settingsfile.NeedsReason(v, s[key], why) {
		return nil, fmt.Errorf("the sentinel %s is %s with no reason, so the layer below applies", key, text)
	}
	return v, err
}

func (s Schema) unknown(key string) error {
	if r := settingsfile.NoLevel(register.Entries(), key, "se.yaml"); r != nil {
		return errors.New(r.Cause + "; " + r.Remedy)
	}
	return fmt.Errorf("no setting %s; closest: %s", key, strings.Join(s.closest(key), " or "))
}

// closest gives the keys nearest to name: the keys that start or end with name as dotted parts, else the keys
// with a dotted start (the whole key included) at the smallest edit distance.
func (s Schema) closest(name string) []string {
	keys := slices.Sorted(maps.Keys(s))
	near := slices.DeleteFunc(slices.Clone(keys), func(k string) bool {
		return !strings.HasPrefix(k, name+".") && !strings.HasSuffix(k, "."+name)
	})
	if len(near) > 0 {
		return near
	}
	of := map[string][]string{} // a dotted start -> the keys that start with it
	for _, k := range keys {
		parts := strings.Split(k, ".")
		for i := range parts {
			start := strings.Join(parts[:i+1], ".")
			of[start] = append(of[start], k)
		}
	}
	for _, start := range spelling.Closest(name, slices.Sorted(maps.Keys(of))) {
		near = append(near, of[start]...)
	}
	slices.Sort(near)
	return slices.Compact(near)
}

// layer is one settings file: the value text of each key it holds, the reasons of the long forms, and its bytes.
type layer struct {
	scope, path string
	keys, whys  map[string]string
	bys         map[string]string // who set it, where the file says it
	data        []byte
}

// read reads one layer as it is on disk (C04: a hand edit applies at the next read, with no finding: CR-11 K8). A
// layer that is no settings YAML has no keys, and the error says why.
func read(x sio.IO, scope, p string) (layer, error) {
	l := layer{scope: scope, path: p, keys: map[string]string{}, whys: map[string]string{}, bys: map[string]string{}}
	b, err := x.Files.Read(p)
	if errors.Is(err, sio.ErrNotFound) {
		return l, nil
	} else if err != nil {
		return l, err
	}
	l.data = b
	keys, err := settingKeys(b)
	if err != nil {
		return l, notYAML{p, err.Error()}
	}
	entries, _ := settingsfile.ParseProject(b)
	mods := map[string]string{}
	if scope == "project" { // a module's key at the top of se.yaml does not apply (MOD1.13, settings.key.moved)
		mods = keyModules()
	}
	for k, e := range entries {
		l.whys[k], l.bys[k] = e.Why, e.By
		if e.Module == "" && mods[k] != "" {
			delete(keys, k)
		}
	}
	l.keys = keys
	return l, nil
}

// Replay makes the changes rs of one chat anew, as the owner of the settings makes them (settings.Replay).
type Replay func(p sio.HubPort, f sio.Files, rs []*msg.Request) (b []byte, refused map[int]error, err error)

// Restored writes the settings file of the chat when it is gone (a restart of the machine), from the commands that the person typed in
// the chat, as its transcript has them (F11.b): /se:cfg set and reset, in order, each made as the owner of the settings makes it; a
// command that was refused then changes nothing now. lost says in one line which of them do not come back, once: the file then is there.
// With an error nothing is written, and the next call tries again.
func Restored(x sio.IO, chat string, replay Replay) (lost string, err error) {
	p := settingsfile.ChatFile(chat)
	if p == "" || Mode(x) != "SE" {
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
	err = confirmed.Change(x.Files, p, settingsfile.ModuleName, nil, confirmed.Step{Do: confirmed.DoNew, Text: b})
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

// notYAML is a layer that is no settings YAML: it has no keys.
type notYAML struct {
	path  string
	cause string
}

func (e notYAML) Error() string { return e.path + " is no settings YAML (" + e.cause + ")" }

// Refusal is the refusal of a change of the layer (C43).
func (e notYAML) Refusal() (id errid.ID, cause, remedy string) {
	return errid.SettingsFileForm, e.Error(), "fix " + e.path + ", or undo the change"
}

// settingKeys reads a settings file (DEC-U13: se.yaml, read by ST1.1's reader): each key, dotted with its maps, and
// its value as text (text). What cannot be read is the error; what can is kept.
func settingKeys(b []byte) (map[string]string, error) {
	entries, probs := settingsfile.ParseProject(b)
	out := map[string]string{}
	for k, e := range entries {
		if e.Value != nil { // a key with nothing behind it sets nothing: the layer below applies
			out[k] = text(e.Value)
		}
	}
	if len(probs) > 0 {
		return out, errors.New(probs[0].Cause)
	}
	return out, nil
}

// text gives a YAML value as a settings layer keeps it: a string as it is, a list as ["a", "b"], any other value
// in Go's form.
func text(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case []any:
		items := make([]string, len(v))
		for i, e := range v {
			items[i] = text(e)
			if s, ok := e.(string); ok {
				items[i] = strconv.Quote(s)
			}
		}
		return "[" + strings.Join(items, ", ") + "]"
	}
	return fmt.Sprint(v)
}

// keyModules gives the module of each key that a module of SE declares, from the manifests (MOD1.13): its
// parameters, without the keys of the core.
func keyModules() map[string]string {
	out := map[string]string{}
	ms, _ := resolve.Load(resolve.Builtin()) // the built-in manifests load: their tests say so
	for _, m := range ms {
		for _, p := range m.Parameters {
			if !p.Core {
				out[p.Key] = m.Element
			}
		}
	}
	return out
}

// ChatSettings lists the chat settings in force that differ from their defaults, as `key=value`, by key. A push to dev
// names them in its merge commit (C18, F11).
func ChatSettings(x sio.IO, schema Schema, chat string) ([]string, error) {
	if settingsfile.ChatFile(chat) == "" {
		return nil, nil
	}
	l, err := read(x, "chat", settingsfile.ChatFile(chat))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range schema.entries([]layer{l}) {
		out = append(out, e.key+"="+e.text)
	}
	return out, nil
}
