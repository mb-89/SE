package retro

import (
	"fmt"
	"time"
)

// Unused is a command that nobody ran since the time From, and when it last ran before; zero: the log names no run.
type Unused struct {
	Name       string
	From, Last time.Time
}

// unusedClass is the class of the commands that nobody uses. None goes before the person says yes.
const unusedClass = "Commands that nobody uses"

// dropping proposes for each command that it goes.
func dropping(us []Unused) []Finding {
	var out []Finding
	for _, u := range us {
		says := fmt.Sprintf("no run in the operation log, which names such runs since %s", u.From.Format(time.DateOnly))
		if !u.Last.IsZero() {
			says = "the last run was on " + u.Last.Format(time.DateOnly)
		}
		out = append(out, plan(code("se "+u.Name), says, onYes+"drop it"))
	}
	return out
}
