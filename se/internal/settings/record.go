package settings

// This file keeps the record of each changed setting: who, when, why and the value before, with a number that se cfg undo
// takes. It lies beside the settings of the chats, on this machine; se.yaml holds the same words for a project setting, and
// Git the older ones. It is also the one place where a change is written, and where a wall towards the outside is held.

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// UndoName is the request that takes a change of a setting back.
const UndoName = "cfg/undo"

// recordsFile holds one record in each line. Its name ends in no .yaml, so it is no layer of a chat.
const recordsFile = chats + "changes.jsonl"

// byHand is who made a change that came past the commands of SE: a person or an agent who wrote the file, or Git.
const byHand = "hand"

// record is one change of one setting.
type record struct {
	No      int    `json:"no"`
	At      string `json:"at"`
	By      string `json:"by"`               // person, agent or hand
	Session string `json:"session"`          // the chat of who made it; "" for a shell of the person
	In      string `json:"in"`               // the settings file that changed
	Module  string `json:"module,omitempty"` // the module whose entry of se.yaml holds the key; "" at the top
	Key     string `json:"key"`              //
	Was     any    `json:"was"`              // the value that held before
	Value   any    `json:"value"`            // the value that the file has since; nil: none
	Old     string `json:"old,omitempty"`    // the whole entry of the file before, in YAML; "" for none
	Why     string `json:"why,omitempty"`    //
	Held    bool   `json:"held,omitempty"`   // a change by hand that makes a wall weaker: it waits for the person, and Was stays in force
	Own     bool   `json:"own,omitempty"`    // the owner made it here: no change that came by a file
	Undoes  int    `json:"undoes,omitempty"` //
	Void    int    `json:"void,omitempty"`   // the number of a change that was not written after all
	Before  string `json:"before,omitempty"` // the file before, where this change was the only one
	After   string `json:"after,omitempty"`  // the hash of the file after it: while it holds, an undo gives back Before to the letter
}

// change is one change to make: the record without its number, and the new entry; nil takes the key out.
type change struct {
	record
	entry *yaml.Node
	back  *record // the change that this one takes back
}

// keepable is the largest settings file that a record keeps whole.
const keepable = 16 << 10

// Walls gives the settings that open a way into the outside world, or to a yes in the name of the person: an agent makes
// one of them stricter, and only the person makes it weaker. The one list of them is reserved: of cfg set in the
// manifest of this module.
func Walls() []string {
	ms, _ := resolve.Load(resolve.Builtin()) // the built-in manifests load: their tests say so
	var out []string
	for _, m := range ms {
		for _, c := range m.Commands {
			for _, cond := range c.Reserved {
				if key := cond["key"]; c.Request == SetName && key != "" {
					out = append(out, key)
				}
			}
		}
	}
	return out
}

// IsWall says whether only the person makes the setting weaker.
func (o *Service) IsWall(key string) bool {
	o.wallsOnce.Do(func() { o.walls = Walls() })
	return slices.Contains(o.walls, key)
}

// weaker says whether the change of a wall from the value was to the value now opens it. A wall with no levels has no
// stricter side: each change counts.
func weaker(was, now any) bool {
	a, b := slices.Index(resolve.Levels(), fmt.Sprint(was)), slices.Index(resolve.Levels(), fmt.Sprint(now))
	if a < 0 || b < 0 {
		return fmt.Sprint(was) != fmt.Sprint(now)
	}
	return b < a
}

// book is the file of the records.
type book struct{ files sio.Files }

// all gives the changes of this project, oldest first. A line that does not read is left out.
func (b book) all() ([]record, error) {
	data, err := b.files.Read(recordsFile)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	return recordsIn(data), nil
}

func recordsIn(data []byte) []record {
	var out []record
	void := map[int]bool{}
	for _, l := range bytes.Split(data, []byte("\n")) {
		var r record
		d := json.NewDecoder(bytes.NewReader(l))
		d.UseNumber() // 1000000 stays as it is written
		if d.Decode(&r) != nil {
			continue
		}
		if r.Void > 0 {
			void[r.Void] = true
			continue
		}
		r.Was, r.Value = number(r.Was), number(r.Value)
		out = append(out, r)
	}
	for i := range out {
		if void[out[i].No] {
			out[i].Void = out[i].No // it keeps its number
		}
	}
	return out
}

// number gives a number of JSON as YAML has it.
func number(v any) any {
	n, ok := v.(json.Number)
	if !ok {
		return v
	}
	if i, err := n.Int64(); err == nil {
		return i
	}
	f, _ := n.Float64()
	return f
}

