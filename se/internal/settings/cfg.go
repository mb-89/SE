package settings

// This file is the card ST1.2: cfg get and cfg set, by key, key pattern or filter.

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/errid/register"
	"se/internal/items/filter"
	"se/internal/keep/confirmed"
	"se/internal/msg"
	"se/internal/settings/settingsfile"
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

// keyChars finds a text that holds only the characters of a key and *.
var keyChars = regexp.MustCompile(`^[a-zA-Z0-9*._-]*$`)

// like says whether the key matches the pattern, where * stands for any run of characters, dots included.
func like(pattern, key string) bool {
	ok, _ := path.Match(pattern, strings.ReplaceAll(key, "/", ".")) // there * stops at a slash alone
	return ok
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
	if name, ok := strings.CutPrefix(query, "sentinel."); ok && keyChars.MatchString(query) {
		keys := map[string]bool{}
		for _, e := range es {
			keys[api.LevelKey(e.ID.String())] = slices.Contains(e.Doors, "command") && (like(name, e.Name) || like(name, e.Name[strings.Index(e.Name, ".")+1:]))
		}
		return pick(func(s *msg.Settings) bool { return keys[s.Key] }), nil
	}
	if keyChars.MatchString(query) && strings.Contains(query, "*") {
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
	if name, ok := strings.CutPrefix(query, "component."); ok && keyChars.MatchString(query) {
		return msg.Refuse(errid.SettingsKeyUnknown, "no setting has the key "+query+": the project uses no component "+name+" that has a switch", want,
			"se/RUNME.cmd setup list names what the project uses; a tool file goes off when its entry leaves "+ProjectFile)
	}
	if r := settingsfile.NoLevel(es, query, "se cfg"); r != nil {
		return r
	}
	names := keysOf(near)
	if len(names) == 0 {
		names = Closest(keysOf(ss), query)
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

func keysOf(ss []*msg.Settings) []string {
	var out []string
	for _, s := range ss {
		out = append(out, s.Key)
	}
	return out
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
	l, err := o.follow(true)
	if err != nil {
		return nil, err
	}
	ss, _ := l.in(r.Session)
	query := strings.TrimSpace(fmt.Sprint(r.Args["query"]))
	out, err := Match(l.es, ss, query)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 && keyChars.MatchString(query) {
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
		if l, err := o.layers(o.files()); err == nil && slices.ContainsFunc(l.params, func(p Param) bool { return p.Key == key && p.Project }) {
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
		if _, probs := settingsfile.Parse(f.path, f.data); f.err != nil || len(probs) > 0 && (f.path == file || project && f.chat == "") {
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
	case len(matched) == 0, matched[0].Key != key && keyChars.MatchString(key) && !strings.Contains(key, "*") && !strings.HasPrefix(key, "sentinel."):
		return nil, notFound(l.es, ss, key, matched) // a bare word is a filter too, and it names no setting the person means
	case len(matched) > 1 && !batch:
		return nil, msg.Refuse(errid.SettingsKeyMany, fmt.Sprintf("the key matches %d settings and a batch write needs --batch", len(matched)),
			"a key that matches more than one setting comes with --batch",
			"give --batch, or a key that matches one setting")
	}
	layer := r.Session // the answer and the log show the layer that was set
	if project {
		layer, file = "", ProjectFile
	}
	old := byKey(l, layer)
	steps := make([]confirmed.Step, len(matched))
	params, rule := map[string]Param{}, false
	for _, p := range l.params {
		params[p.Key] = p
	}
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
		steps[i] = confirmed.Step{Do: verb, Key: s.Key, Old: oldNames(l.params, l.es, s.Key)}
		if project && !p.Core {
			steps[i].Module = p.Module
		}
		if verb == confirmed.DoReset {
			continue
		}
		v, refused := p.take(typed(p, r.Args["value"]), why, setCommand)
		if refused != nil {
			return nil, refused
		}
		n, err := long(v, why)
		if err != nil {
			return nil, err
		}
		if steps[i].Text, err = yaml.Marshal(n); err != nil {
			return nil, err
		}
	}
	err = confirmed.Change(o.Files, file, ModuleName, o.edit, steps...)
	if errors.As(err, new(confirmed.Unrecorded)) { // the person's change counts all the same
		err = o.unrecorded(file, steps)
	}
	if err != nil {
		return nil, err
	}
	o.log(r, key, rule, was(old, matched, key))
	if l, err = o.follow(true); err != nil {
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

// edit makes a step of cfg/set, cfg/reset or cfg/renew on the text b of the settings file p (confirmed.Edit).
func (o *Service) edit(p string, b []byte, s confirmed.Step) ([]byte, error) {
	if s.Do == confirmed.DoRenew { // with the names that the parts of the project know, as renew has them
		l, err := o.layers([]file{{path: p, data: b}})
		if err != nil {
			return nil, err
		}
		now, _, _, err := l.renewed(b)
		return now, err
	}
	now, err := without(b, s.Old)
	if err == nil && s.Do == confirmed.DoReset {
		now, err = Unset(now, s.Module, s.Key)
	} else if err == nil {
		var doc yaml.Node
		switch err = yaml.Unmarshal(s.Text, &doc); {
		case err == nil && len(doc.Content) == 1:
			now, err = SetKey(now, s.Module, s.Key, doc.Content[0])
		case err == nil:
			err = errors.New("the value of " + s.Key + " is empty")
		}
	}
	if err != nil {
		return nil, unkept(p, err)
	}
	return now, nil
}

// unkept refuses a change that cannot be written around what a person wrote in the file.
func unkept(file string, err error) error {
	return msg.Refuse(errid.SettingsFileForm, file+": "+err.Error(), "a change of a setting keeps all else in the file",
		"change the setting in "+file+" by hand")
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

// typed gives the value of the command, a text, in the type of the parameter: 3 is a number for an int, and on stays a
// text for a parameter whose schema takes a text. The default says which kind a schema of several kinds means.
func typed(p Param, v any) any {
	s, ok := v.(string)
	if _, isText := p.Default().(string); !ok || isText {
		return v
	}
	var out any
	if yaml.Unmarshal([]byte(s), &out) != nil || out == nil {
		return v
	}
	return out
}

// long gives the long form of a value, {value, why, by}: a set replaces the reason of the value before it too.
func long(v any, why string) (*yaml.Node, error) {
	n := &yaml.Node{}
	err := n.Encode(struct {
		Value any
		Why   string `yaml:",omitempty"`
		By    string
	}{v, why, "person"})
	n.Style = yaml.FlowStyle
	return n, err
}

// was says what each matched setting had in the settings before: "was 5", with its key where the command gave a pattern.
func was(old map[string]*msg.Settings, matched []*msg.Settings, key string) string {
	var out []string
	for _, s := range matched {
		v := fmt.Sprint(old[s.Key].Value)
		if v == "" {
			v = `""`
		}
		out = append(out, strings.TrimPrefix(s.Key+" was "+v, key+" "))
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
