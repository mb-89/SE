package settings

// This file keeps the record of each changed setting: who, when, why and the value before, with a number that se cfg undo
// takes. It lies beside the settings of the chats, on this machine; se.yaml holds the same words for a project setting, and
// Git the older ones.

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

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
	By      string `json:"by"`            // person, agent or hand
	Session string `json:"session"`       // the chat of who made it; "" for a shell of the person
	In      string `json:"in"`            // the settings file that changed
	Key     string `json:"key"`           //
	Was     any    `json:"was"`           // the value that held before
	Value   any    `json:"value"`         // the value that the file has since; nil: none
	Old     string `json:"old,omitempty"` // the whole entry of the file before, in YAML; "" for none
	Why     string `json:"why,omitempty"` //
	Undoes  int    `json:"undoes,omitempty"`
	Void    int    `json:"void,omitempty"` // the number of a change that was not written after all
}

// change is one change to make: the record without its number, and the new entry; nil takes the key out.
type change struct {
	record
	module string
	entry  *yaml.Node
}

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

// records gives the changes of this project, oldest first. A line that does not read is left out.
func (o *Service) records() ([]record, error) {
	b, err := o.Files.Read(recordsFile)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	var out []record
	void := map[int]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		var r record
		if json.Unmarshal([]byte(l), &r) != nil {
			continue
		}
		if r.Void > 0 {
			void[r.Void] = true
			continue
		}
		out = append(out, r)
	}
	for i := range out {
		if void[out[i].No] {
			out[i].Void = out[i].No // it keeps its number
		}
	}
	return out, nil
}

// append writes records at the end of the file, each with the next number, and gives them.
func (o *Service) append(rs []record) ([]record, error) {
	have, err := o.records()
	if err != nil {
		return nil, err
	}
	next := 1
	if n := len(have); n > 0 {
		next = have[n-1].No + 1
	}
	var text strings.Builder
	for i := range rs {
		if rs[i].Void == 0 {
			rs[i].No, next = next, next+1
		}
		b, err := json.Marshal(rs[i])
		if err != nil {
			return nil, err
		}
		text.Write(append(b, '\n'))
	}
	err = o.Files.Update(recordsFile, ModuleName, func(b []byte) ([]byte, error) { return append(b, text.String()...), nil })
	return rs, err
}

// now is the time of a record.
func (o *Service) now() string {
	if o.clock == nil {
		return ""
	}
	return o.clock.Now().UTC().Format(time.RFC3339)
}

// make makes the changes and gives their records. Each change is on record before it is written: a change that nobody
// can find is none.
func (o *Service) make(cs []change) ([]record, error) {
	o.mu.Lock() // Follow would take a change with no record yet for one by hand
	defer o.mu.Unlock()
	rs := make([]record, len(cs))
	var files []string
	for i, c := range cs {
		rs[i] = c.record
		if !slices.Contains(files, c.In) {
			files = append(files, c.In)
		}
		b, err := o.Files.Read(c.In)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, err
		}
		rs[i].Old = entryOf(b, c.module, c.Key)
	}
	rs, err := o.append(rs)
	if err != nil {
		return nil, msg.Refuse(errid.SettingsRecord, "SE cannot write down the change of the setting, so it is not made: "+err.Error(),
			"each change has its record in "+recordsFile, "check that the disk has room and that you may write in .se/, then try again")
	}
	for _, f := range files {
		err := o.Files.Update(f, ModuleName, func(b []byte) ([]byte, error) {
			for _, c := range cs {
				if c.In != f {
					continue
				}
				if c.entry == nil || c.Undoes > 0 { // an undo gives back the whole entry, and keeps no word of the one that goes
					b = replace(b, c.module, c.Key, c.entry)
					continue
				}
				b = SetKey(b, c.module, c.Key, c.entry)
			}
			return append([]byte{}, b...), nil // nil would mean no change
		})
		if err != nil {
			var void []record
			for _, r := range rs {
				if r.In == f {
					void = append(void, record{Void: r.No})
				}
			}
			_, _ = o.append(void)
			return nil, err
		}
	}
	for _, r := range rs {
		o.see(r.In, r.Key, r.Value)
	}
	return rs, nil
}