// add writes records at the end of the file, each with the next number, and gives them.
func (b book) add(rs []record) ([]record, error) {
	err := b.files.Update(recordsFile, ModuleName, func(old []byte) ([]byte, error) { // under the lock of the file: two writers get two numbers
		next := 1
		if have := recordsIn(old); len(have) > 0 {
			next = have[len(have)-1].No + 1
		}
		out := bytes.NewBuffer(old)
		for i := range rs {
			if rs[i].Void == 0 {
				rs[i].No, next = next, next+1
			}
			l, err := json.Marshal(rs[i])
			if err != nil {
				return nil, err
			}
			out.Write(append(l, '\n'))
		}
		return out.Bytes(), nil
	})
	return rs, err
}

// Kept is a change of a setting that a command beside the owner makes (se config).
type Kept struct {
	At, By, Session, In, Module, Key, Why string
	Was, Value                            any
	Before                                []byte // the settings file before the change
}

// Keep puts the change on record and gives its number. The caller writes it after that, and calls Drop when it cannot.
func Keep(f sio.Files, k Kept) (int, error) {
	rs, err := book{f}.add([]record{{At: k.At, By: k.By, Session: k.Session, In: k.In, Module: k.Module, Key: k.Key, Was: k.Was, Value: k.Value, Why: k.Why,
		Old: entryOf(k.Before, k.Module, k.Key)}})
	if err != nil {
		return 0, err
	}
	return rs[0].No, nil
}

// Drop says that the change with the number was not made.
func Drop(f sio.Files, no int) { _, _ = book{f}.add([]record{{Void: no}}) }

// now is the time of a record.
func (o *Service) now() string {
	if o.clock == nil {
		return ""
	}
	return o.clock.Now().UTC().Format(time.RFC3339)
}

// apply gives the settings file b with the change c.
func (c change) apply(b []byte) []byte {
	switch {
	case c.back != nil && c.back.After != "" && c.back.After == hash(b): // nothing else changed since
		return []byte(c.back.Before)
	case c.entry == nil || c.back != nil: // an undo gives back the whole entry, and keeps no word of the one that goes
		return replace(b, c.Module, c.Key, c.entry)
	}
	return SetKey(b, c.Module, c.Key, c.entry)
}

func hash(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }

// make makes the changes that r asks for and gives their records. The caller holds o.changing. Each change is on record before
// it is written: a change that nobody can find is none. approved: the person said yes to it.
func (o *Service) make(r *msg.Request, cs []change, approved bool) ([]record, error) {
	o.mu.Lock() // Follow would take a change with no record yet for one by hand
	defer o.mu.Unlock()
	was := o.files()
	if len(was) == 0 {
		return nil, noProject()
	}
	now := slices.Clone(was)
	at := func(p string) *file {
		i := slices.IndexFunc(now, func(f file) bool { return f.path == p })
		if i < 0 {
			now = append(now, file{path: p, chat: strings.TrimSuffix(strings.TrimPrefix(p, chats), ".yaml")})
			i = len(now) - 1
		}
		return &now[i]
	}
	rs := make([]record, len(cs))
	var touched []string
	for i, c := range cs {
		f := at(c.In)
		if !slices.Contains(touched, c.In) {
			if _, probs := parse(f.path, f.data); f.err != nil || len(probs) > 0 { // to edit it would drop what stands there
				return nil, noRead(f.path)
			}
			touched = append(touched, c.In)
		}
		rs[i] = c.record
		rs[i].Own = true
		rs[i].Old = entryOf(f.data, c.Module, c.Key)
		next := c.apply(f.data)
		if one := func(x change) bool { return x.In == c.In }; len(f.data) <= keepable && !slices.ContainsFunc(cs[i+1:], one) && !slices.ContainsFunc(cs[:i], one) {
			rs[i].Before, rs[i].After = string(f.data), hash(next)
		}
		f.data = next
		es, _ := parse(f.path, next)
		rs[i].Value = plain(es[c.Key].Value)
	}
	if !approved && !trusted(r) {
		if err := o.held(r, was, now, cs); err != nil {
			return nil, err
		}
	}
	rs, err := book{o.Files}.add(rs)
	if err != nil {
		return nil, msg.Refuse(errid.SettingsRecord, "SE cannot write down the change of the setting, so it is not made: "+err.Error(),
			"each change has its record in "+recordsFile, "check that the disk has room and that you may write in .se/, then try again")
	}
	for i, p := range touched {
		old := []byte(nil)
		if k := slices.IndexFunc(was, func(f file) bool { return f.path == p }); k >= 0 {
			old = was[k].data
		}
		next := at(p).data
		err := o.Files.Update(p, ModuleName, func(b []byte) ([]byte, error) {
			if !bytes.Equal(b, old) {
				return nil, msg.Refuse(errid.SettingsFileForm, p+" changed at the same moment", "one change of a settings file at a time", "run the command again")
			}
			return append([]byte{}, next...), nil // nil would mean no change
		})
		if err != nil {
			var void []record
			for _, x := range rs {
				if slices.Contains(touched[i:], x.In) {
					void = append(void, record{Void: x.No})
				}
			}
			_, _ = book{o.Files}.add(void)
			return nil, err
		}
		o.look(*at(p))
	}
	return rs, nil
}

