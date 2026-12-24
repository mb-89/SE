package settings

// This file is the card ST1.2: cfg get and cfg set, by key, key pattern or filter.

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/errid/register"
	"se/internal/items/filter"
	"se/internal/msg"
)

// The requests the owner answers.
const (
	GetName   = "cfg/get"
	SetName   = "cfg/set"
	ResetName = "cfg/reset"
)

func sorted[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }

// row is one setting as a record of the filter.
type row struct{ s *msg.Settings }

func (r row) Property(name string) (any, bool) {
	v, ok := map[string]any{"key": r.s.Key, "value": r.s.Value, "source": r.s.Source, "by": r.s.By, "why": r.s.Why}[name]
	return v, ok
}
func (r row) File(string) (any, bool) { return nil, false }
func (r row) Resolve(string) string   { return "" }
func (r row) LinksOf(string) []string { return nil }
func (r row) SE(name string) (any, bool) {
	if name == "text" {
		return strings.ToLower(fmt.Sprint(r.s.Key, " ", r.s.Value)), true
	}
	return nil, false
}

// keyChars says whether q holds only the characters of a key and *.
func keyChars(q string) bool {
	return !strings.ContainsFunc(q, func(c rune) bool {
		return !strings.ContainsRune("*.-_", c) && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9')
	})
}

// like says whether the key matches the pattern, where * stands for any run of characters, dots included.
func like(pattern, key string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == key
	}
	key, ok := strings.CutPrefix(key, parts[0])
	for _, p := range parts[1 : len(parts)-1] {
		i := strings.Index(key, p)
		if i < 0 {
			return false
		}
		key = key[i+len(p):]
	}
	return ok && strings.HasSuffix(key, parts[len(parts)-1])
}

// helpSource finds a source by the name that the help gives it, where the value has another word.
var helpSource = regexp.MustCompile(`(?i)\bsource:\s*(?:chat|se)\b`)

// Match gives the settings of ss that the query matches: a registered key, a key pattern with *, else a filter (IF4.e).
//
// sentinel.<name> is the level of a rule that looks at a command, by its name, with or without its first part: a person can type it, also with *.
func Match(es []register.Entry, ss []*msg.Settings, query string) ([]*msg.Settings, error) {
	pick := func(ok func(*msg.Settings) bool) []*msg.Settings {
		return slices.DeleteFunc(slices.Clone(ss), func(s *msg.Settings) bool { return !ok(s) })
	}
	if out := pick(func(s *msg.Settings) bool { return s.Key == query }); len(out) > 0 {
		return out, nil
	}
	if name, ok := strings.CutPrefix(query, "sentinel."); ok && keyChars(query) {
		keys := map[string]bool{}
		for _, e := range es {
			keys[api.LevelKey(e.ID.String())] = slices.Contains(e.Doors, "command") && (like(name, e.Name) || like(name, e.Name[strings.Index(e.Name, ".")+1:]))
		}
		return pick(func(s *msg.Settings) bool { return keys[s.Key] }), nil
	}
	if keyChars(query) && strings.Contains(query, "*") {
		return pick(func(s *msg.Settings) bool { return like(query, s.Key) }), nil
	}
	n, err := filter.Box(helpSource.ReplaceAllStringFunc(query, func(s string) string {
		if strings.HasSuffix(strings.ToLower(s), "chat") {
			return "source: " + FromSession
		}
		return "source: " + FromDefault
	}))
	if err == nil {
		err = filter.Check(n)
	}
	if err != nil {
		return nil, msg.Refuse(errid.SettingsQuery, "the query "+query+" cannot be read: "+err.Error(),
			"a key, a key pattern with *, or a filter", "give a key; se cfg get '*' lists them")
	}
	run := filter.NewRunner(n)
	return pick(func(s *msg.Settings) bool { ok, err := run.Match(row{s}); return ok && err == nil }), nil
}

