diff --git a/se/internal/state/setting.go b/se/internal/state/setting.go
index 0e9a49837..cdba49aec 100644
--- a/se/internal/state/setting.go
+++ b/se/internal/state/setting.go

 	"errors"
 	"fmt"
 	"maps"
-	"regexp"
 	"slices"
 	"strconv"
 	"strings"
 
-	"se/internal/cli"
-	"se/internal/errid"
 	"se/internal/errid/register"
 	sio "se/internal/io"
-	"se/internal/io/harness"
-	"se/internal/keep"
-	"se/internal/msg"
 	"se/internal/resolve"
 	"se/internal/resolve/spelling"
 	"se/internal/settings/settingsfile"
 )
 
-const (
-	projectFile = sio.ProjectFile // se.yaml (DEC-U13)
-	owner       = "work"
-)
-
 // Value is a setting in force and its scope, the layer it comes from: "chat", "project" or "default" (C04).
 type Value struct {
 	Value any    `json:"value"`

 	return s
 }
 
-// choices are the values of a string key: by the last part of the key.
-func choices(key string) []string {
-	switch key[strings.LastIndex(key, ".")+1:] {
-	case "level":
-		return settingsfile.Levels()
-	}
-	return nil
-}
-
 // Layers are the settings layers in force in one chat, read once for a call (C04; the E2 budget of a hook).
 type Layers struct {
 	schema Schema

 // A release passes no chat: it reads the project layer and the defaults only (Q9). It writes nothing.
 func Read(x sio.IO, schema Schema, chat string) Layers {
 	in := Layers{schema: schema}
-	if p := settingsfile.ChatFile(chat); p != "" {
-		in.add(read(x, "chat", p))
-	}
-	in.add(read(x, "project", projectFile))
-	return in
+	for _, at := range [][2]string{{"chat", settingsfile.ChatFile(chat)}, {"project", sio.ProjectFile}} {
+		if at[1] == "" { // a chat that names no file
+			continue
 		}
-
-func (s *Layers) add(l layer, err error) {
-	s.ls = append(s.ls, l)
+		l, err := read(x, at[0], at[1])
+		in.ls = append(in.ls, l)
 		if err != nil {
-		s.errs = append(s.errs, err)
+			in.errs = append(in.errs, err)
+		}
 	}
+	return in
 }
 
 // Unread says why a layer, or a value in it, was skipped: its file does not read, or is no settings file, or the value is none that

 func (s Layers) Unread() error {
 	errs := slices.Clone(s.errs)
 	for _, l := range s.ls {
-		for _, key := range slices.Sorted(maps.Keys(l.keys)) {
+		for _, key := range slices.Sorted(maps.Keys(l.sets)) {
 			if _, known := s.schema[key]; known {
-				if _, err := s.schema.value(key, l.keys[key], l.whys[key]); err != nil {
-					errs = append(errs, fmt.Errorf("%s: %w", l.path, err))
+				if _, err := s.schema.value(l, key); err != nil {
+					errs = append(errs, err)
 				}
 			}
 		}

 	return errors.Join(errs...)
 }
 
-// Get is the value of key in force. The value is always one to use; an error names a layer that was skipped, or
-// the unknown key.
-func (s Layers) Get(key string) (Value, error) {
-	def, ok := s.schema[key]
-	if !ok {
-		return Value{}, s.schema.unknown(key)
-	}
-	errs := slices.Clone(s.errs)
+// find gives the value of key in force and the layer that sets it, with an error for each value above it that does not count.
+func (s Layers) find(key string) (v any, from layer, err error) {
+	var errs []error
 	for _, l := range s.ls {
-		if text, ok := l.keys[key]; ok {
-			v, err := s.schema.value(key, text, l.whys[key])
+		if _, ok := l.sets[key]; ok {
+			v, err := s.schema.value(l, key)
 			if err == nil {
-				return Value{v, l.scope}, errors.Join(errs...)
+				return v, l, errors.Join(errs...)
 			}
-			errs = append(errs, fmt.Errorf("%s: %w", l.path, err))
+			errs = append(errs, err)
 		}
 	}
-	return Value{def, "default"}, errors.Join(errs...)
+	return s.schema[key], layer{scope: "default"}, errors.Join(errs...)
 }
 
-// Who gives the layer that sets key in force, who set it there and why; "default" for none.
-func (s Layers) Who(key string) (scope, by, why string) {
-	for _, l := range s.ls {
-		if text, ok := l.keys[key]; ok {
-			if _, err := s.schema.value(key, text, l.whys[key]); err == nil {
-				return l.scope, l.bys[key], l.whys[key]
+// Get is the value of key in force. The value is always one to use; an error names a layer that was skipped, or
+// the unknown key.
+func (s Layers) Get(key string) (Value, error) {
+	if _, ok := s.schema[key]; !ok {
+		return Value{}, s.schema.unknown(key)
 	}
+	v, l, err := s.find(key)
+	return Value{v, l.scope}, errors.Join(append(slices.Clone(s.errs), err)...)
 }
+
+// Who gives the layer that sets key in force, who set it there and why; "default" for none.
+func (s Layers) Who(key string) (scope, by, why string) {
+	_, l, _ := s.find(key)
+	return l.scope, l.sets[key].by, l.sets[key].why
 }
-	return "default", "", ""
+
+// Text is the text that key has in force in the chat, for a reader that needs no more: where a layer was skipped, that of the layer below.
+func Text(x sio.IO, schema Schema, chat, key string) string {
+	v, _ := Read(x, schema, chat).Get(key)
+	t, _ := v.Value.(string)
+	return t
 }
 
 // SettingCall is the call E2.setting: {"key", "release"}; the chat is the caller's.

 		}
 		return nil, fmt.Errorf("%s takes a whole number", key)
 	}
-	if c := choices(key); len(c) > 0 && !slices.Contains(c, text) {
-		return nil, fmt.Errorf("%s takes %s", key, strings.Join(c, ", "))
+	if ls := settingsfile.Levels(); key[strings.LastIndex(key, ".")+1:] == "level" && !slices.Contains(ls, text) {
+		return nil, fmt.Errorf("%s takes %s", key, strings.Join(ls, ", "))
 	}
 	return text, nil
 }
 
-// value is parse for a value of a layer with its reason why: a rule away from its default needs one, as the owner of
-// settings/effective says.
-func (s Schema) value(key, text, why string) (any, error) {
-	v, err := s.parse(key, text)
-	if err == nil && settingsfile.NeedsReason(v, s[key], why) {
-		return nil, fmt.Errorf("the sentinel %s is %s with no reason, so the layer below applies", key, text)
+// value is parse for the value of key in the layer l: a rule away from its default needs a reason, as the owner of settings/effective
+// says. The error names the file.
+func (s Schema) value(l layer, key string) (any, error) {
+	set := l.sets[key]
+	v, err := s.parse(key, set.text)
+	if err == nil && settingsfile.NeedsReason(v, s[key], set.why) {
+		err = fmt.Errorf("the sentinel %s is %s with no reason, so the layer below applies", key, set.text)
 	}
-	return v, err
+	if err != nil {
+		return nil, fmt.Errorf("%s: %w", l.path, err)
+	}
+	return v, nil
 }
 
 func (s Schema) unknown(key string) error {

 	}
 	of := map[string][]string{} // a dotted start -> the keys that start with it
 	for _, k := range keys {
-		parts := strings.Split(k, ".")
-		for i := range parts {
-			start := strings.Join(parts[:i+1], ".")
-			of[start] = append(of[start], k)
+		for i, c := range k + "." {
+			if c == '.' {
+				of[k[:i]] = append(of[k[:i]], k)
+			}
 		}
 	}
 	for _, start := range spelling.Closest(name, slices.Sorted(maps.Keys(of))) {

 	return slices.Compact(near)
 }
 
-// layer is one settings file: the value text of each key it holds, the reasons of the long forms, and its bytes.
+// layer is one settings file: what it sets, by key.
 type layer struct {
 	scope, path string
-	keys, whys  map[string]string
-	bys         map[string]string // who set it, where the file says it
-	data        []byte
+	sets        map[string]set
 }
 
+// set is one value of a layer as text, with who set it and why, where the file says it.
+type set struct{ text, by, why string }
+
 // read reads one layer as it is on disk (C04: a hand edit applies at the next read, with no finding: CR-11 K8). A
 // layer that is no settings YAML has no keys, and the error says why.
 func read(x sio.IO, scope, p string) (layer, error) {
-	l := layer{scope: scope, path: p, keys: map[string]string{}, whys: map[string]string{}, bys: map[string]string{}}
+	l := layer{scope, p, map[string]set{}}
 	b, err := x.Files.Read(p)
 	if errors.Is(err, sio.ErrNotFound) {
 		return l, nil
 	} else if err != nil {
 		return l, err
 	}
-	l.data = b
-	keys, err := settingKeys(b)
-	if err != nil {
-		return l, notYAML{p, err.Error()}
+	entries, probs := settingsfile.ParseProject(b)
+	if len(probs) > 0 {
+		return l, fmt.Errorf("%s is no settings YAML (%s)", p, probs[0].Cause)
 	}
-	entries, _ := settingsfile.ParseProject(b)
-	mods := map[string]string{}
+	mods := map[string]bool{}
 	if scope == "project" { // a module's key at the top of se.yaml does not apply (MOD1.13, settings.key.moved)
-		mods = keyModules()
+		ms, _ := resolve.Load(resolve.Builtin()) // the built-in manifests load: their tests say so
+		mods = moduleKeys(ms)
 	}
 	for k, e := range entries {
-		l.whys[k], l.bys[k] = e.Why, e.By
-		if e.Module == "" && mods[k] != "" {
-			delete(keys, k)
+		if e.Value != nil && (e.Module != "" || !mods[k]) { // a key with nothing behind it sets nothing: the layer below applies
+			l.sets[k] = set{text(e.Value), e.By, e.Why}
 		}
 	}
-	l.keys = keys
 	return l, nil
 }
 
-// Replay makes the changes rs of one chat anew, as the owner of the settings makes them (settings.Replay).
-type Replay func(p sio.HubPort, f sio.Files, rs []*msg.Request) (b []byte, refused map[int]error, err error)
-
-// Restored writes the settings file of the chat when it is gone (a restart of the machine), from the commands that the person typed in
-// the chat, as its transcript has them (F11.b): /se:cfg set and reset, in order, each made as the owner of the settings makes it; a
-// command that was refused then changes nothing now. lost says in one line which of them do not come back, once: the file then is there.
-// With an error nothing is written, and the next call tries again.
-func Restored(x sio.IO, chat string, replay Replay) (lost string, err error) {
-	p := settingsfile.ChatFile(chat)
-	if p == "" || Mode(x) != "SE" {
-		return "", nil
-	}
-	if _, err := x.Files.Read(p); !errors.Is(err, sio.ErrNotFound) {
-		return "", nil // a file SE cannot read stays: its reader says so
-	}
-	entries, err := x.Harness.Transcript(chat)
-	if err != nil && !errors.Is(err, harness.ErrNoTranscript) { // none: nothing to rebuild
-		return "", err
-	}
-	var tools *resolve.Registry
-	var rs []*msg.Request
-	var lines []string
-	for _, e := range entries {
-		if !strings.Contains(e, typedCfg) { // most entries: to parse them all takes longer than a hook waits
-			continue
-		}
-		if tools == nil {
-			if tools, err = resolve.Default(); err != nil {
-				return "", err
-			}
-		}
-		line := typedIn(e)
-		request, args, ok := typedChange(tools, line)
-		if !ok || args["scope"] != "session" { // the project's settings are in se.yaml
-			continue
-		}
-		lines = append(lines, strings.TrimSpace(line))
-		rs = append(rs, &msg.Request{Kind: request, Args: args, Actor: "person", Proof: "typed command", Session: chat})
-	}
-	if len(rs) == 0 {
-		return "", nil
-	}
-	if x.Hub == nil {
-		return "", errors.New("the hub does not answer")
-	}
-	port, err := x.Hub.Port(settingsfile.ModuleName)
-	if err != nil {
-		return "", err
-	}
-	b, refused, err := replay(port, x.Files, rs)
-	if err != nil {
-		return "", err
-	}
-	var gone []string
-	for _, i := range slices.Sorted(maps.Keys(refused)) {
-		var r *msg.Refusal
-		why := refused[i].Error()
-		if errors.As(refused[i], &r) {
-			why = r.Cause
-		}
-		gone = append(gone, lines[i]+" ("+why+")")
-	}
-	if len(gone) > 0 {
-		lost = "not all settings of this chat came back after the restart; type again: " + strings.Join(gone, "; ")
-		if len(b) == 0 {
-			b = []byte("# no setting of this chat came back after a restart\n")
-		}
-	}
-	if len(b) == 0 {
-		return "", nil
-	}
-	err = keep.Replace(x.Files, p, settingsfile.ModuleName, nil, b)
-	if errors.Is(err, keep.ErrChanged) {
-		return "", nil // another call made it meanwhile
-	}
-	return lost, err
-}
-
-// typedCfg is the typed command of the settings.
-const typedCfg = "/se:cfg"
-
-// typedChange reads a typed /se:cfg set or reset; false for any other line. It reads the words as the command itself does
-// (agent/typed), with the inputs of its manifest, so no form of the line counts there and not here.
-func typedChange(tools *resolve.Registry, line string) (request string, args map[string]any, ok bool) {
-	words := cli.Fields(line)
-	if tools == nil || len(words) < 2 || words[0] != typedCfg || slices.ContainsFunc(words, cli.HelpWord) {
-		return "", nil, false
-	}
-	words[0] = strings.TrimPrefix(words[0], "/se:")
-	name, _ := cli.Line{Tools: tools}.Find(words)
-	t, _ := tools.Get(name)
-	if t.Request != settingsfile.SetName && t.Request != settingsfile.ResetName {
-		return "", nil, false
-	}
-	args, _, err := cli.ParseCorrected(t, words[len(strings.Fields(name)):])
-	return t.Request, args, err == nil
-}
-
-// blockedLine is the head of the notice that Claude Code writes for a typed line that a hook answered, and lineAt stands before
-// the line. The answer of the hook is between them.
-var blockedLine = regexp.MustCompile(`^UserPrompt(?:Submit|Expansion) operation blocked by hook:\n`)
-
-const lineAt = "\n\nOriginal prompt: "
-
-// typedIn gives the command of SE that the person typed, from an entry of the transcript of Claude Code. The hook of SE answers
-// such a line, so it is a notice of the system: with the answer, and the line after it. "" for any other entry, and for a command
-// that SE refused. What the agent says, and what a tool gives, has another type.
-func typedIn(entry string) string {
-	var e struct {
-		Type    string `json:"type"`
-		Content string `json:"content"`
-	}
-	if json.Unmarshal([]byte(entry), &e) != nil || e.Type != "system" {
-		return ""
-	}
-	head := blockedLine.FindString(e.Content)
-	answer, line, _ := strings.Cut(strings.TrimPrefix(e.Content, head), lineAt)
-	if head == "" || strings.HasPrefix(answer, "se: refused") || strings.Contains(line, lineAt) { // a second mark: one of the two is no word of the person
-		return ""
-	}
-	return line
-}
-
-// notYAML is a layer that is no settings YAML: it has no keys.
-type notYAML struct {
-	path  string
-	cause string
-}
-
-func (e notYAML) Error() string { return e.path + " is no settings YAML (" + e.cause + ")" }
-
-// Refusal is the refusal of a change of the layer (C43).
-func (e notYAML) Refusal() (id errid.ID, cause, remedy string) {
-	return errid.SettingsFileForm, e.Error(), "fix " + e.path + ", or undo the change"
-}
-
-// settingKeys reads a settings file (DEC-U13: se.yaml, read by ST1.1's reader): each key, dotted with its maps, and
-// its value as text (text). What cannot be read is the error; what can is kept.
-func settingKeys(b []byte) (map[string]string, error) {
-	entries, probs := settingsfile.ParseProject(b)
-	out := map[string]string{}
-	for k, e := range entries {
-		if e.Value != nil { // a key with nothing behind it sets nothing: the layer below applies
-			out[k] = text(e.Value)
-		}
-	}
-	if len(probs) > 0 {
-		return out, errors.New(probs[0].Cause)
-	}
-	return out, nil
-}
-
 // text gives a YAML value as a settings layer keeps it: a string as it is, a list as ["a", "b"], any other value
 // in Go's form.
 func text(v any) string {
-	switch v := v.(type) {
-	case string:
-		return v
-	case []any:
-		items := make([]string, len(v))
-		for i, e := range v {
+	list, ok := v.([]any)
+	if !ok {
+		return fmt.Sprint(v)
+	}
+	items := make([]string, len(list))
+	for i, e := range list {
 		items[i] = text(e)
 		if s, ok := e.(string); ok {
 			items[i] = strconv.Quote(s)

 	}
 	return "[" + strings.Join(items, ", ") + "]"
 }
-	return fmt.Sprint(v)
-}
 
-// keyModules gives the module of each key that a module of SE declares, from the manifests (MOD1.13): its
-// parameters, without the keys of the core.
-func keyModules() map[string]string {
-	out := map[string]string{}
-	ms, _ := resolve.Load(resolve.Builtin()) // the built-in manifests load: their tests say so
+// moduleKeys are the keys that a module of SE declares, from the manifests ms (MOD1.13): its parameters, without those that each
+// manifest says are of the core.
+func moduleKeys(ms []*resolve.Manifest) map[string]bool {
+	out := map[string]bool{}
 	for _, m := range ms {
 		for _, p := range m.Parameters {
-			if !p.Core {
-				out[p.Key] = m.Element
+			out[p.Key] = out[p.Key] || !p.Core // each manifest counts, and not the last one
+		}
 	}
+	return out
+}
+
+// changed gives what the layer sets otherwise than the default, by key: the key, its value and a note; and each key that the schema
+// does not know, or whose value it does not take, with why.
+func (s Schema) changed(l layer) (out [][3]string) {
+	for _, k := range slices.Sorted(maps.Keys(l.sets)) {
+		switch v, err := s.value(l, k); {
+		case err != nil:
+			out = append(out, [3]string{k, l.sets[k].text, errors.Unwrap(err).Error()})
+		case v != s[k] && l.sets[k].why != "":
+			out = append(out, [3]string{k, fmt.Sprint(v), "by the person: " + l.sets[k].why})
+		case v != s[k]:
+			out = append(out, [3]string{k, fmt.Sprint(v), fmt.Sprintf("default %v", s[k])})
 		}
 	}
 	return out
 }
 
+// OffDefault lists the project settings that differ from their defaults, each with who set it and why (C32, Q9: a release reads the
+// project layer and the defaults only).
+func OffDefault(x sio.IO, schema Schema) (out []string) {
+	l, _ := read(x, "project", sio.ProjectFile)
+	for _, e := range schema.changed(l) {
+		out = append(out, fmt.Sprintf("%s = %s (%s)", e[0], e[1], e[2]))
+	}
+	return out
+}
+
 // ChatSettings lists the chat settings in force that differ from their defaults, as `key=value`, by key. A push to dev
 // names them in its merge commit (C18, F11).
-func ChatSettings(x sio.IO, schema Schema, chat string) ([]string, error) {
-	if settingsfile.ChatFile(chat) == "" {
+func ChatSettings(x sio.IO, schema Schema, chat string) (out []string, err error) {
+	p := settingsfile.ChatFile(chat)
+	if p == "" {
 		return nil, nil
 	}
-	l, err := read(x, "chat", settingsfile.ChatFile(chat))
-	if err != nil {
-		return nil, err
-	}
-	var out []string
-	for _, e := range schema.entries([]layer{l}) {
-		out = append(out, e.key+"="+e.text)
+	l, err := read(x, "chat", p)
+	for _, e := range schema.changed(l) {
+		out = append(out, e[0]+"="+e[1])
 	}
-	return out, nil
+	return out, err
 }