func noProject() error {
	return msg.Refuse(errid.SettingsNoProject, "this folder is no SE project: SE keeps no settings here",
		ProjectFile+" at the top of the project, with the key project:", "se new makes it an SE project")
}

func noRead(p string) error {
	return msg.Refuse(errid.SettingsFileForm, p+" does not read as settings", "a settings file in YAML", "fix "+p+" first; se status W names the line")
}

// trusted says whether the request is the person's for sure: typed in the chat, answered at the prompt of a terminal, or a button of
// a page. A command in a shell with no chat can also come from an agent that SE does not see.
func trusted(r *msg.Request) bool {
	return r.Actor == "person" && r.Proof != "" && (r.Proof != cli.ProofTyped || r.Session != "")
}

// held refuses changes that make a wall weaker anywhere: in the project, or in a chat. An agent may take back its own change,
// when nobody else changed the wall since.
func (o *Service) held(r *msg.Request, was, now []file, cs []change) error {
	a, err := o.layers(was)
	if err != nil {
		return err
	}
	b, err := o.layers(now)
	if err != nil {
		return err
	}
	params := map[string]Param{}
	for _, p := range a.params {
		params[p.Key] = p
	}
	var rs []record
	for _, chat := range append([]string{""}, slices.Sorted(maps.Keys(join(a.chats, b.chats)))...) {
		before := map[string]any{}
		ss, _ := a.in(chat)
		for _, s := range ss {
			before[s.Key] = o.before(params[s.Key], s)
		}
		ss, _ = b.in(chat)
		for _, s := range ss {
			if !o.IsWall(s.Key) || !weaker(before[s.Key], o.before(params[s.Key], s)) {
				continue
			}
			if rs == nil {
				if rs, err = (book{o.Files}).all(); err != nil {
					return err
				}
			}
			others := func(c change) bool { return c.Key == s.Key && (c.back == nil || !ownOnly(rs, *c.back)) }
			if r.Actor == "agent" && !slices.ContainsFunc(cs, others) && slices.ContainsFunc(cs, func(c change) bool { return c.Key == s.Key }) {
				continue
			}
			want := fmt.Sprintf("se cfg set %s %v", s.Key, o.before(params[s.Key], s))
			if chat == "" {
				want += " --project"
			}
			if r.Actor == "agent" {
				return msg.Refuse(errid.SettingsPersonOnly, "this change opens "+s.Key+", a way into the outside world", "only the person makes such a setting weaker",
					"run "+want+` --why "<why>": it gives the question for the person`)
			}
			return msg.Refuse(errid.SettingsPersonOnly, "this change opens "+s.Key+", a way into the outside world, and nobody was asked", "the person says yes to it in a terminal",
				map[bool]string{true: "type " + want + ` --why "<why>" in a terminal: SE asks there`, false: "type /" + strings.Replace(want, "se ", "se:", 1) + ` --why "<why>" in the chat ` + chat}[chat == ""])
		}
	}
	return nil
}

// ownOnly says whether an agent made the change x here, by a command, and nobody else changed its key since.
func ownOnly(rs []record, x record) bool {
	return x.By == "agent" && x.Own && !slices.ContainsFunc(rs, func(r record) bool { return r.Key == x.Key && r.No > x.No && r.By != "agent" && r.Void == 0 })
}

func join(a, b map[string][]Override) map[string][]Override {
	out := maps.Clone(a)
	maps.Copy(out, b)
	return out
}

