package bridgehead

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"se/internal/agent/doors"
	sio "se/internal/io"
	harnessio "se/internal/io/harness"
	"se/internal/sentinel"
)

// Calls are the shell calls that SE let through and whose end it did not hear. The harness tells no end of a call that a person stopped or
// refused, and it tells the end from the folder where the call left the session.
type Calls struct {
	mu   sync.Mutex
	open []call
}

// call is one of them: its session, its ID or else its command, its folder, its event, and the SE projects that judged it.
type call struct {
	session, id, cwd string
	body             []byte
	tops             []string
}

// mostCalls bounds the calls that nobody ends.
const mostCalls = 256

// callIn reads the call of a tool event; false: it is none of a shell.
func callIn(body []byte) (call, bool) {
	var m struct {
		Session string `json:"session_id"`
		Cwd     string `json:"cwd"`
		Tool    string `json:"tool_name"`
		ID      string `json:"tool_use_id"`
		Input   struct {
			Command string `json:"command"`
		} `json:"tool_input"`
	}
	if json.Unmarshal(body, &m) != nil || !doors.Shell(m.Tool) {
		return call{}, false
	}
	if m.ID == "" {
		m.ID = m.Input.Command
	}
	return call{session: m.Session, id: m.ID, cwd: m.Cwd, body: body}, true
}

// starts keeps the call of the event body, which the places judged.
func (c *Calls) starts(body []byte, places []Place) {
	n, ok := callIn(body)
	for _, p := range places {
		if p.Top != "" && p.project() {
			n.tops = append(n.tops, p.Top)
		}
	}
	if c == nil || !ok || len(n.tops) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.open = append(c.open[max(0, len(c.open)+1-mostCalls):], n)
}

// ends forgets the call that the event body ends, and gives it; none has no folder.
func (c *Calls) ends(body []byte) call {
	n, ok := callIn(body)
	if c == nil || !ok {
		return call{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, x := range slices.Backward(c.open) {
		if x.session == n.session && x.id == n.id {
			c.open = slices.Delete(c.open, i, i+1)
			return x
		}
	}
	return call{}
}

// left gives the open calls: those of the session, which then are open no more, or with "" all.
func (c *Calls) left(session string) []call {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if session == "" {
		return slices.Clone(c.open)
	}
	var out []call
	c.open = slices.DeleteFunc(c.open, func(x call) bool {
		if x.session == session {
			out = append(out, x)
		}
		return x.session == session
	})
	return out
}

// also gives the places with those of the folders tops that are not among them: a call can have made one no SE project.
func (b Bridge) also(places []Place, tops []string) []Place {
	for _, top := range tops {
		if slices.ContainsFunc(places, func(p Place) bool { return p.Top == top }) {
			continue
		}
		if p, ok := b.At(filepath.FromSlash(top)); ok {
			places = append(places, p)
		}
	}
	return places
}

// unended looks at what calls left whose end nobody told, and gives the answer to the event of the kind; "": nothing to say. After a prompt,
// or the end of the session, its calls run no more. Before a call, one that is still open can have taken the se.yaml of its project away: it
// comes back first, so that the rules of the project judge the next call.
func (b Bridge) unended(kind, session string) string {
	act, calls := sentinel.Open, b.Calls.left("")
	if kind != "pre-tool" {
		act, calls = sentinel.Unended, b.Calls.left(session)
	}
	out := sio.Answer{Event: kind}
	for _, c := range calls {
		ev, err := (harnessio.Real{}).Event(c.body)
		a, ok := Action(ev)
		if err != nil || !ok {
			continue
		}
		a.Act = act
		for _, q := range b.also(nil, c.tops) {
			if act == sentinel.Open && q.project() {
				continue
			}
			if v, err := check(q.Hub, a); err == nil && v.Person != "" && !strings.Contains(out.Notice, v.Person) {
				out = with(out, sio.Answer{Context: "[SE] after a call whose end SE did not hear: " + v.Cause, Notice: v.Person})
			}
		}
	}
	if out.Notice == "" {
		return ""
	}
	_, text, _ := harnessio.Real{}.Answer(out)
	return text
}