// notFound is the refusal of a query that names no one setting: it gives the keys it can mean (F11.g).
func notFound(es []register.Entry, ss []*msg.Settings, query string, near []*msg.Settings) error {
	const want = "a key that a manifest declares"
	if name, ok := strings.CutPrefix(query, "component."); ok && keyChars(query) {
		return msg.Refuse(errid.SettingsKeyUnknown, "no setting has the key "+query+": the project uses no component "+name+" that has a switch", want,
			"se/RUNME.cmd setup list names what the project uses; a tool file goes off when its entry leaves "+ProjectFile)
	}
	if r := NoLevel(es, query, "se cfg"); r != nil {
		return r
	}
	var keys, names []string
	for _, s := range ss {
		keys = append(keys, s.Key)
	}
	for _, s := range near {
		names = append(names, s.Key)
	}
	if len(names) == 0 {
		names = Closest(keys, query)
	}
	if len(names) > 6 {
		names = append(names[:6], "others")
	}
	remedy := "se cfg get '*' lists the keys"
	if len(names) > 0 {
		remedy = "give one of these keys: " + strings.Join(names, ", ")
	}
	return msg.Refuse(errid.SettingsKeyUnknown, "no setting has the key "+query, want, remedy)
}

// messages gives ss as messages.
func messages(ss []*msg.Settings) []msg.Message {
	out := make([]msg.Message, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// get answers cfg/get: each setting the query matches, with its value, its source and who set it (F11.f). It looks at
// the files first: from its answer on, settings/effective holds what it gives.
func (o *Service) get(r *msg.Request) ([]msg.Message, error) {
	if err := o.Follow(); err != nil {
		return nil, err
	}
	l, err := o.layers(o.files())
	if err != nil {
		return nil, err
	}
	ss, _ := l.in(r.Session)
	query := strings.TrimSpace(fmt.Sprint(r.Args["query"]))
	out, err := Match(l.es, ss, query)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 && keyChars(query) {
		return nil, notFound(l.es, ss, query, nil)
	}
	return messages(out), nil // a filter can find nothing
}

// set answers cfg/set, and cfg/reset, which takes the value out of the layer, so that the one below it holds again. Every
// refusal comes before the one write, so a refused set changes nothing. Only the person changes settings (C39), and a project
// setting carries the proof that a person asked for it.
func (o *Service) set(r *msg.Request) ([]msg.Message, error) {
	verb := strings.TrimPrefix(r.Kind, "cfg/")
	typedAs := strings.TrimSpace("cfg " + verb + " " + fmt.Sprint(cmp.Or(r.Args["key"], any(""))) + " " + fmt.Sprint(cmp.Or(r.Args["value"], any(""))))
	key, why := strings.TrimSpace(fmt.Sprint(r.Args["key"])), ""
	if w, ok := r.Args["why"].(string); ok {
		why = strings.TrimSpace(w)
	}
	batch, _ := r.Args["batch"].(bool)
	project, file := r.Args["scope"] == FromProject, ChatFile(r.Session)
	switch {
	case project && (r.Actor != "person" || r.Proof == ""):
		return nil, msg.Refuse(errid.SettingsPersonOnly, "only the person sets a project setting",
			"the person sets a project setting",
			"the person sends /se:"+typedAs+` --project --why "<why>" in the chat`)
	case r.Actor != "person":
		way := `/se:` + typedAs + ` --why "<why>" in this chat, with --project for the whole project`
		if o.projectOnly(key) {
			way = `/se:` + typedAs + ` --project --why "<why>" in this chat`
		}
		return nil, msg.Refuse(errid.SettingsPersonOnly, "only the person changes settings (C39)", "a set that the person typed", "ask the person to type "+way)
	case !project && file == "":
		return nil, msg.Refuse(errid.SettingsNoChat, "the shell has no chat; give --project", "a chat setting comes from a chat",
			"give --project, or type the command in the chat")
	case project && why == "":
		return nil, msg.Refuse(errid.SettingsNoReason, "a project setting needs its reason", "a set with --why",
			`type it again with --why "<why>"`)
	}
	now := o.files()
	if len(now) == 0 {
		return nil, msg.Refuse(errid.SettingsNoProject, "this folder is no SE project: SE keeps no settings here",
			ProjectFile+" at the top of the project, with the key project:", "se new makes it an SE project")
	}
	for _, f := range now { // an edit of a file that does not read would drop what the person wrote
		if _, probs := parse(f.path, f.data); f.err != nil || len(probs) > 0 && (f.path == file || project && f.chat == "") {
			return nil, msg.Refuse(errid.SettingsFileForm, f.path+" does not read as settings", "a settings file in YAML",
				"fix "+f.path+" first; se status W names the line")
		}
	}
	l, err := o.layers(now)
	if err != nil {
		return nil, err
	}
	ss, _ := l.in(r.Session)
	matched, err := Match(l.es, ss, key)
	switch {
	case err != nil:
		return nil, err
	case len(matched) == 0, matched[0].Key != key && keyChars(key) && !strings.Contains(key, "*") && !strings.HasPrefix(key, "sentinel."):
		return nil, notFound(l.es, ss, key, matched) // a bare word is a filter too, and it names no setting the person means
	case len(matched) > 1 && !batch:
		return nil, msg.Refuse(errid.SettingsKeyMany, fmt.Sprintf("the key matches %d settings and a batch write needs --batch", len(matched)),
			"a key that matches more than one setting comes with --batch",
			"give --batch, or a key that matches one setting")
	}
	layer := r.Session // the answer shows the layer that was set
	if project {
		layer = ""
	}
	old := byKey(l, layer)
	values := make([]*yaml.Node, len(matched))
	params := map[string]Param{}
	for _, p := range l.params {
		params[p.Key] = p
	}
	rule := false
	for i, s := range matched {
		p := params[s.Key]
		if p.Project && !project && verb == "set" {
			return nil, projectOnly(s.Key, "a chat")
		}
		rule = rule || p.Rule
		if p.Rule && why == "" { // also for the default: the contract gives every rule set its reason
			return nil, msg.Refuse(errid.SettingsNoReason, "the sentinel "+s.Key+" needs a reason", "a set of a rule with --why",
				`type it again with --why "<why>"`)
		}
		if verb == "reset" {
			continue
		}
		v, refused := p.take(typed(p, r.Args["value"]), why, setCommand)
		if refused != nil {
			return nil, refused
		}
		values[i] = &yaml.Node{}
		if err := values[i].Encode(v); err != nil {
			return nil, err
		}
		values[i] = Long(values[i], why)
	}
	if project {
		file = ProjectFile
	}
	err = o.Files.Update(file, ModuleName, func(b []byte) ([]byte, error) {
		for i, s := range matched {
			module := ""
			if p := params[s.Key]; project && !p.Core {
				module = p.Module
			}
			var err error
			b, err = without(b, oldNames(l.params, l.es, s.Key))
			if err == nil && verb == "reset" {
				b, err = Unset(b, module, s.Key)
			} else if err == nil {
				b, err = SetKey(b, module, s.Key, values[i])
			}
			if err != nil {
				return nil, unkept(file, err)
			}
		}
		return b, nil
	})
	if err != nil {
		return nil, err
	}
	before := ss
	if project { // the value of the project, not the one that this chat has over it
		before, _ = l.in("")
	}
	o.log(r, key, rule, was(before, matched, key))
	if err := o.Follow(); err != nil {
		return nil, err
	}
	if l, err = o.layers(o.files()); err != nil {
		return nil, err
	}
	set, inChat := byKey(l, layer), byKey(l, r.Session)
	var out, hides []*msg.Settings
	for _, m := range matched {
		s := set[m.Key]
		s.Was = old[m.Key].Value
		if verb == "reset" && len(matched) > 1 && s.Source == old[m.Key].Source {
			continue // it had no value in this layer: nothing was taken back
		}
		out = append(out, s)
		if c := inChat[m.Key]; project && c.Source == FromSession {
			hides = append(hides, c) // the value of the chat, which hides the one of the project there
		}
	}
	return messages(append(out, hides...)), nil
}

// byKey gives the settings that l has in the chat, "" for the project, by their keys.
func byKey(l layers, chat string) map[string]*msg.Settings {
	out := map[string]*msg.Settings{}
	ss, _ := l.in(chat)
	for _, s := range ss {
		out[s.Key] = s
	}
	return out
}

// projectOnly refuses a value of where for a setting that only the project has.
func projectOnly(key, where string) *msg.Refusal {
	return msg.Refuse(errid.SettingsProjectOnly, key+" counts for the project only, and "+where+" sets it",
		"a value in "+ProjectFile, "the person sets it for the project, in the chat: /se:cfg set "+key+` <value> --project --why "<why>"`)
}

// unkept refuses a change that cannot be written around what a person wrote in the file.
func unkept(file string, err error) error {
	return msg.Refuse(errid.SettingsFileForm, file+": "+err.Error(), "a change of a setting keeps all else in the file",
		"change the setting in "+file+" by hand")
}

// typed gives the value of the command, a text, in the type of the parameter: 3 is a number for an int, and on stays a
// text for a parameter whose schema takes a text. The default says which kind a schema of several kinds means.
func typed(p Param, v any) any {
	s, ok := v.(string)
	if !ok {
		return v
	}
	if _, isText := p.Default().(string); isText {
		return v
	}
	var out any
	if yaml.Unmarshal([]byte(s), &out) != nil || out == nil {
		return v
	}
	return out
}

// Long gives the long form of a value, {value, why, by}: a set replaces the reason of the value before it too.
func Long(v *yaml.Node, why string) *yaml.Node {
	n := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Style: yaml.FlowStyle}
	for _, f := range []struct {
		k string
		v *yaml.Node
	}{{"value", v}, {"why", scalarNode(why)}, {"by", scalarNode("person")}} {
		if f.v.Value != "" || f.k == "value" {
			n.Content = append(n.Content, scalarNode(f.k), f.v)
		}
	}
	return n
}

func scalarNode(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}
}