// entryOf gives the entry of the key in a settings file as YAML, "" for none.
func entryOf(b []byte, module, key string) string {
	_, top := tree(b)
	if module != "" {
		top = child(top, "components", "se", "config", module)
	}
	m, _, i := lookup(top, key)
	if i < 0 {
		return ""
	}
	v := *m.Content[i+1]
	v.HeadComment, v.LineComment, v.FootComment = "", "", ""
	out, _ := yaml.Marshal(&v)
	return strings.TrimSpace(string(out))
}

// seen is a value of a settings file at the last look.
type seen struct{ value any }

// look keeps the values that a settings file has now.
func (o *Service) look(f file) {
	es, _ := parse(f.path, f.data)
	if o.seen == nil {
		o.seen = map[string]map[string]seen{}
	}
	o.seen[f.path] = map[string]seen{}
	for k, e := range es {
		o.seen[f.path][k] = seen{plain(e.Value)}
	}
}

// notice writes a record of each change of the files that came by no command of this owner: written by hand, or by Git. An
// entry with a time that SE did not see before keeps its own words: a command of SE wrote it, on another machine or in a shell.
// A file that does not read now, such as one with a conflict of a merge, waits until it does. It runs under o.mu, at each
// look that finds other files.
func (o *Service) notice(files []file) {
	var rs []record
	read := false
	last := func(p, key string) (record, bool) { // the last record of a setting
		if !read {
			all, err := book{o.Files}.all()
			if err != nil {
				return record{}, false
			}
			rs, read = all, true
		}
		for _, r := range slices.Backward(rs) {
			if r.In == p && r.Key == key && r.Void == 0 {
				return r, true
			}
		}
		return record{}, false
	}
	var found []record
	for _, f := range files {
		es, probs := parse(f.path, f.data)
		if f.err != nil || len(probs) > 0 && len(es) == 0 {
			continue
		}
		had, known := o.seen[f.path]
		if !known { // the first look of this owner: the records say what it was
			had = map[string]seen{}
			_, _ = last("", "")
			for _, r := range rs {
				if r.In == f.path && r.Void == 0 {
					had[r.Key] = seen{r.Value}
				}
			}
		}
		for _, key := range slices.Sorted(maps.Keys(join2(had, es))) {
			was, there := had[key]
			e, is := es[key]
			e.Value, e.Was = plain(e.Value), plain(e.Was)
			if !is && was.value == nil || is && there && fmt.Sprint(was.value) == fmt.Sprint(e.Value) || !known && !there && e.At == "" {
				continue // the same, or nobody knows since when it stands there
			}
			if r, ok := last(f.path, key); ok && known && fmt.Sprint(r.Value) == fmt.Sprint(e.Value) {
				continue // a command beside the owner put it on record (Keep)
			}
			r := record{At: o.now(), By: byHand, In: f.path, Module: e.Module, Key: key, Was: was.value, Value: e.Value, Why: "no reason given"}
			if !is {
				if x, ok := last(f.path, key); ok {
					r.Module = x.Module
				}
			}
			if _, _ = last("", ""); e.At != "" && !slices.ContainsFunc(rs, func(x record) bool { return x.In == f.path && x.Key == key && x.At == e.At }) {
				r.At, r.By, r.Was, r.Why = e.At, cmp.Or(e.By, byHand), e.Was, cmp.Or(e.Why, r.Why)
			}
			var v yaml.Node
			if r.Was != nil && v.Encode(r.Was) == nil { // the entry before is gone: its value stands for it
				b, _ := yaml.Marshal(Long(&v, mark{why: "the value before", by: r.By}))
				r.Old = strings.TrimSpace(string(b))
			}
			r.Held = r.By != "person" && o.IsWall(key) && o.opens(files, f, r, was.value)
			found = append(found, r)
		}
		o.look(f)
	}
	if len(found) > 0 {
		slices.SortStableFunc(found, func(a, b record) int { return strings.Compare(a.At, b.At) })
		_, _ = book{o.Files}.add(found) // with no record, se.yaml and Git still hold the change
	}
}

// opens says whether the change r of the file f, whose entry had the value before, makes its wall weaker.
func (o *Service) opens(files []file, f file, r record, before any) bool {
	l, err := o.layers(files)
	if err != nil {
		return true // nobody can tell
	}
	i := slices.IndexFunc(l.params, func(p Param) bool { return p.Key == r.Key })
	if i < 0 {
		return false
	}
	p := l.params[i]
	below := o.before(p, &msg.Settings{Value: p.Default(), Source: FromDefault}) // what holds with no entry
	if f.chat != "" {
		ss, _ := l.in("")
		for _, s := range ss {
			if s.Key == r.Key {
				below = o.before(p, s)
			}
		}
	}
	or := func(v any) any {
		if v == nil {
			return below
		}
		return v
	}
	return weaker(or(before), or(r.Value))
}

