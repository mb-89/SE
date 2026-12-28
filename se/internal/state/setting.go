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
	"sync"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/resolve"
	"se/internal/settings"
)

const (
	projectFile = settings.ProjectFile // se.yaml (DEC-U13)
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

// choices are the values of a string key: the levels of a guard, else by the last part of the key.
func choices(key string) []string {
	if settings.IsGuard(key) {
		return resolve.Levels()
	}
	switch key[strings.LastIndex(key, ".")+1:] {
	case "level":
		return settings.Levels()
	}
	return nil
}

// Layers are the settings layers in force in one chat, read once for a call (C04; the E2 budget of a hook).
type Layers struct {
	schema Schema
	agreed map[string]any // the walls with a value that the person agreed to (settings.Agreed)
	held   map[string]any // values that count in place of those of the layers (With)
	ls     []layer
	errs   []error // the layers that were skipped, one error each
}

// Read reads the layers in force in the chat: the chat layer beats the project layer (se.yaml) beats the default.
// A release passes no chat: it reads the project layer and the defaults only (Q9). It writes nothing.
func Read(x sio.IO, schema Schema, chat string) Layers {
	in := Layers{schema: schema, agreed: settings.Agreed(x.Files, chat)}
	if p := settings.ChatFile(chat); p != "" {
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

// Found gives the findings of the layers, to keep or to close: none since CR-11 K8 removed se-004 (a hand edit
// applies at the next read).
func (s Layers) Found() []api.Finding { return nil }

// Tell adds to the answer of a command the findings of the read.
func (s Layers) Tell(a cli.Answer) cli.Answer { return a.Report(s.Found()...) }

// Get is the value of key in force. The value is always one to use; an error names a layer that was skipped, or
// the unknown key.
func (s Layers) Get(key string) (Value, error) {
	def, ok := s.schema[key]
	if !ok {
		return Value{}, s.schema.unknown(key)
	}
	errs := slices.Clone(s.errs)
	if v, ok := s.held[key]; ok && v == def { // as if nobody had set it
		return Value{v, "default"}, errors.Join(errs...)
	} else if ok {
		return Value{v, "project"}, errors.Join(errs...)
	}
	for _, l := range s.ls {
		if text, ok := l.keys[key]; ok {
			v, err := s.schema.value(key, text, l.whys[key])
			if yes, ok := s.agreed[key]; ok && err == nil && settings.Opens(yes, settings.Entry{Value: v, By: l.entries[key].By, At: l.entries[key].At, Why: l.entries[key].Why}, true) {
				v = settings.AgreedValue(yes)
			}
			if err == nil {
				return Value{v, l.scope}, errors.Join(errs...)
			}
			errs = append(errs, fmt.Errorf("%s: %w", l.path, err))
		}
	}
	if yes, ok := s.agreed[key]; ok && settings.Opens(yes, settings.Entry{Value: def}, false) { // its entry is gone
		return Value{settings.AgreedValue(yes), "project"}, errors.Join(errs...)
	}
	return Value{def, "default"}, errors.Join(errs...)
}

// BeforeAgents gives the settings of the checks that are weaker in these layers than what the person set or what held before
// (settings.BeforeAgents). base is se.yaml of the branch that the work goes to; nil: none.
func (s Layers) BeforeAgents(x sio.IO, chat string, base []byte) (map[string]settings.Lowered, error) {
	var es []map[string]settings.Entry
	for _, l := range s.ls {
		es = append(es, l.entries)
	}
	out, err := settings.BeforeAgents(x.Files, chat, es, base, func(key string) any { return s.schema[key] })
	for k, l := range out {
		if l.Was == nil {
			l.Was = s.schema[k]
			out[k] = l
		}
		if k == settings.TestCommand { // no command is stricter than another one
			if now, err := s.Get(k); err != nil || l.Was == nil || fmt.Sprint(now.Value) == fmt.Sprint(l.Was) {
				delete(out, k)
			}
			continue
		}
		if now, err := s.Get(k); s.schema[k] == nil || err == nil && !settings.Stricter(l.Was, now.Value) {
			delete(out, k) // no rule of now, or it is as strict
		}
	}
	return out, err
}

// With gives the layers with the values that stood before the changes in held.
func (s Layers) With(held map[string]settings.Lowered) Layers {
	s.held = map[string]any{}
	for k, l := range held {
		s.held[k] = l.Was
	}
	return s
}

// SettingCall is the call E2.setting: {"key", "release"}; the chat is the caller's. It gives the findings of the
// read for the caller to report.
func SettingCall(x sio.IO, schema Schema, args json.RawMessage) (any, []api.Finding, error) {
	var a struct {
		Key     string `json:"key"`
		Release bool   `json:"release"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, nil, err
	}
	chat := x.Harness.Caller(x.Env).Chat
	if a.Release {
		chat = ""
	}
	in := Read(x, schema, chat)
	v, err := in.Get(a.Key)
	return v, in.Found(), err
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

// value is parse for a value of a layer with its reason why: a guard away from its default needs one, as the owner of
// settings/effective says.
func (s Schema) value(key, text, why string) (any, error) {
	v, err := s.parse(key, text)
	if err == nil && settings.NeedsReason(key, v, s[key], why) {
		return nil, fmt.Errorf("the guard %s is %s with no reason, so the layer below applies", key, text)
	}
	return v, err
}

func (s Schema) unknown(key string) error {
	if r := settings.NoLevel(errid.Entries(), key, "se.yaml"); r != nil {
		return errors.New(r.Cause + "; " + r.Remedy)
	}
	return fmt.Errorf("no setting %s; closest: %s", key, strings.Join(s.closest(key), " or "))
}

// nearest is the remedy of an unknown key with the value text (C43, F33): the whole command when one reading is
// certain (one closest key, which takes the value), else the closest keys.
func (s Schema) nearest(command, key, text string) string {
	near := s.closest(key)
	if len(near) == 1 {
		if _, err := s.parse(near[0], text); err == nil {
			return command + " set " + near[0] + " " + text
		}
	}
	return "use " + strings.Join(near, " or ")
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
	for _, start := range cli.Closest(name, slices.Sorted(maps.Keys(of))) {
		near = append(near, of[start]...)
	}
	slices.Sort(near)
	return slices.Compact(near)
}

// layer is one settings file: the value text of each key it holds, the reasons of the long forms, and its bytes.
type layer struct {
	scope, path string
	keys, whys  map[string]string
	entries     map[string]settings.Entry
	data        []byte
}

// read reads one layer as it is on disk (C04: a hand edit applies at the next read, with no finding: CR-11 K8). A
// layer that is no settings YAML has no keys, and the error says why.
func read(x sio.IO, scope, p string) (layer, error) {
	l := layer{scope: scope, path: p, keys: map[string]string{}, whys: map[string]string{}}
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
	entries, _ := settings.ParseProject(b)
	mods := map[string]string{}
	if scope == "project" { // a module's key at the top of se.yaml does not apply (MOD1.13, settings.key.moved)
		mods = keyModules()
	}
	for k, e := range entries {
		l.whys[k] = e.Why
		if e.Module == "" && mods[k] != "" {
			delete(keys, k)
		}
	}
	l.entries = entries
	l.keys = keys
	return l, nil
}

// restore writes a chat file that is gone (a restart of the machine) from the commands that the person typed in the chat, as its
// transcript has them (C04 error 4, A14): /se:cfg set, and set and reset of /se-config, in order; a command that was refused then
// changes nothing now. A transcript is long, so a resumed session and se config restore; each other read takes the file alone.
func restore(x sio.IO, schema Schema, chat string) error {
	p := settings.ChatFile(chat)
	if p == "" || Mode(x) != "SE" {
		return nil
	}
	l, err := read(x, "chat", p)
	if l.data != nil || err != nil {
		return nil // a file SE cannot read stays: its reader says so
	}
	tools := sync.OnceValue(func() *resolve.Registry {
		r, _ := resolve.Default() // the built-in manifests load: their tests say so
		return r
	})
	entries, _ := x.Harness.Transcript(chat) // no transcript: nothing to rebuild
	for _, e := range entries {
		if !strings.Contains(e, "/se-config") && !strings.Contains(e, typedCfg) { // most entries: to parse them all takes longer than a hook waits
			continue
		}
		line, ok := typedIn(e)
		if !ok {
			continue
		}
		if args, ok := TypedLine(line); ok {
			words := cli.Fields(args)
			if len(words) == 2 && words[0] == "reset" {
				delete(l.keys, words[1])
			} else if len(words) > 0 && words[0] == "set" {
				if words, project, why := setArgs(words[1:]); len(words) == 2 && !project {
					l.take(schema, words[0], words[1], why)
				}
			}
		} else if key, value, why, ok := typedSet(tools(), line); ok {
			for _, k := range settings.Keys(slices.Sorted(maps.Keys(schema)), key) {
				l.take(schema, k, value, why)
			}
		}
	}
	for _, k := range slices.Sorted(maps.Keys(l.keys)) { // the file the keys make: one dotted key per line
		if l.data, err = schema.set(l.data, k, schema.node(k, l.keys[k], l.whys[k])); err != nil {
			return err
		}
	}
	if l.data == nil {
		return nil
	}
	err = keep.Replace(x.Files, p, settings.ModuleName, nil, l.data)
	if errors.Is(err, keep.ErrChanged) {
		return nil // another call made it meanwhile
	}
	return err
}

// take gives the layer the value of a key, where the schema takes it.
func (l layer) take(schema Schema, key, text, why string) {
	if v, err := schema.value(key, text, why); err == nil {
		l.keys[key], l.whys[key] = fmt.Sprint(v), why
	}
}

// typedCfg is the typed command of the settings (cfg set).
const typedCfg = "/se:cfg"

// typedSet reads a typed /se:cfg set of a chat setting; false for any other line. It reads the words as the command itself does
// (agent/typed), with the inputs of its manifest, so no form of the line counts there and not here. The project's settings are
// in se.yaml.
func typedSet(tools *resolve.Registry, line string) (key, value, why string, ok bool) {
	words := cli.Fields(line)
	if tools == nil || len(words) < 2 || words[0] != typedCfg || slices.ContainsFunc(words, cli.HelpWord) {
		return "", "", "", false
	}
	words[0] = strings.TrimPrefix(words[0], "/se:")
	name, _ := cli.Line{Tools: tools}.Find(words)
	t, _ := tools.Get(name)
	if t.Request != settings.SetName {
		return "", "", "", false
	}
	args, _, err := cli.ParseCorrected(t, words[len(strings.Fields(name)):])
	if err != nil || args["scope"] != "session" {
		return "", "", "", false
	}
	why, _ = args["why"].(string)
	return fmt.Sprint(args["key"]), fmt.Sprint(args["value"]), why, true
}

// TypedLine gives the arguments of the /se-config command that text is.
func TypedLine(text string) (args string, ok bool) {
	name, args, _ := strings.Cut(text, " ")
	return args, name == "/se-config"
}

// blockedLine is the head of the notice that Claude Code writes for a typed line that a hook answered, and lineAt stands before
// the line. The answer of the hook is between them.
var blockedLine = regexp.MustCompile(`^UserPrompt(?:Submit|Expansion) operation blocked by hook:\n`)

const lineAt = "\n\nOriginal prompt: "

// typedIn gives the command of SE that the person typed, from an entry of the transcript of Claude Code. The hook of SE answers
// such a line, so it is a notice of the system: with the answer, and the line after it. A /se-config that
// no hook answered is an entry of the user, as the text or as the command's name and args tags. false: the entry is none of these, or SE refused the
// command. What the agent says, and what a tool gives, has another type.
func typedIn(entry string) (line string, ok bool) {
	var e struct {
		Type    string `json:"type"`
		Content string `json:"content"`
		Message struct {
			Content any `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal([]byte(entry), &e) != nil {
		return "", false
	}
	switch e.Type {
	case "system":
		head := blockedLine.FindString(e.Content)
		answer, line, ok := strings.Cut(strings.TrimPrefix(e.Content, head), lineAt)
		return line, ok && head != "" && !strings.HasPrefix(answer, "se: refused")
	case "user":
		text, _ := e.Message.Content.(string)
		if _, rest, ok := strings.Cut(text, "<command-name>/se-config</command-name>"); ok {
			if _, args, ok := strings.Cut(rest, "<command-args>"); ok {
				args, _, _ = strings.Cut(args, "</command-args>")
				return "/se-config " + args, true
			}
		}
		_, ok := TypedLine(text) // a /se:cfg that no hook answered set nothing
		return text, ok
	}
	return "", false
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
	entries, probs := settings.ParseProject(b)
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

// scalar gives the YAML node of the value text of key, typed as the schema types it.
func (s Schema) scalar(key, text string) *yaml.Node {
	n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: text}
	switch v, _ := s.parse(key, text); v.(type) {
	case bool:
		n.Tag = "!!bool"
	case int:
		n.Tag = "!!int"
	}
	return n
}

// node gives the YAML node of the value text of key: a guard's in its long form, with the reason why.
func (s Schema) node(key, text, why string) *yaml.Node {
	n := s.scalar(key, text)
	if settings.IsGuard(key) && why != "" {
		n = settings.Marked(n, why, "person", nil, "")
	}
	return n
}

// set gives the settings file b with key set to v, at the top of the file.
func (s Schema) set(b []byte, key string, v *yaml.Node) ([]byte, error) {
	return settings.SetKey(b, "", key, v)
}

// setProject is set for se.yaml (MOD1.13): a module's key goes under its module; a key of the core, or one no module
// declares, stays at the top.
func (s Schema) setProject(b []byte, key string, v *yaml.Node) ([]byte, error) {
	return settings.SetKey(b, keyModules()[key], key, v)
}

// keyModules gives the module of each key that a module of SE declares, from the manifests (MOD1.13): its
// parameters, without the keys of the core, and guard.<name> for each sentinel rule.
func keyModules() map[string]string {
	out := map[string]string{}
	ms, _ := resolve.Load(resolve.Builtin()) // the built-in manifests load: their tests say so
	for _, m := range ms {
		for _, p := range m.Parameters {
			if !p.Core {
				out[p.Key] = m.Element
			}
		}
		for _, r := range m.Sentinel {
			out["guard."+r.Name] = m.Element
		}
	}
	return out
}

// ChatSettings lists the chat settings in force that differ from their defaults, as `key=value`, by key. A push to dev
// names them in its merge commit (C18, F11). It gives the findings of the read for the push to report.
func ChatSettings(x sio.IO, schema Schema, chat string) ([]string, []api.Finding, error) {
	if settings.ChatFile(chat) == "" {
		return nil, nil, nil
	}
	l, err := read(x, "chat", settings.ChatFile(chat))
	if err != nil {
		return nil, nil, err
	}
	var out []string
	for _, e := range schema.entries([]layer{l}) {
		out = append(out, e.key+"="+e.text)
	}
	return out, nil, nil
}