// entryOf gives the entry of the key in a settings file as YAML, "" for none.
func entryOf(b []byte, module, key string) string {
	_, top := tree(b)
	if module != "" {
		if i := index(top, "components"); i < 0 {
			return ""
		}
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

// see keeps the value that a settings file holds for the key; nil: none.
func (o *Service) see(file, key string, v any) {
	if o.seen == nil {
		return // the next look reads all of them
	}
	if o.seen[file] == nil {
		o.seen[file] = map[string]any{}
	}
	if v == nil {
		delete(o.seen[file], key)
		return
	}
	o.seen[file][key] = v
}

// notice writes a record of each change of the files that came by no command of this machine: written by hand, or by Git.
// An entry that says who set it, and when, keeps its words. It runs under o.mu, at each look that finds other files.
func (o *Service) notice(files []file) {
	first := o.seen == nil
	if first {
		o.seen = map[string]map[string]any{}
	}
	var known map[[2]string]record // the last change of each setting
	if first {
		rs, err := o.records()
		if err != nil {
			o.seen = nil
			return
		}
		known = map[[2]string]record{}
		for _, r := range rs {
			if r.Void == 0 {
				known[[2]string{r.In, r.Key}] = r
			}
		}
	}
	var found []record
	for _, f := range files {
		if f.err != nil {
			continue
		}
		es, _ := parse(f.path, f.data)
		had := o.seen[f.path]
		now := map[string]any{}
		for _, key := range sorted(es) {
			e := es[key]
			e.Value, e.Was = plain(e.Value), plain(e.Was)
			now[key] = e.Value
			was, there := had[key]
			if first {
				r, ok := known[[2]string{f.path, key}]
				was, there = r.Value, ok
				if !ok && e.At == "" { // nobody knows since when it stands there
					continue
				}
			}
			if !there || fmt.Sprint(was) != fmt.Sprint(e.Value) {
				found = append(found, o.byHand(f, key, was, e))
			}
		}
		for _, key := range sorted(had) {
			if _, ok := now[key]; !ok {
				found = append(found, o.byHand(f, key, had[key], Entry{}))
			}
		}
		if first {
			for _, k := range sorted2(known) {
				if r := known[k]; k[0] == f.path && r.Value != nil && now[k[1]] == nil {
					found = append(found, o.byHand(f, k[1], r.Value, Entry{}))
				}
			}
		}
		o.seen[f.path] = now
	}
	if len(found) > 0 {
		_, _ = o.append(found) // with no record, se.yaml and Git still hold the change
	}
}

// plain gives a value as the file of the records keeps it: YAML reads a date as a time, and JSON has none.
func plain(v any) any {
	if t, ok := v.(time.Time); ok {
		return text(t)
	}
	return v
}

// byHand gives the record of the change of the key from was to the entry e that the file has now.
func (o *Service) byHand(f file, key string, was any, e Entry) record {
	r := record{At: o.now(), By: byHand, In: f.path, Key: key, Was: was, Value: e.Value, Why: "no reason given"}
	if e.At != "" { // a command of SE wrote it, on another machine or in a shell
		r.At, r.By, r.Was = e.At, cmp.Or(e.By, byHand), e.Was
	}
	if e.Why != "" {
		r.Why = e.Why
	}
	var v yaml.Node
	if r.Was != nil && v.Encode(r.Was) == nil { // the entry before is gone: its value stands for it
		b, _ := yaml.Marshal(Long(&v, mark{why: "the value before", by: r.By}))
		r.Old = strings.TrimSpace(string(b))
	}
	return r
}

func sorted2(m map[[2]string]record) [][2]string {
	out := make([][2]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.SortFunc(out, func(a, b [2]string) int { return strings.Compare(a[0]+"\x00"+a[1], b[0]+"\x00"+b[1]) })
	return out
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
// changed since the last retro. An undo gives back what was before, so an agent may undo each change of an agent. It is a
// change with a record of its own.
func (o *Service) undo(r *msg.Request) ([]msg.Message, error) {
	if r.Actor != "agent" && (r.Actor != "person" || r.Proof == "") {
		return nil, personOnly("", nil, false)
	}
	if err := o.Follow(); err != nil { // a change by hand comes on record first
		return nil, err
	}
	rs, err := o.records()
	if err != nil {
		return nil, err
	}
	pick, err := o.toUndo(r, rs)
	if err != nil {
		return nil, err
	}
	l, err := o.layers(o.files())
	if err != nil {
		return nil, err
	}
	params := map[string]Param{}
	for _, p := range l.params {
		params[p.Key] = p
	}
	cs := make([]change, len(pick))
	for i, x := range pick {
		if r.Actor == "agent" && x.By != "agent" && o.IsWall(x.Key) && weaker(x.Value, x.Was) {
			return nil, msg.Refuse(errid.SettingsPersonOnly, fmt.Sprintf("the person made change #%d, and to take it back opens %s", x.No, x.Key),
				"an agent makes a wall towards the outside no weaker", fmt.Sprintf("run se cfg set %s %v: it gives the question for the person", x.Key, x.Was))
		}
		c := change{record: record{At: o.now(), By: r.Actor, Session: r.Session, In: x.In, Key: x.Key, Was: x.Value,
			Why: fmt.Sprintf("undo of #%d", x.No), Undoes: x.No}}
		if p := params[x.Key]; x.In == ProjectFile && !p.Core {
			c.module = p.Module
		}
		var doc yaml.Node
		if x.Old != "" && yaml.Unmarshal([]byte(x.Old), &doc) == nil && len(doc.Content) == 1 {
			c.entry = doc.Content[0]
			_ = c.entry.Decode(&c.Value)
			if m, ok := c.Value.(map[string]any); ok && hasValue(m) {
				c.Value = m["value"]
			}
		}
		cs[i] = c
	}
	done, err := o.make(cs)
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
	switch n := r.Args["number"].(type) {
	case int:
		no = n
	case float64:
		no = int(n)
	}
	if no == 0 {
		mine := []string{ProjectFile, ChatFile(r.Session)}
		for _, x := range slices.Backward(rs) {
			if x.By != "agent" || x.Undoes > 0 || !slices.Contains(mine, x.In) {
				continue
			}
			if st := standing(rs, x.In, x.Key); len(st) > 0 && st[len(st)-1].No == x.No {
				return []record{x}, nil
			}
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