// Waiting gives the keys of a settings file at path that a change by hand made weaker, each with the value that stays in force
// until the person says yes; nil for none. es are the values of the file. Only a wall waits.
func Waiting(f sio.Files, path string, es map[string]Entry) map[string]Entry {
	rs, err := book{f}.all()
	if err != nil {
		return nil
	}
	last := map[string]record{}
	for _, r := range rs {
		if r.In == path && r.Void == 0 {
			last[r.Key] = r
		}
	}
	out := map[string]Entry{}
	for k, r := range last {
		if r.Held && fmt.Sprint(r.Value) == fmt.Sprint(plain(es[k].Value)) {
			out[k] = Entry{Value: r.Was, Why: fmt.Sprintf("change #%d by hand waits for the person", r.No), By: "se", Module: r.Module}
		}
	}
	return out
}

// Hold puts what Waiting gives into the values es of the file at path, and gives the keys that wait.
func Hold(f sio.Files, path string, es map[string]Entry) []string {
	w := Waiting(f, path, es)
	for k, e := range w {
		if e.Value == nil {
			delete(es, k)
			continue
		}
		es[k] = e
	}
	return slices.Sorted(maps.Keys(w))
}

func join2(a map[string]seen, b map[string]Entry) map[string]bool {
	out := map[string]bool{}
	for k := range a {
		out[k] = true
	}
	for k := range b {
		out[k] = true
	}
	return out
}

// plain gives a value as the file of the records keeps it: YAML reads a date as a time, and JSON has none.
func plain(v any) any {
	if t, ok := v.(time.Time); ok {
		return text(t)
	}
	return v
}

// standing gives the changes of one place that nobody took back, oldest first: an undo takes the one it names away.
func standing(rs []record, in, key string) []record {
	var out []record
	for _, r := range rs {
		switch {
		case r.Void > 0 || r.In != in || r.Key != key:
		case r.Undoes > 0:
			out = slices.DeleteFunc(out, func(x record) bool { return x.No == r.Undoes })
		default:
			out = append(out, r)
		}
	}
	return out
}

// undo answers cfg/undo: it takes back the change with the number, else the last one of an agent, or with agent all that agents
// changed since the last retro. An undo gives back what was before. It is a change with a record of its own.
func (o *Service) undo(r *msg.Request) ([]msg.Message, error) {
	o.changing.Lock()
	defer o.changing.Unlock()
	if r.Actor != "agent" && (r.Actor != "person" || r.Proof == "") {
		return nil, personOnly("<key>", "<value>", false)
	}
	for _, f := range o.files() { // the records of a file that does not read are not up to date
		if _, probs := parse(f.path, f.data); f.err != nil || len(probs) > 0 && (f.chat == "" || f.chat == r.Session) {
			return nil, noRead(f.path)
		}
	}
	if err := o.Follow(); err != nil { // a change by hand comes on record first
		return nil, err
	}
	rs, err := book{o.Files}.all()
	if err != nil {
		return nil, err
	}
	pick, err := o.toUndo(r, rs)
	if err != nil {
		return nil, err
	}
	cs := make([]change, len(pick))
	for i, x := range pick {
		c := change{back: &pick[i], record: record{At: o.now(), By: r.Actor, Session: r.Session, In: x.In, Module: x.Module, Key: x.Key, Was: x.Value,
			Why: fmt.Sprintf("undo of #%d", x.No), Undoes: x.No}}
		var doc yaml.Node
		if x.Old != "" && yaml.Unmarshal([]byte(x.Old), &doc) == nil && len(doc.Content) == 1 {
			c.entry = doc.Content[0]
		}
		cs[i] = c
	}
	done, err := o.make(r, cs, false)
	if err != nil {
		return nil, err
	}
	a := &msg.Answer{Text: fmt.Sprintf("took back %d change%s", len(done), map[bool]string{true: "s"}[len(done) > 1])}
	for _, d := range done {
		o.log(r, d)
		place, value := "the project", "the default"
		if d.In != ProjectFile {
			place = "the chat " + strings.TrimSuffix(strings.TrimPrefix(d.In, chats), ".yaml")
			if d.In == ChatFile(r.Session) {
				place = "this chat"
			}
			value = "the value of the project"
		}
		if d.Value != nil {
			value = fmt.Sprint(d.Value)
		}
		a.Lines = append(a.Lines, fmt.Sprintf("%s is back from %v to %s for %s; #%d takes #%d back", d.Key, d.Was, value, place, d.No, d.Undoes))
	}
	return []msg.Message{a}, o.Follow()
}

