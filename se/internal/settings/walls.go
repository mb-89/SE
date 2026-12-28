package settings

// This file keeps the walls: the few settings that open a way into the outside world. For each of them SE remembers the value
// that was last in force with a yes. What is in force after an edit by hand, a checkout or a deleted file is compared with
// that value: a weaker one waits, and the value with the yes holds until the person says yes to the new one. It stops a mistake
// of an agent, not a fraud: the file lies where the agent works.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// wallsFile holds the values with a yes, for the project and for each chat that has its own.
const wallsFile = chats + "walls.json"

// agreed is what holds with a yes at one place: "" for the project, else a chat.
type agreed struct {
	Value any `json:"value"`
	// Default says that no file set it: a default that changes with SE or with the flow tool is no change of a setting.
	Default bool `json:"default,omitempty"`
	// Said are the entries of the files that had a yes, or stood there before SE looked: one that a checkout brings back has it still.
	Said []string `json:"said,omitempty"`
}

// yeses are the values with a yes, by place and key.
type yeses map[string]map[string]agreed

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

func readYeses(f sio.Files) (yeses, bool) {
	b, err := f.Read(wallsFile)
	y := yeses{}
	if err != nil {
		return y, !errors.Is(err, sio.ErrNotFound)
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	_ = d.Decode(&y)
	for _, as := range y {
		for k, a := range as {
			a.Value = number(a.Value)
			as[k] = a
		}
	}
	return y, true
}

// said is an entry of a file as agreed keeps it.
func (e Entry) said() string { return fmt.Sprintf("%v|%s|%s|%s", plain(e.Value), e.By, e.At, e.Why) }

// hasYes says whether the entry e carries the person's yes: a command of theirs wrote it, here or on another machine, or it had
// one before. The words of a command belong to its value: with another value beside them they say nothing.
func (a agreed) hasYes(e Entry) bool {
	if slices.Contains(a.Said, e.said()) {
		return true
	}
	return e.By == "person" && e.At != "" && !slices.ContainsFunc(a.Said, func(s string) bool { return strings.Contains(s, "|"+e.At+"|") })
}

// at gives the value with a yes at the place, "" for the project; a chat with none of its own has the project's.
func (y yeses) at(place, key string) (agreed, bool) {
	a, ok := y[place][key]
	if !ok && place != "" {
		a, ok = y[""][key]
	}
	return a, ok
}

// hold finds the walls that are weaker now than the person agreed to, and keeps them in l.held: in gives the value with the
// yes for them. A place that SE never saw has nothing to compare with: what stands there is the start.
func (o *Service) hold(l *layers) {
	o.yesMu.Lock()
	defer o.yesMu.Unlock()
	o.settle(l, nil)
}

// settle is hold; with done, the changes that have a yes, it keeps their values as the new ones. The caller holds yesMu.
func (o *Service) settle(l *layers, done []record) {
	l.held = map[string]map[string]any{}
	y, there := o.yes, o.yes != nil
	if !there {
		y, there = readYeses(o.Files)
	}
	next := yeses{"": {}}
	wants := func(place, key string) bool {
		return slices.ContainsFunc(done, func(r record) bool { return r.Key == key && yesPlace(r.In) == place })
	}
	look := func(place string) {
		ss, _ := l.in(place)
		own := map[string]Entry{}
		if place == "" {
			own = l.project
		} else {
			for _, e := range l.chats[place] {
				own[e.Key] = Entry{Value: e.Value, By: e.By, At: e.At, Why: e.Why}
			}
		}
		for _, s := range ss {
			if !o.IsWall(s.Key) {
				continue
			}
			e, set := own[s.Key]
			set = set && (place == "" && s.Source == FromProject || place != "" && s.Source == FromSession)
			_, had := y[place][s.Key]
			if place != "" && !set && !had {
				continue // the chat has the project's
			}
			was, known := y.at(place, s.Key)
			i := slices.IndexFunc(l.params, func(p Param) bool { return p.Key == s.Key })
			value := plain(o.before(l.params[i], s))
			now := agreed{Value: value, Default: place == "" && s.Source == FromDefault, Said: was.Said}
			if set && !slices.Contains(now.Said, e.said()) {
				now.Said = append(slices.Clone(now.Said), e.said())
			}
			switch {
			case known && there && weaker(was.Value, value) && !(was.Default && now.Default) && !wants(place, s.Key) && !(set && was.hasYes(e)):
				if l.held[place] == nil {
					l.held[place] = map[string]any{}
				}
				l.held[place][s.Key] = was.Value
				l.wanted = append(l.wanted, waiting{place, s.Key, value})
				now = was
			case place != "" && !set:
				continue // it follows the project again
			}
			if next[place] == nil {
				next[place] = map[string]agreed{}
			}
			next[place][s.Key] = now
		}
	}
	look("") // first: a chat with no value of its own has what is held here
	for place := range y {
		if place != "" && l.chats[place] == nil {
			look(place)
		}
	}
	for place := range l.chats {
		look(place)
	}
	l.next = next
}

// waiting is a weaker value of a wall that waits for the person.
type waiting struct {
	place, key string
	value      any
}

// refusal says it, with the way out.
func (w waiting) refusal() *msg.Refusal {
	file, want := ProjectFile, fmt.Sprintf(`se cfg set %s %v --project --why "<why>" in a terminal`, w.key, w.value)
	if w.place != "" {
		file, want = ChatFile(w.place), fmt.Sprintf(`/se:cfg set %s %v --why "<why>" in that chat`, w.key, w.value)
	}
	return msg.Refuse(errid.SettingsNotInForce, fmt.Sprintf("%s would be %v after a change of %s by hand, which opens a way into the outside world", w.key, w.value, file),
		"only the person makes such a setting weaker", "if you want it, type "+want+"; else take the change back"+map[bool]string{true: ", or delete " + file + " when that chat has ended"}[w.place != ""]+". Until then the value before holds")
}

// keep writes the values with a yes as l has them. The caller holds yesMu.
func (o *Service) keep(l *layers) {
	b, err := json.Marshal(l.next)
	if err != nil {
		return
	}
	if old, _ := o.Files.Read(wallsFile); string(old) != string(b) {
		_ = o.Files.Update(wallsFile, ModuleName, func([]byte) ([]byte, error) { return b, nil }) // else the owner knows them until it ends
	}
	o.yes = l.next
}

// yesPlace gives the place of a settings file: "" for se.yaml, else its chat.
func yesPlace(file string) string {
	if file == ProjectFile {
		return ""
	}
	return strings.TrimSuffix(strings.TrimPrefix(file, chats), ".yaml")
}

// Agreed gives the walls of the chat, "" for the project, with the value that has a yes, for a reader beside the owner. The reader
// takes it where Opens says that its own value opens the wall.
func Agreed(f sio.Files, chat string) map[string]any {
	y, _ := readYeses(f)
	out := map[string]any{}
	for _, place := range []string{"", chat} {
		for k, a := range y[place] {
			out[k] = a
		}
	}
	return out
}

// Opens says whether the entry e of a settings file makes a wall weaker than a value of Agreed with no yes for it. set is false for
// the default, where no file has an entry.
func Opens(yes any, e Entry, set bool) bool {
	a, ok := yes.(agreed)
	return ok && weaker(a.Value, e.Value) && (set && !a.hasYes(e) || !set && !a.Default)
}

// AgreedValue is the value of an entry of Agreed.
func AgreedValue(yes any) any { a, _ := yes.(agreed); return a.Value }

func places(m map[string]map[string]any) []string { return slices.Sorted(maps.Keys(m)) }
