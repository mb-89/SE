package settings

// This file says what stood before an agent lowered the level of a check. An agent may do that for its own work and for a push
// of its own branch; for the branch that work lands in and for a release the level before it counts (F26.a, F51.a).

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	sio "se/internal/io"
)

// Lowered is a setting of a check that nobody changed but an agent, or a hand that no command of SE knows.
type Lowered struct {
	Was any    // what held before the first such change
	By  string // agent or hand
	In  string // the file that holds it: ProjectFile, or that of the chat
	No  int    // the number of that change; 0 where only the entry of the file says it
}

// Said names who changed it, for a refusal.
func (l Lowered) Said() string {
	who := "an agent changed it"
	if l.By == byHand {
		who = "somebody changed it past the commands of SE"
	}
	if l.No > 0 {
		who += fmt.Sprintf(" (#%d)", l.No)
	}
	return who
}

// BeforeAgents gives each setting of a check (rule.…), and the test command, of the project and the chat, "" for the project alone, that the person did
// not set last, with what held before. layers are the entries of the settings files in force, the chat's first, the project's
// last; base is se.yaml of the branch that the work goes to, nil for none; standard gives the default of a key. The records of this machine tell each change; an entry
// and base tell of one that was made elsewhere. Of two values the stricter one counts.
func BeforeAgents(f sio.Files, chat string, layers []map[string]Entry, base []byte, standard func(key string) any) (map[string]Lowered, error) {
	rs, err := book{f}.all()
	if err != nil {
		return nil, err
	}
	type spot struct{ in, key string }
	last := map[spot]Lowered{}
	said := map[spot]any{} // what the person set last, while nobody changed it since
	for _, r := range rs {
		if !judges(r.Key) || r.Void > 0 || r.In != ProjectFile && (chat == "" || r.In != ChatFile(chat)) {
			continue
		}
		at := spot{r.In, r.Key}
		if _, known := last[at]; r.By == "person" {
			delete(last, at)
			said[at] = r.Value
			continue
		} else if !known {
			last[at] = Lowered{r.Was, r.By, r.In, r.No}
		}
		delete(said, at)
	}
	out := map[string]Lowered{}
	take := func(key string, l Lowered) {
		if have, ok := out[key]; !ok || Stricter(l.Was, have.Was) {
			out[key] = l
		}
	}
	for at, l := range last {
		take(at.key, l)
	}
	persons := map[string]bool{} // what the person set, with nothing before it in a nearer file
	near := map[string]bool{}
	was, _ := ParseProject(base)
	now := map[string]Entry{}
	if len(layers) > 0 {
		now = layers[len(layers)-1]
	}
	for i, es := range layers {
		in := ProjectFile
		if i < len(layers)-1 {
			in = ChatFile(chat)
		}
		for k, e := range es {
			switch {
			case !judges(k):
				continue
			case e.By == "agent":
				take(k, Lowered{e.Was, e.By, in, 0})
			case in != ProjectFile && e.By == "": // a chat has no branch to compare with: the project's value stands before it
				l := Lowered{standard(k), byHand, in, 0}
				if p, set := now[k]; set {
					l.Was = p.Value
				}
				take(k, l)
			}
			if l, open := last[spot{in, k}]; open && l.By == byHand { // somebody wrote another value into the person's entry
				continue
			}
			if b, stood := was[k]; in == ProjectFile && stood && e.At != "" && b.At == e.At && !same(b, e) {
				continue
			}
			yes, set := said[spot{ProjectFile, k}]
			set = set && i == len(layers)-1 && fmt.Sprint(plain(yes)) == fmt.Sprint(plain(e.Value))
			persons[k] = persons[k] || !near[k] && (e.By == "person" || set && e.By != "agent")
		}
		for k := range es {
			near[k] = true
		}
	}
	if base != nil {
		keys := maps.Clone(was)
		maps.Copy(keys, now)
		for k := range keys {
			b, stood := was[k]
			n, stands := now[k]
			if !judges(k) || stood && stands && same(b, n) {
				continue
			}
			l := Lowered{b.Value, byHand, ProjectFile, 0}
			if b.By == "agent" {
				l.Was = b.Was
			}
			if l.Was == nil {
				l.Was = standard(k)
			}
			take(k, l)
		}
	}
	for k := range persons {
		if persons[k] {
			delete(out, k)
		}
	}
	return out, nil
}

// same says whether two entries have one value.
func same(a, b Entry) bool { return fmt.Sprint(plain(a.Value)) == fmt.Sprint(plain(b.Value)) }

// IsCheck says whether the key is a setting of a check.
func IsCheck(key string) bool { return strings.HasPrefix(key, "rule.") }

// TestCommand is the setting with the command that runs the project's tests.
const TestCommand = "tests.command"

// judges says whether the key is one whose value from before an agent counts for a landing and a release.
func judges(key string) bool { return IsCheck(key) || key == TestCommand }

// wasOf is the old value that the long form of a new entry of a check says. An agent that changes its own change keeps what stood
// before the first one: that is the value that the person knows. For any other change it is was, the value in force before.
func wasOf(before Entry, key, by string, was any) any {
	if judges(key) && by == "agent" && before.By == "agent" {
		return before.Was
	}
	return was
}

// WasOf is wasOf for the command beside the owner (se config).
func WasOf(before Entry, key, by string, was any) any { return wasOf(before, key, by, was) }

// Stricter says whether the value a of a check is stricter than b: one that is on than one that is off, and the levels by their
// order. A value that nobody knows is the strictest.
func Stricter(a, b any) bool { return strictness(a) > strictness(b) }

func strictness(v any) int {
	switch v {
	case false:
		return 0
	case true:
		return 1
	}
	if i := slices.Index(Levels(), fmt.Sprint(v)); i >= 0 {
		return i
	}
	return len(Levels())
}