// toUndo gives the changes that the request takes back, the newest first.
func (o *Service) toUndo(r *msg.Request, rs []record) ([]record, error) {
	none := func(cause, remedy string) error {
		return msg.Refuse(errid.SettingsUndo, cause, "a change of a setting that stands", remedy)
	}
	if all, _ := r.Args["agent"].(bool); all {
		since := o.lastRetro()
		var out []record
		done := map[[2]string]bool{}
		for _, x := range rs {
			at := [2]string{x.In, x.Key}
			if done[at] {
				continue
			}
			done[at] = true
			for _, s := range slices.Backward(standing(rs, x.In, x.Key)) { // down to the last change of anybody else
				if s.By != "agent" || s.At < since {
					break
				}
				out = append(out, s)
			}
		}
		if len(out) == 0 {
			return nil, none("no agent changed a setting since the last retro", "nothing to do")
		}
		slices.SortFunc(out, func(a, b record) int { return b.No - a.No })
		return out, nil
	}
	var no int
	_, _ = fmt.Sscan(fmt.Sprint(r.Args["number"]), &no)
	if no == 0 {
		var last *record // by its time: a change that came with a pull has a high number and can be old
		for i, x := range rs {
			if x.By != "agent" || x.Undoes > 0 || x.In != ProjectFile && x.In != ChatFile(r.Session) || last != nil && x.At < last.At {
				continue
			}
			if st := standing(rs, x.In, x.Key); len(st) > 0 && st[len(st)-1].No == x.No {
				last = &rs[i]
			}
		}
		if last != nil {
			return []record{*last}, nil
		}
		return nil, none("no change of an agent stands, in this chat or in the project", "give the number of a change: se cfg undo <number>; se cfg get '*' shows the settings")
	}
	i := slices.IndexFunc(rs, func(x record) bool { return x.No == no && x.Void == 0 })
	if i < 0 {
		return nil, none(fmt.Sprintf("there is no change #%d here", no), "give the number that se cfg set answered")
	}
	x := rs[i]
	st := standing(rs, x.In, x.Key)
	switch {
	case x.Undoes > 0:
		return nil, none(fmt.Sprintf("#%d took #%d back already", no, x.Undoes), "set the value again with se cfg set "+x.Key)
	case !slices.ContainsFunc(st, func(s record) bool { return s.No == no }):
		return nil, none(fmt.Sprintf("#%d was taken back before", no), "nothing to do")
	case st[len(st)-1].No != no:
		return nil, none(fmt.Sprintf("%s changed again after #%d", x.Key, no), fmt.Sprintf("take back #%d first: se cfg undo %d", st[len(st)-1].No, st[len(st)-1].No))
	}
	return []record{x}, nil
}

// lastRetro gives the time of the newest retro of this project, "" for none.
func (o *Service) lastRetro() string {
	const retros = ".se/retros/"
	names, _ := o.Files.List(retros)
	last := ""
	for _, n := range names {
		b, err := o.Files.Read(retros + strings.TrimSuffix(n, "/") + "/retro.yaml")
		var r struct {
			At time.Time `yaml:"at"`
		}
		if err != nil || yaml.Unmarshal(b, &r) != nil {
			continue
		}
		last = max(last, r.At.UTC().Format(time.RFC3339))
	}
	return last
}

// told logs the changes and gives the settings as they are now, each with the value before and its number.
func (o *Service) told(r *msg.Request, done []record) ([]msg.Message, error) {
	for _, d := range done {
		o.log(r, d)
	}
	if err := o.Follow(); err != nil {
		return nil, err
	}
	l, err := o.layers(o.files())
	if err != nil {
		return nil, err
	}
	chat := ""
	if len(done) > 0 && done[0].In != ProjectFile {
		chat = r.Session
	}
	now := map[string]*msg.Settings{}
	ss, _ := l.in(chat)
	for _, s := range ss {
		now[s.Key] = s
	}
	out := make([]msg.Message, 0, len(done))
	for _, d := range done {
		s := now[d.Key]
		s.Was, s.Number = d.Was, d.No
		out = append(out, s)
	}
	return out, nil
}
