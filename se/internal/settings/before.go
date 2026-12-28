package settings

// This file says what stood before an agent lowered the level of a check. An agent may do that for its own work and for a push
// of its own branch; for the branch that work lands in and for a release the level before it counts (F26.a, F51.a).

import (
	"fmt"
	"slices"
	"strings"

	sio "se/internal/io"
)

// Lowered is a setting of a check that nobody changed but an agent, or a hand that no command of SE knows.
type Lowered struct {
	Was any    // what held before the first such change
	By  string // agent or hand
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

// BeforeAgents gives each setting of a check (rule.…) of the project and the chat, "" for the project alone, that the person did
// not set last. entries are those of the settings files in force: they tell of a change on another machine, which has no
// record here. Of two values the stricter one counts.
func BeforeAgents(f sio.Files, chat string, entries []map[string]Entry) (map[string]Lowered, error) {
	rs, err := book{f}.all()
	if err != nil {
		return nil, err
	}
	type spot struct{ in, key string }
	last, seen := map[spot]Lowered{}, map[string]bool{}
	for _, r := range rs {
		if !strings.HasPrefix(r.Key, "rule.") || r.Void > 0 || r.In != ProjectFile && (chat == "" || r.In != ChatFile(chat)) {
			continue
		}
		at := spot{r.In, r.Key}
		seen[r.Key] = true
		if _, known := last[at]; r.By == "person" {
			delete(last, at)
		} else if !known {
			last[at] = Lowered{r.Was, r.By, r.No}
		}
	}
	out := map[string]Lowered{}
	take := func(key string, l Lowered) {
		if have, ok := out[key]; !ok || strictness(l.Was) > strictness(have.Was) {
			out[key] = l
		}
	}
	for at, l := range last {
		take(at.key, l)
	}
	for _, es := range entries {
		for k, e := range es {
			if strings.HasPrefix(k, "rule.") && e.By == "agent" && !seen[k] {
				take(k, Lowered{e.Was, e.By, 0})
			}
		}
	}
	return out, nil
}

// strictness orders the values of a check: a check that is on is stricter than one that is off, and the levels go by their order.
// A value that nobody knows is the strictest.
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