// was says what each matched setting had in the settings before: "was 5", with its key where the command gave a pattern.
func was(before, matched []*msg.Settings, key string) string {
	old := map[string]string{}
	for _, s := range before {
		if old[s.Key] = fmt.Sprint(s.Value); s.Value == "" {
			old[s.Key] = `""`
		}
	}
	var out []string
	for _, s := range matched {
		name := s.Key + " "
		if s.Key == key {
			name = ""
		}
		out = append(out, name+"was "+old[s.Key])
	}
	return strings.Join(out, ", ")
}

// log appends the change to the log of its chat; the shell has no chat. A rule's change is an override. The change stands
// when the log takes no line.
func (o *Service) log(r *msg.Request, key string, rule bool, was string) {
	e := &msg.Log{Session: cmp.Or(r.Session, "shell"), Kind: "operation", Text: strings.Join(strings.Fields(fmt.Sprintf("cfg %s %s %v (%v, by %s, %s)",
		strings.TrimPrefix(r.Kind, "cfg/"), key, cmp.Or(r.Args["value"], any("")), r.Args["scope"], r.Actor, was)), " ")}
	if rule {
		e.Kind = "override"
	}
	if why, _ := r.Args["why"].(string); why != "" {
		e.Text += ": " + why
	}
	_, _ = o.Port.Call("log/append", e)
}

// projectOnly says whether key is the one of a setting that counts for the project only.
func (o *Service) projectOnly(key string) bool {
	l, err := o.layers(o.files())
	return err == nil && slices.ContainsFunc(l.params, func(p Param) bool { return p.Key == key && p.Project })
}
